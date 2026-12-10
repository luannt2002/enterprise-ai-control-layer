package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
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
	imageFetchTimeout = 10 * time.Second

	maxImagePixels = 30_000_000
)

var errBlockedIP = errors.New("IP không công khai")

var imageTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true, "image/gif": true}

type imageFetcher struct {
	hosts  []string
	max    int64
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

		Transport: &http.Transport{DialContext: d.DialContext, ForceAttemptHTTP2: true, TLSHandshakeTimeout: imageFetchTimeout,
			MaxResponseHeaderBytes: 64 << 10, DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return f
}

var nonPublic = []netip.Prefix{netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"), netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("64:ff9b::/96"), netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("2001::/32"), netip.MustParsePrefix("::/96"), netip.MustParsePrefix("::ffff:0:0:0/96"),
	netip.MustParsePrefix("fec0::/10")}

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
	if resp.ContentLength > left {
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

func imageSize(b []byte, mt string) (w, h int, err error) {
	if mt == "image/webp" {
		return webpSize(b)
	}
	c, _, err := image.DecodeConfig(bytes.NewReader(b))
	return c.Width, c.Height, err
}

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
