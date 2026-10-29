package main

// Tải ảnh đi kèm câu hỏi (KO-17, attachments kind=image). Cầu tải URL do ứng dụng chat gửi ⇒ chống SSRF ở ba tầng: host khớp hậu tố trong IMAGE_HOSTS
// (https, cổng 443), không theo chuyển hướng, và chặn IP không công khai ở Control của dial — tức IP SAU phân giải, nên đổi DNS giữa lúc kiểm và lúc nối
// (DNS rebinding) không lọt. Byte chỉ nằm trong bộ nhớ, không ghi đĩa.

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	_ "image/gif" // image.DecodeConfig nhận gif / jpeg / png; webp đọc tay (webpSize)
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

const (
	imageFetchTimeout = 10 * time.Second // mỗi ảnh: nối + tải hết thân (dưới hạn của việc)
	// maxImagePixels: tổng điểm ảnh MỘT lượt. Proxy model từ chối ảnh cần > 30 000 patch (đo 28/10: 8000×6000 bị từ chối, ~1 000 điểm / patch); chưa
	// biết trần là mỗi ảnh hay mỗi lượt nên tính chung cả lượt (ảnh của ứng dụng chat đo được ≤ ~4,9 triệu điểm mỗi ảnh, 4 ảnh vẫn dưới trần).
	maxImagePixels = 30_000_000
)

var errBlockedIP = errors.New("IP không công khai")

// imageTypes: loại (http.DetectContentType trên byte đã tải — không tin Content-Type của máy chủ hay mime_type của bên chat) được gửi model.
var imageTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true, "image/gif": true}

// imageFetcher tải ảnh của một lượt. allow quyết IP được nối (publicIP); chỉ test đổi nó (máy chủ giả chạy trên loopback) — cấu hình chạy thật không có
// cờ nào mở loopback.
type imageFetcher struct {
	hosts  []string // hậu tố host (chữ thường): host == h hoặc kết thúc bằng "." + h
	max    int64    // trần byte của cả lượt (IMAGE_MAX_BYTES)
	client *http.Client
	allow  func(netip.Addr) bool
}

func newImageFetcher(hosts []string, max int64) *imageFetcher {
	f := &imageFetcher{hosts: hosts, max: max, allow: publicIP}
	d := &net.Dialer{Timeout: imageFetchTimeout, Control: func(_, address string, _ syscall.RawConn) error {
		if ap, err := netip.ParseAddrPort(address); err != nil || !f.allow(ap.Addr()) {
			return errBlockedIP
		}
		return nil
	}}
	f.client = &http.Client{
		// Proxy để trống (không đọc HTTPS_PROXY): qua proxy thì Control chỉ thấy IP của proxy, không thấy IP thật của máy chủ ảnh.
		// Không giữ kết nối rảnh: mỗi lượt ≤ maxAttachments ảnh, giữ là treo kết nối tới máy chủ ngoài vô hạn.
		Transport: &http.Transport{DialContext: d.DialContext, ForceAttemptHTTP2: true, TLSHandshakeTimeout: imageFetchTimeout,
			MaxResponseHeaderBytes: 64 << 10, DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }, // 3xx là lỗi: có thể trỏ ra host ngoài danh sách
	}
	return f
}

// nonPublic: dải không công khai mà netip không có hàm riêng — 0/8 ("mạng này", nối vào máy mình), CGNAT, 192.0.0.0/24, 198.18/15 (đo kiểm), 240/4 (để dành,
// gồm 255.255.255.255); và các dải IPv6 nhúng / dịch IPv4 (nhúng được IPv4 nội bộ): NAT64, 6to4 2002::/16, Teredo 2001::/32, IPv4-compatible ::/96
// (vd. ::7f00:1), SIIT ::ffff:0:0:0/96; cộng site-local cũ fec0::/10.
var nonPublic = []netip.Prefix{netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"), netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("64:ff9b::/96"), netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("2001::/32"), netip.MustParsePrefix("::/96"), netip.MustParsePrefix("::ffff:0:0:0/96"),
	netip.MustParsePrefix("fec0::/10")}

// publicIP: IP unicast công khai — không loopback, private, link-local, multicast, không xác định, hay dải trong nonPublic; IPv4 nhúng IPv6 (::ffff:a.b.c.d)
// xét như IPv4.
func publicIP(a netip.Addr) bool {
	a = a.Unmap()
	if !a.IsGlobalUnicast() || a.IsPrivate() {
		return false
	}
	for _, p := range nonPublic {
		if p.Contains(a) {
			return false
		}
	}
	return true
}

// hostOK: host ASCII (asciiOnly) bằng hoặc kết thúc bằng "." + một hậu tố. Host không-ASCII bị chặn: ToLower("İmg…") ra "img…" khớp hậu tố, trong
// khi Transport quay số tên punycode "xn--…" — một tên miền khác.
func (f *imageFetcher) hostOK(host string) bool {
	if !asciiOnly(host) {
		return false
	}
	host = strings.ToLower(host)
	for _, h := range f.hosts {
		if host == h || strings.HasSuffix(host, "."+h) {
			return true
		}
	}
	return false
}

// fetch tải các ảnh của một lượt, tuần tự, chung trần f.max byte và maxImagePixels điểm ảnh; trả data URI base64 đúng thứ tự và tổng byte đã tải. Một ảnh
// lỗi là cả lượt lỗi. Lỗi không mang URL (chỉ host / IP).
func (f *imageFetcher) fetch(ctx context.Context, urls []string) (uris []string, total int64, err error) {
	var px int64
	for _, raw := range urls {
		b, mt, err := f.get(ctx, raw, f.max-total)
		if err != nil {
			return nil, total, err
		}
		total += int64(len(b))
		w, h, err := imageSize(b, mt)
		if err != nil || w <= 0 || h <= 0 {
			return nil, total, fmt.Errorf("ảnh hỏng (%s): %v", mt, err)
		}
		if px += int64(w) * int64(h); px > maxImagePixels {
			return nil, total, fmt.Errorf("ảnh quá %d điểm ảnh (cả lượt)", maxImagePixels)
		}
		uris = append(uris, "data:"+mt+";base64,"+base64.StdEncoding.EncodeToString(b))
	}
	return uris, total, nil
}

// get tải một ảnh, tối đa left byte.
func (f *imageFetcher) get(ctx context.Context, raw string, left int64) ([]byte, string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || (u.Port() != "" && u.Port() != "443") || !f.hostOK(u.Hostname()) {
		return nil, "", errors.New("URL không phải https cổng 443 tới host trong IMAGE_HOSTS")
	}
	ctx, cancel := context.WithTimeout(ctx, imageFetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, "", errors.New("không dựng được yêu cầu tải ảnh")
	}
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, "", netErr(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("máy chủ ảnh trả %d", resp.StatusCode)
	}
	if resp.ContentLength > left { // khai trước là quá: thôi ngay, không tải
		return nil, "", fmt.Errorf("ảnh quá trần %d byte của lượt", f.max)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, left+1))
	if err != nil {
		return nil, "", fmt.Errorf("tải ảnh dở: %v", err)
	}
	if int64(len(b)) > left {
		return nil, "", fmt.Errorf("ảnh quá trần %d byte của lượt", f.max)
	}
	mt := http.DetectContentType(b)
	if !imageTypes[mt] {
		return nil, "", fmt.Errorf("không phải ảnh jpeg / png / webp / gif (%s)", mt)
	}
	return b, mt, nil
}

// imageSize đọc cỡ ảnh từ phần đầu (không giải mã điểm ảnh: không tốn RAM theo cỡ ảnh).
func imageSize(b []byte, mt string) (w, h int, err error) {
	if mt == "image/webp" {
		return webpSize(b)
	}
	c, _, err := image.DecodeConfig(bytes.NewReader(b))
	return c.Width, c.Height, err
}

// webpSize đọc cỡ ảnh WebP từ 30 byte đầu (stdlib không có bộ giải WebP; không thêm phụ thuộc chỉ để đọc vài byte đầu). Khối đầu sau "RIFF....WEBP": VP8X
// (khung mở rộng: cỡ canvas 24 bit trừ 1), VP8L (không mất: 14 bit trừ 1, sau byte 0x2f), "VP8 " (mất: 14 bit, sau mã khởi đầu 9d 01 2a).
func webpSize(b []byte) (w, h int, err error) {
	if len(b) < 30 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WEBP" {
		return 0, 0, errors.New("đầu WebP hỏng")
	}
	switch string(b[12:16]) {
	case "VP8X":
		return 1 + (int(b[24]) | int(b[25])<<8 | int(b[26])<<16), 1 + (int(b[27]) | int(b[28])<<8 | int(b[29])<<16), nil
	case "VP8L":
		if b[20] != 0x2f {
			return 0, 0, errors.New("chữ ký VP8L hỏng")
		}
		v := binary.LittleEndian.Uint32(b[21:25])
		return 1 + int(v&0x3fff), 1 + int(v>>14&0x3fff), nil
	case "VP8 ":
		if b[23] != 0x9d || b[24] != 0x01 || b[25] != 0x2a {
			return 0, 0, errors.New("mã khởi đầu VP8 hỏng")
		}
		return int(binary.LittleEndian.Uint16(b[26:28]) & 0x3fff), int(binary.LittleEndian.Uint16(b[28:30]) & 0x3fff), nil
	}
	return 0, 0, errors.New("WebP không phải dạng VP8X / VP8L / VP8")
}
