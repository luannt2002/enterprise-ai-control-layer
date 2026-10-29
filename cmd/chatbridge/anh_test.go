package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Đường ảnh (KO-17): payload mang attachments[] (tham chiếu URL, không byte); phòng trong IMAGE_ROOMS thì cầu tự tải ảnh (an toàn) rồi hỏi model với ảnh
// base64, gắn IMAGE_LABEL; lỗi ⇒ IMAGE_FAIL_REPLY, không bao giờ trả lời như thể không có ảnh.

// anhSrv là máy chủ ảnh giả HTTPS (chứng chỉ httptest: example.com); handle trả lời lần gọi thứ n (từ 1).
type anhSrv struct {
	srv   *httptest.Server
	hits  atomic.Int64
	mu    sync.Mutex
	hosts []string
}

func newAnhSrv(t *testing.T, handle func(n int, w http.ResponseWriter, r *http.Request)) *anhSrv {
	s := &anhSrv{}
	s.srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := int(s.hits.Add(1))
		s.mu.Lock()
		s.hosts = append(s.hosts, r.Host)
		s.mu.Unlock()
		handle(n, w, r)
	}))
	t.Cleanup(s.srv.Close)
	return s
}

func (s *anhSrv) hostList() []string { s.mu.Lock(); defer s.mu.Unlock(); return slices.Clone(s.hosts) }

// noi trỏ bộ tải f vào s: mọi tên host đều quay số tới s — vẫn qua Control thật của f (chặn IP) —, tin chứng chỉ của s. loopback: cho phép IP loopback
// (s chạy trên loopback) bằng cách đổi f.allow; không đặt thì f giữ publicIP của cấu hình chạy thật.
func (s *anhSrv) noi(f *imageFetcher, loopback bool) {
	tr := f.client.Transport.(*http.Transport)
	dial, addr := tr.DialContext, s.srv.Listener.Addr().String()
	tr.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) { return dial(ctx, network, addr) }
	tr.TLSClientConfig = s.srv.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	tr.TLSClientConfig.ServerName = "example.com"
	if loopback {
		f.allow = func(a netip.Addr) bool { return a.IsLoopback() || publicIP(a) }
	}
}

func traAnh(b []byte) func(int, http.ResponseWriter, *http.Request) {
	return func(_ int, w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(b) }
}

// pngAnh: PNG xám w×h thật (image/png).
func pngAnh(w, h int) []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h)))
	return b.Bytes()
}

// pngDau: chỉ chữ ký + khối IHDR (CRC đúng) của một PNG xám w×h — đủ cho image.DecodeConfig, không cần w×h byte điểm ảnh.
func pngDau(w, h uint32) []byte {
	data := binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32([]byte("IHDR"), w), h)
	data = append(data, 8, 0, 0, 0, 0)
	b := binary.BigEndian.AppendUint32([]byte("\x89PNG\r\n\x1a\n"), uint32(len(data)-4))
	return binary.BigEndian.AppendUint32(append(b, data...), crc32.ChecksumIEEE(data))
}

// Ba ảnh WebP 37×23 thật (bộ mã hoá WebP của PIL): mất (khối "VP8 "), không mất ("VP8L"), có kênh alpha ("VP8X").
var (
	webpMat, _      = hex.DecodeString("524946464a00000057454250565038203e0000005003009d012a250017003ed166ac50a825a422a56801001a096700c6e680002bf7c37000feed072faef16946bffc94ff177de6efbeebacdb777aa6000000")
	webpKhongMat, _ = hex.DecodeString("524946461e000000574542505650384c110000002f248005000750852257a1ff8188e87f0000")
	webpAlpha, _    = hex.DecodeString("524946466e00000057454250565038580a00000010000000240000160000414c50480a000000010750c088084444ff03565038203e0000005003009d012a250017003ed166ac50a825a422a56801001a096700c6e680002bf7c37000feed072faef16946bffc94ff177de6efbeebacdb777aa6000000")
)

func dataURI(mt string, b []byte) string {
	return "data:" + mt + ";base64," + base64.StdEncoding.EncodeToString(b)
}

// anhKem dựng attachments[] kind=image (relation self — chính tin hỏi là ảnh) cho các URL. sent_at tăng 1 s mỗi phần tử, ảnh cuối = bây giờ: thứ tự
// thời gian (cầu xếp ảnh cũ → mới, KO-18) trùng thứ tự danh sách; một mốc giờ cho cả lô nên không lật giây giữa vòng. Thứ tự bên chat thật (mới nhất
// trước): TestAnhThuTuThoiGian.
func anhKem(urls ...string) []map[string]any {
	var out []map[string]any
	now := time.Now().UTC()
	for i, u := range urls {
		out = append(out, map[string]any{"message_id": fmt.Sprint(40 + i), "kind": "image", "relation": "self", "url": u,
			"sent_at": now.Add(time.Duration(i-len(urls)+1) * time.Second).Format(time.RFC3339)})
	}
	return out
}

// anhEnv dựng cầu MODE=llm, EAIS_ROOMS=2, IMAGE_ROOMS=2,5 (phòng 2 là phòng EAIS, 5 phòng llm, 7 không đọc ảnh), IMAGE_HOSTS=example.com, với model giả
// model, EAIS giả trả "đáp kho" và máy chủ ảnh giả anh (bộ tải ảnh của cầu trỏ vào nó, cho loopback).
func anhEnv(t *testing.T, anh, model func(int, http.ResponseWriter, *http.Request), env map[string]string) (*tenv, *anhSrv, *recorder) {
	t.Helper()
	s := newAnhSrv(t, anh)
	vars := map[string]string{"IMAGE_ROOMS": "2,5", "IMAGE_HOSTS": "example.com"}
	maps.Copy(vars, env)
	e, ea := cauLai(t, eaisWith("đáp kho", "RESOLVED", "RAG", true), model, vars)
	s.noi(e.b.img, true)
	return e, s, ea
}

// hoiAnh như hoi, kèm attachments (nil = không có khoá).
func (e *tenv) hoiAnh(room, reqID, q string, att []map[string]any) []callbackBody {
	e.t.Helper()
	before := e.chat.hits()
	over := map[string]any{"conversation_id": room, "request_id": reqID, "question": q}
	if att != nil {
		over["attachments"] = att
	}
	if c, body := e.postRaw(e.body(over), "Bearer "+testKey, "application/json"); c != http.StatusAccepted {
		e.t.Fatalf("phòng %s: webhook %d %s", room, c, body)
	}
	e.b.wg.Wait()
	var out []callbackBody
	for i := before; i < e.chat.hits(); i++ {
		out = append(out, e.callbackN(i))
	}
	return out
}

type phanJSON struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	ImageURL *struct {
		URL string `json:"url"`
	} `json:"image_url"`
}

// anhReq đọc thân gửi model của lượt có ảnh: khoá thân, các tin trước tin cuối (chữ) và các phần của tin cuối (role user).
func anhReq(t *testing.T, b []byte) (keys []string, head []chatMessage, last []phanJSON) {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	var msgs []json.RawMessage
	if err := json.Unmarshal(m["messages"], &msgs); err != nil || len(msgs) == 0 {
		t.Fatalf("messages: %v", err)
	}
	for _, raw := range msgs[:len(msgs)-1] {
		var cm chatMessage
		if err := json.Unmarshal(raw, &cm); err != nil {
			t.Fatalf("tin trước tin cuối phải là chữ: %s", raw)
		}
		head = append(head, cm)
	}
	var lm struct {
		Role    string     `json:"role"`
		Content []phanJSON `json:"content"`
	}
	d := json.NewDecoder(bytes.NewReader(msgs[len(msgs)-1]))
	d.DisallowUnknownFields()
	if err := d.Decode(&lm); err != nil || lm.Role != "user" {
		t.Fatalf("tin cuối phải là user nhiều phần: %v %s", err, msgs[len(msgs)-1])
	}
	return slices.Sorted(maps.Keys(m)), head, lm.Content
}

// Giải mã attachments (hợp đồng §4): vắng / null / rỗng như hôm nay. Phần tử sai khuôn — khoá lạ / trùng, sai kiểu, thiếu khoá bắt buộc, kind / relation lạ,
// url không phải https / không-ASCII / quá 2048 byte / có userinfo, caption / file_name / mime_type quá trần, file_name với ảnh — bị BỎ riêng, phần tử thứ
// 5 trở đi bị bỏ, attachments không phải mảng thì bỏ cả: câu hỏi vẫn 202 (400 thì bên chat bỏ CẢ câu hỏi ở mọi phòng). Lý do bỏ không mang URL, khoá lạ dài
// bị cắt. Khoá lạ ở mức trên và JSON hỏng (kể cả trong attachments) vẫn 400. Host ngoài IMAGE_HOSTS không bị bỏ ở đây (cầu không tải, xem TestAnhLoiTraCauCoDinh).
func TestAnhGiaiMa(t *testing.T) {
	e := newEnv(t, chatOK("x"), statuses(), nil)
	n := 0
	with := func(att any, over map[string]any) string {
		n++
		m := map[string]any{"request_id": fmt.Sprintf("a-%d", n), "attachments": att}
		maps.Copy(m, over)
		return e.body(m)
	}
	one := func(over map[string]any) []map[string]any {
		a := anhKem("https://photo.example.com/a.jpg")
		for k, v := range over {
			if v == nil {
				delete(a[0], k)
			} else {
				a[0][k] = v
			}
		}
		return a
	}
	url := func(n int) string { pre := "https://photo.example.com/"; return pre + strings.Repeat("x", n-len(pre)) }
	five := anhKem("https://a.example.com/1", "https://a.example.com/2", "https://a.example.com/3", "https://a.example.com/4", "https://a.example.com/5")
	// Ca xấu nhất hợp lệ có tệp: các trường cũ đúng trần, thoát 6× như TestGiaiMaChat; 4 phần tử kind=file, url / caption / file_name / mime_type đúng
	// trần, toàn ký tự JSON phải thoát.
	worstAtt := []map[string]any{}
	for range maxAttachments {
		worstAtt = append(worstAtt, map[string]any{"message_id": strings.Repeat("9", maxIDDigits), "kind": "file", "relation": "recent",
			"url": "https://f.example.com/?" + strings.Repeat("&", maxAttachmentURL-len("https://f.example.com/?")), "mime_type": strings.Repeat("\x01", maxMimeTypeBytes),
			"size_bytes": int64(1) << 53, "width": int64(1) << 53, "height": int64(1) << 53, "file_name": strings.Repeat("\x01", maxFileNameBytes),
			"caption": strings.Repeat("\x01", maxCaptionBytes), "sent_at": time.Now().UTC().Format(time.RFC3339Nano)})
	}
	worst := e.body(map[string]any{"request_id": strings.Repeat("\x01", maxRequestID-2) + "wa", "question": strings.Repeat("\x01", maxQuestionBytes),
		"callback_url": e.chat.srv.URL + "/cb?" + strings.Repeat("&", maxCallbackURL-len(e.chat.srv.URL+"/cb?")), "attachments": worstAtt})
	optNull := anhKem("https://photo.example.com/a.jpg")
	optNull[0]["caption"], optNull[0]["mime_type"] = nil, nil // e.body bỏ khoá nil ở cấp ngoài, không ở trong phần tử: ra JSON null
	dupKey := strings.Replace(with(one(nil), nil), `"kind":"image"`, `"kind":"image","kind":"image"`, 1)
	jsonHong := strings.Replace(with(one(nil), nil), `"kind":"image"`, `"kind":`, 1)
	khoaDai := strings.Repeat("k", 5000)
	giua := append(append(anhKem("https://a.example.com/1"), one(map[string]any{"kind": "video"})...), anhKem("https://a.example.com/3")...)
	for _, tc := range []struct {
		name, body string
		want, giu  int  // mã HTTP; số phần tử giữ (chỉ khi 202)
		bo         bool // có lý do bỏ
	}{
		{"vắng attachments", e.body(map[string]any{"request_id": "a-vang"}), 202, 0, false},
		{"attachments null", strings.Replace(e.body(map[string]any{"request_id": "a-null"}), "{", `{"attachments":null,`, 1), 202, 0, false},
		{"attachments rỗng", with([]any{}, nil), 202, 0, false},
		{"một ảnh đủ trường tuỳ chọn", with(one(map[string]any{"mime_type": "image/jpeg", "size_bytes": 12345, "width": 2560, "height": 1920,
			"caption": "mẫu sau 2 ngày"}), nil), 202, 1, false},
		{"tuỳ chọn null", with(optNull, nil), 202, 1, false},
		{"4 phần tử", with(five[:4], nil), 202, 4, false},
		{"tệp kind=file có file_name", with(one(map[string]any{"kind": "file", "file_name": "bao-cao.pdf", "mime_type": "application/pdf"}), nil), 202, 1, false},
		{"relation self / quoted", with(append(one(map[string]any{"relation": "self"}), one(map[string]any{"relation": "quoted"})...), nil), 202, 2, false},
		{"host ngoài danh sách vẫn giữ", with(one(map[string]any{"url": "https://evil.test/a.jpg"}), nil), 202, 1, false},
		{"url đúng trần", with(one(map[string]any{"url": url(maxAttachmentURL)}), nil), 202, 1, false},
		{"caption đúng trần", with(one(map[string]any{"caption": strings.Repeat("c", maxCaptionBytes)}), nil), 202, 1, false},
		{"ca xấu nhất hợp lệ có tệp vừa trần thân", worst, 202, 4, false},
		{"5 phần tử: giữ 4 đầu", with(five, nil), 202, 4, true},
		{"phần tử hỏng giữa hai phần tử tốt", with(giua, nil), 202, 2, true},
		{"khoá lạ trong phần tử", with(one(map[string]any{"bytes": "AAAA"}), nil), 202, 0, true},
		{"khoá lạ rất dài trong phần tử", with(one(map[string]any{khoaDai: "x"}), nil), 202, 0, true},
		{"khoá trùng trong phần tử", dupKey, 202, 0, true},
		{"url http", with(one(map[string]any{"url": "http://photo.example.com/a.jpg"}), nil), 202, 0, true},
		{"url không-ASCII ở host", with(one(map[string]any{"url": "https://İmg.example.com/a.jpg"}), nil), 202, 0, true},
		{"url không-ASCII ở đường dẫn", with(one(map[string]any{"url": "https://photo.example.com/ảnh.jpg"}), nil), 202, 0, true},
		{"url quá trần", with(one(map[string]any{"url": url(maxAttachmentURL + 1)}), nil), 202, 0, true},
		{"url có userinfo", with(one(map[string]any{"url": "https://u:p@photo.example.com/a.jpg"}), nil), 202, 0, true},
		{"url không host", with(one(map[string]any{"url": "https:///a.jpg"}), nil), 202, 0, true},
		{"url tương đối", with(one(map[string]any{"url": "/a.jpg"}), nil), 202, 0, true},
		{"url data:", with(one(map[string]any{"url": "data:image/png;base64,AAAA"}), nil), 202, 0, true},
		{"caption quá trần", with(one(map[string]any{"caption": strings.Repeat("c", maxCaptionBytes+1)}), nil), 202, 0, true},
		{"file_name quá trần", with(one(map[string]any{"kind": "file", "file_name": strings.Repeat("f", maxFileNameBytes+1)}), nil), 202, 0, true},
		{"mime_type quá trần", with(one(map[string]any{"mime_type": strings.Repeat("m", maxMimeTypeBytes+1)}), nil), 202, 0, true},
		{"kind lạ", with(one(map[string]any{"kind": "video"}), nil), 202, 0, true},
		{"relation lạ", with(one(map[string]any{"relation": "older"}), nil), 202, 0, true},
		{"file_name với ảnh", with(one(map[string]any{"file_name": "a.jpg"}), nil), 202, 0, true},
		{"thiếu url", with(one(map[string]any{"url": nil}), nil), 202, 0, true},
		{"thiếu kind", with(one(map[string]any{"kind": nil}), nil), 202, 0, true},
		{"thiếu relation", with(one(map[string]any{"relation": nil}), nil), 202, 0, true},
		{"thiếu message_id", with(one(map[string]any{"message_id": nil}), nil), 202, 0, true},
		{"thiếu sent_at", with(one(map[string]any{"sent_at": nil}), nil), 202, 0, true},
		{"message_id không phải chữ số", with(one(map[string]any{"message_id": "4a"}), nil), 202, 0, true},
		{"message_id kiểu số", with(one(map[string]any{"message_id": 41}), nil), 202, 0, true},
		{"sent_at sai", with(one(map[string]any{"sent_at": "hôm qua"}), nil), 202, 0, true},
		{"url kiểu số", with(one(map[string]any{"url": 5}), nil), 202, 0, true},
		{"size_bytes âm", with(one(map[string]any{"size_bytes": -1}), nil), 202, 0, true},
		{"size_bytes thập phân", with(one(map[string]any{"size_bytes": 1.5}), nil), 202, 0, true},
		{"size_bytes chuỗi", with(one(map[string]any{"size_bytes": "12"}), nil), 202, 0, true},
		{"width lồng", with(one(map[string]any{"width": []int{1}}), nil), 202, 0, true},
		{"phần tử không phải đối tượng", with([]any{"https://photo.example.com/a.jpg"}, nil), 202, 0, true},
		{"phần tử null", with([]any{nil}, nil), 202, 0, true},
		{"attachments là đối tượng", with(map[string]any{"url": "https://photo.example.com/a.jpg"}, nil), 202, 0, true},
		{"attachments là chuỗi", with("https://photo.example.com/a.jpg", nil), 202, 0, true},
		{"attachments là số", with(5, nil), 202, 0, true},
		{"trường lạ mức trên vẫn 400", with(one(nil), map[string]any{"tenant": "x"}), 400, 0, false},
		{"trường lạ mức trên rất dài vẫn 400", with(one(nil), map[string]any{khoaDai: "x"}), 400, 0, false},
		{"JSON hỏng trong attachments vẫn 400", jsonHong, 400, 0, false},
	} {
		c, resp := e.postRaw(tc.body, "Bearer "+testKey, "application/json")
		if c != tc.want {
			t.Errorf("%s → %d %s, muốn %d", tc.name, c, resp, tc.want)
		}
		if strings.Contains(resp, khoaDai[:100]) {
			t.Errorf("%s: phản hồi chép nguyên khoá lạ dài", tc.name)
		}
		if tc.want != 202 {
			continue
		}
		in, err := decodeInbound([]byte(tc.body))
		if err != nil || len(in.Attachments) != tc.giu || (len(in.Dropped) > 0) != tc.bo || len(in.Dropped) > maxAttachments+1 {
			t.Errorf("%s: lỗi %v, giữ %d, lý do bỏ %q; muốn giữ %d, có bỏ %v", tc.name, err, len(in.Attachments), in.Dropped, tc.giu, tc.bo)
		}
		for _, d := range in.Dropped {
			if strings.Contains(d, "example.com") || strings.Contains(d, khoaDai[:100]) || len(d) > 256 {
				t.Errorf("%s: lý do bỏ mang URL / khoá dài: %q", tc.name, d)
			}
		}
	}
	e.b.wg.Wait()
	if strings.Contains(e.logs.String(), khoaDai[:100]) {
		t.Error("log chép nguyên khoá lạ dài")
	}
}

// publicIP: chỉ IP công khai. Loopback, private, link-local, multicast, không xác định, CGNAT, 0/8, NAT64, 6to4, Teredo, IPv4-compatible, SIIT, site-local
// cũ — kể cả dạng IPv4 nhúng IPv6 — đều không.
func TestAnhIPCongKhai(t *testing.T) {
	for s, want := range map[string]bool{
		"8.8.8.8": true, "1.1.1.1": true, "203.113.1.1": true, "2001:4860:4860::8888": true,
		"127.0.0.1": false, "127.1.2.3": false, "::1": false, "10.0.0.1": false, "172.16.0.1": false, "192.168.1.1": false, "169.254.169.254": false,
		"fe80::1": false, "fc00::1": false, "fd12::1": false, "224.0.0.1": false, "ff02::1": false, "0.0.0.0": false, "::": false, "0.1.2.3": false,
		"100.64.0.1": false, "100.127.255.254": false, "255.255.255.255": false, "::ffff:127.0.0.1": false, "::ffff:10.0.0.1": false,
		"::ffff:169.254.169.254": false, "64:ff9b::a00:1": false, "64:ff9b::7f00:1": false,
		"::ffff:100.64.0.1": false, "::ffff:0.1.2.3": false, "::ffff:198.18.0.1": false, "::ffff:8.8.8.8": true, // dải nonPublic (IPv4) cả khi nhúng IPv6
		"2002:7f00:1::1": false, "2002:a00:1::1": false, "2001:0:4136:e378:8000:63bf:3fff:fdd2": false, "::7f00:1": false, "::a00:1": false,
		"::ffff:0:7f00:1": false, "::ffff:0:a00:1": false, "fec0::1": false, // 6to4, Teredo, IPv4-compatible, SIIT, site-local cũ
	} {
		if got := publicIP(netip.MustParseAddr(s)); got != want {
			t.Errorf("publicIP(%s) = %v, muốn %v", s, got, want)
		}
	}
}

// Bộ tải ảnh (gọi thẳng): https + host trong danh sách + cổng 443; không theo chuyển hướng; chặn IP không công khai ở tầng dial (SAU phân giải); trần
// byte chung một lượt (cả khi thân không khai Content-Length) và trần điểm ảnh; chỉ jpeg / png / webp / gif; ảnh hỏng; huỷ giữa chừng. Lỗi không mang
// đường dẫn URL.
func TestAnhTai(t *testing.T) {
	const max = 4096
	p := pngAnh(8, 6)
	var jb, gb bytes.Buffer
	_ = jpeg.Encode(&jb, image.NewGray(image.Rect(0, 0, 9, 7)), nil)
	_ = gif.Encode(&gb, image.NewPaletted(image.Rect(0, 0, 5, 4), color.Palette{color.Black}), nil)
	big := append(pngAnh(8, 6), make([]byte, max)...) // PNG hợp lệ ở đầu, dài quá trần
	chunked := func(b []byte) func(int, http.ResponseWriter, *http.Request) {
		return func(_ int, w http.ResponseWriter, _ *http.Request) {
			w.(http.Flusher).Flush() // thân chunked: không có Content-Length, chỉ LimitReader chặn được
			_, _ = w.Write(b)
		}
	}
	vp8xLon := slices.Clone(webpAlpha)
	vp8xLon[24], vp8xLon[25], vp8xLon[26], vp8xLon[27], vp8xLon[28], vp8xLon[29] = 0xff, 0x3f, 0, 0xff, 0x3f, 0 // canvas 16384×16384
	type ca struct {
		ten      string
		hosts    []string
		urls     []string
		handle   func(int, http.ResponseWriter, *http.Request)
		loopback bool
		want     []string // data URI mong đợi; nil = lỗi
		loi      string   // chuỗi phải có trong lỗi
		hits     int64    // số lần máy chủ ảnh bị gọi (-1 = không kiểm)
	}
	u := func(path string) string { return "https://anh.example.com/duong-bi-mat/" + path }
	for _, c := range []ca{
		{"png", nil, []string{u("a.png")}, traAnh(p), true, []string{dataURI("image/png", p)}, "", 1},
		{"jpeg + gif", nil, []string{u("a.jpg"), u("b.gif")}, func(n int, w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([][]byte{jb.Bytes(), gb.Bytes()}[n-1])
		}, true, []string{dataURI("image/jpeg", jb.Bytes()), dataURI("image/gif", gb.Bytes())}, "", 2},
		{"webp ba dạng", nil, []string{u("1"), u("2"), u("3")}, func(n int, w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([][]byte{webpMat, webpKhongMat, webpAlpha}[n-1])
		}, true, []string{dataURI("image/webp", webpMat), dataURI("image/webp", webpKhongMat), dataURI("image/webp", webpAlpha)}, "", 3},
		{"host là chính hậu tố", nil, []string{"https://example.com/duong-bi-mat/a.png"}, traAnh(p), true, []string{dataURI("image/png", p)}, "", 1},
		{"đúng trần byte (chunked)", nil, []string{u("a.png")}, chunked(append(pngAnh(8, 6), make([]byte, max-len(p))...)), true,
			[]string{dataURI("image/png", append(pngAnh(8, 6), make([]byte, max-len(p))...))}, "", 1},
		{"chuyển hướng không theo", nil, []string{u("a.png")}, func(n int, w http.ResponseWriter, r *http.Request) {
			if n == 1 {
				http.Redirect(w, r, "/that.png", http.StatusFound)
				return
			}
			_, _ = w.Write(p)
		}, true, nil, "302", 1},
		{"IP loopback bị chặn ở dial (cấu hình chạy thật)", nil, []string{u("a.png")}, traAnh(p), false, nil, "IP không công khai", 0},
		{"host ngoài danh sách", nil, []string{"https://evil.test/duong-bi-mat/a.png"}, traAnh(p), true, nil, "IMAGE_HOSTS", 0},
		{"host không-ASCII (İ) không khớp hậu tố", []string{"img.example.com"}, []string{"https://İmg.example.com/duong-bi-mat/a.png"}, traAnh(p), true, nil,
			"IMAGE_HOSTS", 0},
		{"host mã hoá % ra không-ASCII (URL thô toàn ASCII)", []string{"img.example.com"}, []string{"https://%C4%B0mg.example.com/duong-bi-mat/a.png"}, traAnh(p),
			true, nil, "IMAGE_HOSTS", 0},
		{"host chữ hoa ASCII vẫn khớp", []string{"img.example.com"}, []string{"https://IMG.Example.COM/duong-bi-mat/a.png"}, traAnh(p), true,
			[]string{dataURI("image/png", p)}, "", 1},
		{"host chỉ trùng đuôi chữ", nil, []string{"https://evilexample.com/duong-bi-mat/a.png"}, traAnh(p), true, nil, "IMAGE_HOSTS", 0},
		{"http", nil, []string{"http://anh.example.com/duong-bi-mat/a.png"}, traAnh(p), true, nil, "IMAGE_HOSTS", 0},
		{"cổng khác 443", nil, []string{"https://anh.example.com:8443/duong-bi-mat/a.png"}, traAnh(p), true, nil, "IMAGE_HOSTS", 0},
		{"quá trần (chunked)", nil, []string{u("a.png")}, chunked(big), true, nil, "quá trần", 1},
		{"Content-Length quá trần: thôi ngay, không chờ thân", nil, []string{u("a.png")}, func(_ int, w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "999999999")
			w.WriteHeader(http.StatusOK)
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		}, true, nil, "quá trần", 1},
		{"tổng hai ảnh quá trần", nil, []string{u("a.png"), u("b.png")}, chunked(append(pngAnh(8, 6), make([]byte, max/2)...)), true, nil, "quá trần", 2},
		{"text/html", nil, []string{u("a.png")}, traAnh([]byte("<html><body>đăng nhập</body></html>")), true, nil, "không phải ảnh", 1},
		{"pdf", nil, []string{u("a.png")}, traAnh([]byte("%PDF-1.4\n1 0 obj\n")), true, nil, "không phải ảnh", 1},
		{"png hỏng", nil, []string{u("a.png")}, traAnh([]byte("\x89PNG\r\n\x1a\nrác rác rác rác rác")), true, nil, "ảnh hỏng", 1},
		{"webp hỏng", nil, []string{u("a.webp")}, traAnh(append([]byte("RIFF\x00\x00\x00\x00WEBPVP8Z"), make([]byte, 20)...)), true, nil, "ảnh hỏng", 1},
		{"png quá số điểm ảnh", nil, []string{u("a.png")}, traAnh(pngDau(6000, 6000)), true, nil, "điểm ảnh", 1},
		{"png đúng trần điểm ảnh", nil, []string{u("a.png")}, traAnh(pngDau(6000, 5000)), true, []string{dataURI("image/png", pngDau(6000, 5000))}, "", 1},
		{"webp quá số điểm ảnh", nil, []string{u("a.webp")}, traAnh(vp8xLon), true, nil, "điểm ảnh", 1},
		{"tổng điểm ảnh hai ảnh quá trần", nil, []string{u("a.png"), u("b.png")}, traAnh(pngDau(5000, 4000)), true, nil, "điểm ảnh", 2},
		{"404", nil, []string{u("a.png")}, statuses(404), true, nil, "404", 1},
	} {
		t.Run(c.ten, func(t *testing.T) {
			s := newAnhSrv(t, c.handle)
			hosts := c.hosts
			if hosts == nil {
				hosts = []string{"example.com"}
			}
			f := newImageFetcher(hosts, max)
			s.noi(f, c.loopback)
			got, total, err := f.fetch(context.Background(), c.urls)
			switch {
			case c.want == nil && (err == nil || !strings.Contains(err.Error(), c.loi)):
				t.Errorf("lỗi %v, muốn lỗi có %q", err, c.loi)
			case c.want != nil && (err != nil || !slices.Equal(got, c.want)):
				t.Errorf("lỗi %v, %d ảnh; muốn đúng %d data URI", err, len(got), len(c.want))
			case c.want != nil:
				var n int64
				for _, w := range c.want {
					b, _ := base64.StdEncoding.DecodeString(w[strings.Index(w, ",")+1:])
					n += int64(len(b))
				}
				if total != n {
					t.Errorf("tổng byte %d, muốn %d", total, n)
				}
			}
			if err != nil && strings.Contains(err.Error(), "duong-bi-mat") {
				t.Errorf("lỗi mang đường dẫn URL: %v", err)
			}
			if c.hits >= 0 && s.hits.Load() != c.hits {
				t.Errorf("máy chủ ảnh bị gọi %d lần, muốn %d", s.hits.Load(), c.hits)
			}
		})
	}
}

// Chống DNS rebinding: kiểm IP ở Control của dial — tức IP SAU phân giải. Tên thật "localhost" (phân giải qua hệ thống ra ::1 / 127.0.0.1) với host được
// phép vẫn bị chặn ở tầng dial, không phải lỗi kết nối.
func TestAnhChanIPSauPhanGiai(t *testing.T) {
	f := newImageFetcher([]string{"localhost"}, 1<<20)
	_, _, err := f.fetch(context.Background(), []string{"https://localhost/a.png"})
	if !errors.Is(err, errBlockedIP) {
		t.Errorf("localhost: lỗi %v, muốn errBlockedIP", err)
	}
}

// Hết hạn việc giữa lúc tải: máy chủ gửi đầu thân rồi treo — tải bị huỷ theo ctx, không chờ tới hạn mỗi ảnh.
func TestAnhHuyGiuaChung(t *testing.T) {
	s := newAnhSrv(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = w.Write(pngAnh(8, 6)[:20])
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	f := newImageFetcher([]string{"example.com"}, 1<<20)
	s.noi(f, true)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, _, err := f.fetch(ctx, []string{"https://anh.example.com/a.png"}); err == nil || time.Since(start) > 3*time.Second {
		t.Errorf("lỗi %v sau %s, muốn lỗi ngay khi ctx hết", err, time.Since(start))
	}
}

// Lượt có ảnh ở phòng đọc ảnh — phòng llm (5) và phòng EAIS (2, D-KO-ANH): EAIS 0 lời gọi; model nhận lời dặn vai + IMAGE_SYSTEM_PROMPT (+ nhãn người nói,
// định dạng), rồi tin user nhiều phần: chữ câu hỏi ĐÃ bỏ @bot (gắn nhãn người nói) + từng ảnh data URI base64 đúng byte đã tải, đúng thứ tự; thân chỉ
// model + messages. Câu giao: IMAGE_LABEL ở dòng đầu tin đầu, rồi câu model.
func TestAnhModelNhanAnh(t *testing.T) {
	a, b := pngAnh(8, 6), pngAnh(3, 2)
	for _, room := range []string{"5", "2"} {
		e, s, ea := anhEnv(t, func(n int, w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([][]byte{a, b}[n-1]) }, chatOK("đáp ảnh"), nil)
		cbs := e.hoiAnh(room, "r-1", "@bot nguyên nhân là gì", anhKem("https://anh.example.com/a.png", "https://anh2.example.com/b.png"))
		if ea.hits() != 0 || e.up.hits() != 1 || s.hits.Load() != 2 {
			t.Fatalf("phòng %s: EAIS %d, model %d, máy chủ ảnh %d; muốn 0, 1, 2", room, ea.hits(), e.up.hits(), s.hits.Load())
		}
		if h := s.hostList(); !slices.Equal(h, []string{"anh.example.com", "anh2.example.com"}) {
			t.Errorf("phòng %s: thứ tự tải %v", room, h)
		}
		keys, head, last := anhReq(t, e.up.bodyN(t, 0))
		if !slices.Equal(keys, []string{"messages", "model"}) {
			t.Errorf("phòng %s: khoá thân %v", room, keys)
		}
		if want := []chatMessage{{"system", "sys " + defaultImagePrompt + " " + speakerNote + " " + formatNote}}; !slices.Equal(head, want) {
			t.Errorf("phòng %s: tin trước tin cuối %+v, muốn %+v", room, head, want)
		}
		if len(last) != 3 || last[0].Type != "text" || last[0].Text != "[người 300] nguyên nhân là gì" || last[0].ImageURL != nil ||
			last[1].Type != "image_url" || last[1].ImageURL == nil || last[1].ImageURL.URL != dataURI("image/png", a) || last[1].Text != "" ||
			last[2].Type != "image_url" || last[2].ImageURL == nil || last[2].ImageURL.URL != dataURI("image/png", b) {
			t.Errorf("phòng %s: tin cuối %+v", room, last)
		}
		if len(cbs) != 1 || cbs[0].Answers[0] != defaultImageLabel+"\nđáp ảnh" {
			t.Errorf("phòng %s: callback %+v, muốn nhãn ở dòng đầu tin đầu", room, cbs)
		}
	}
	e, _, _ := anhEnv(t, traAnh(a), chatOK("Đoạn 1.\n\nĐoạn 2."), map[string]string{"IMAGE_LABEL": "Từ ảnh:", "IMAGE_SYSTEM_PROMPT": "dặn ảnh"})
	if cbs := e.hoiAnh("5", "r-1", "hỏi", anhKem("https://anh.example.com/a.png")); len(cbs) != 1 || !slices.Equal(cbs[0].Answers, []string{"Từ ảnh:\nĐoạn 1.", "Đoạn 2."}) {
		t.Errorf("IMAGE_LABEL tự đặt, nhiều tin: %+v", cbs)
	}
	if _, head, _ := anhReq(t, e.up.bodyN(t, 0)); head[0].Content != "sys dặn ảnh "+speakerNote+" "+formatNote {
		t.Errorf("IMAGE_SYSTEM_PROMPT tự đặt: %q", head[0].Content)
	}
}

// Phòng không trong IMAGE_ROOMS (7): attachments bị bỏ qua — y hành vi cũ: câu trỏ ảnh nhận câu hỏi lại KO-15, câu thường đi model dạng chữ; 0 lần tải.
func TestAnhPhongKhongBat(t *testing.T) {
	e, s, _ := anhEnv(t, traAnh(pngAnh(8, 6)), chatOK("đáp chung"), nil)
	att := anhKem("https://anh.example.com/a.png")
	if cbs := e.hoiAnh("7", "r-1", "@bot trong ảnh có gì", att); e.up.hits() != 0 || len(cbs) != 1 || cbs[0].text() != defaultImageRefReply {
		t.Errorf("phòng 7, câu trỏ ảnh: model %d, callback %+v", e.up.hits(), cbs)
	}
	e.hoiAnh("7", "r-2", "@bot giá bao nhiêu", att)
	if _, msgs := chatReq(t, e.up.bodyN(t, 0)); e.up.hits() != 1 || msgs[len(msgs)-1] != (chatMessage{"user", "[người 300] giá bao nhiêu"}) {
		t.Errorf("phòng 7, câu thường: model %d, tin cuối %+v", e.up.hits(), msgs[len(msgs)-1])
	}
	if s.hits.Load() != 0 {
		t.Errorf("phòng không đọc ảnh mà máy chủ ảnh bị gọi %d lần", s.hits.Load())
	}
}

// IMAGE_ROOMS rỗng (mặc định): câu có attachments đi y như câu không có — thân gửi model / EAIS giống từng byte, callback giống — ở phòng llm và phòng
// EAIS, kể cả câu trỏ ảnh; 0 lần tải.
func TestAnhTatMacDinh(t *testing.T) {
	for _, room := range []string{"5", "2"} {
		for _, q := range []string{"@bot nguyên nhân là gì", "@bot trong ảnh có gì", "@bot"} {
			var bodies [2][]byte
			var cbs [2][]callbackBody
			for i, att := range [][]map[string]any{nil, anhKem("https://anh.example.com/a.png")} {
				s := newAnhSrv(t, traAnh(pngAnh(8, 6)))
				e, ea := cauLai(t, eaisWith("đáp kho", "RESOLVED", "RAG", true), chatOK("đáp chung"), map[string]string{"IMAGE_HOSTS": "example.com"})
				s.noi(e.b.img, true)
				cbs[i] = e.hoiAnh(room, "r-1", q, att)
				if up := map[bool]*recorder{true: ea, false: e.up}[room == "2"]; up.hits() > 0 {
					bodies[i] = up.bodyN(t, 0)
				}
				if s.hits.Load() != 0 {
					t.Errorf("phòng %s, %q: IMAGE_ROOMS rỗng mà máy chủ ảnh bị gọi", room, q)
				}
			}
			if !bytes.Equal(bodies[0], bodies[1]) || !slices.EqualFunc(cbs[0], cbs[1], func(a, b callbackBody) bool { return slices.Equal(a.Answers, b.Answers) }) {
				t.Errorf("phòng %s, %q: có / không attachments khác nhau:\n%s\n%s\n%+v\n%+v", room, q, bodies[0], bodies[1], cbs[0], cbs[1])
			}
		}
	}
}

// Ảnh tải hỏng / sai loại / quá cỡ / host ngoài danh sách / IP chặn, model lỗi / rỗng: câu cố định IMAGE_FAIL_REPLY — không bao giờ trả lời như thể không
// có ảnh, không rơi về EAIS (phòng 2), không câu bận; tải lỗi thì model 0 lời gọi; không ghi lịch sử; một dòng log "ảnh" mang lý do.
func TestAnhLoiTraCauCoDinh(t *testing.T) {
	ok := traAnh(pngAnh(8, 6))
	for _, room := range []string{"5", "2"} {
		for _, c := range []struct {
			ten, url string
			anh      func(int, http.ResponseWriter, *http.Request)
			model    func(int, http.ResponseWriter, *http.Request)
			env      map[string]string
			goiModel int
			ketQua   string
		}{
			{"máy chủ ảnh 500", "https://anh.example.com/a.png", statuses(500), chatOK("x"), nil, 0, "tải ảnh lỗi"},
			{"text/html", "https://anh.example.com/a.png", traAnh([]byte("<html></html>")), chatOK("x"), nil, 0, "tải ảnh lỗi"},
			{"quá cỡ", "https://anh.example.com/a.png", ok, chatOK("x"), map[string]string{"IMAGE_MAX_BYTES": "10"}, 0, "tải ảnh lỗi"},
			{"host ngoài danh sách", "https://evil.test/a.png", ok, chatOK("x"), nil, 0, "tải ảnh lỗi"},
			{"model 400", "https://anh.example.com/a.png", ok, statuses(400), nil, 1, "model lỗi"},
			{"model 500 hết lượt thử", "https://anh.example.com/a.png", ok, statuses(500, 500, 500), nil, maxModelAttempts, "model lỗi"},
			{"model rỗng", "https://anh.example.com/a.png", ok, chatOK(""), nil, 1, "model rỗng"},
			{"model chỉ markdown", "https://anh.example.com/a.png", ok, chatOK("**\n\n``"), nil, 1, "model rỗng"},
		} {
			e, _, ea := anhEnv(t, c.anh, c.model, c.env)
			cbs := e.hoiAnh(room, "r-1", "@bot nguyên nhân là gì", anhKem(c.url))
			if len(cbs) != 1 || !slices.Equal(cbs[0].Answers, []string{defaultImageFailReply}) || ea.hits() != 0 || e.up.hits() != c.goiModel {
				t.Errorf("phòng %s, %s: callback %+v, EAIS %d, model %d; muốn câu cố định, 0, %d", room, c.ten, cbs, ea.hits(), e.up.hits(), c.goiModel)
			}
			if h := e.b.ans.(*llmAnswerer).hist.get(room, time.Now()); len(h) != 0 {
				t.Errorf("phòng %s, %s: lịch sử có %+v", room, c.ten, h)
			}
			if logs := e.logs.String(); strings.Count(logs, `msg=ảnh `) != 1 || !strings.Contains(logs, `"kết quả"="`+c.ketQua+`"`) {
				t.Errorf("phòng %s, %s: dòng log ảnh sai:\n%s", room, c.ten, logs)
			}
		}
	}
	e, _, _ := anhEnv(t, statuses(500), chatOK("x"), map[string]string{"IMAGE_FAIL_REPLY": "Gửi lại ảnh giúp em."})
	if cbs := e.hoiAnh("5", "r-1", "hỏi", anhKem("https://anh.example.com/a.png")); len(cbs) != 1 || cbs[0].text() != "Gửi lại ảnh giúp em." {
		t.Errorf("IMAGE_FAIL_REPLY tự đặt: %+v", cbs)
	}
}

// Câu hỏi có chuỗi giống bí mật (looksSecret — ở câu nguyên văn hoặc ở dạng gắn nhãn): 0 lần tải, 0 lời gọi model, EAIS 0; câu cố định imageSecretAnswer.
func TestAnhCauBiMat(t *testing.T) {
	sauNhan := "sk-AAAAAAAAAAAAAA【người 1】 ở mục 3."
	if looksSecret(sauNhan) || !looksSecret(labeled(inbound{Question: sauNhan, SenderContactID: "300"})) {
		t.Fatalf("tiền đề: %q chỉ lộ ở dạng gắn nhãn", sauNhan)
	}
	for _, room := range []string{"5", "2"} {
		for _, q := range []string{"@bot api_key=sk-abcdefghij0123456789zzzz xem ảnh", sauNhan} {
			e, s, ea := anhEnv(t, traAnh(pngAnh(8, 6)), chatOK("x"), nil)
			cbs := e.hoiAnh(room, "r-1", q, anhKem("https://anh.example.com/a.png"))
			if s.hits.Load() != 0 || e.up.hits() != 0 || ea.hits() != 0 || len(cbs) != 1 || cbs[0].text() != imageSecretAnswer {
				t.Errorf("phòng %s, %q: tải %d, model %d, EAIS %d, callback %+v", room, q, s.hits.Load(), e.up.hits(), ea.hits(), cbs)
			}
		}
	}
}

// Có ảnh ⇒ đường ảnh thắng câu cố định của KO-15 (câu trỏ ảnh, câu chỉ lời gọi — câu đó nói "chưa xem được ảnh", sai khi có ảnh). Không có ảnh (chỉ
// tệp kind=file) ⇒ KO-15 giữ nguyên.
func TestAnhUuTienHonCauCoDinh(t *testing.T) {
	img := anhKem("https://anh.example.com/a.png")
	file := anhKem("https://anh.example.com/a.pdf")
	file[0]["kind"] = "file"
	for _, c := range []struct {
		q    string
		att  []map[string]any
		want string // "" = đường ảnh (model 1 lời gọi)
	}{
		{"@bot trong ảnh có gì", img, ""},
		{"@bot như hình trên bị gì", img, ""},
		{"@bot", img, ""},
		{"@bot ơi", img, ""},
		{"@bot trong ảnh có gì", file, defaultImageRefReply},
		{"@bot", file, defaultCallOnlyReply},
		{"@bot trong ảnh có gì", nil, defaultImageRefReply},
	} {
		e, _, _ := anhEnv(t, traAnh(pngAnh(8, 6)), chatOK("đáp ảnh"), nil)
		cbs := e.hoiAnh("5", "r-1", c.q, c.att)
		switch {
		case c.want == "" && (e.up.hits() != 1 || len(cbs) != 1 || cbs[0].text() != defaultImageLabel+"\nđáp ảnh"):
			t.Errorf("%q kèm ảnh: model %d, callback %+v; muốn đường ảnh", c.q, e.up.hits(), cbs)
		case c.want != "" && (e.up.hits() != 0 || len(cbs) != 1 || cbs[0].text() != c.want):
			t.Errorf("%q không ảnh: model %d, callback %+v; muốn câu KO-15", c.q, e.up.hits(), cbs)
		}
	}
}

// IMAGE_MAX_INFLIGHT=2 với MAX_INFLIGHT=4: hai lượt có ảnh đang tải thì lượt có ảnh thứ ba nhận câu bận NGAY — 0 lần tải, không giữ worker chờ chỗ — và câu
// chữ của phòng không đọc ảnh vẫn được trả lời trong lúc hai lượt kia còn treo; thả ra thì đủ 4 callback, đồng thời tối đa 2.
func TestAnhTranSongSong(t *testing.T) {
	release := make(chan struct{})
	var mu sync.Mutex
	cur, peak := 0, 0
	e, s, _ := anhEnv(t, func(n int, w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		cur++
		peak = max(peak, cur)
		mu.Unlock()
		select { // thôi khi bên tải bỏ đi (test đỏ giữa chừng): httptest.Server.Close chờ mọi handler
		case <-release:
		case <-r.Context().Done():
		}
		_, _ = w.Write(pngAnh(8, 6))
		mu.Lock()
		cur--
		mu.Unlock()
	}, chatOK("đáp"), map[string]string{"MAX_INFLIGHT": "4", "IMAGE_MAX_INFLIGHT": "2"})
	post := func(id, room string, att []map[string]any) {
		over := map[string]any{"conversation_id": room, "request_id": id, "question": "hỏi"}
		if att != nil {
			over["attachments"] = att
		}
		if c := e.post(e.body(over)); c != http.StatusAccepted {
			t.Fatalf("việc %s → %d", id, c)
		}
	}
	img := anhKem("https://anh.example.com/a.png")
	post("r-1", "5", img)
	post("r-2", "5", img)
	waitFor(t, "hai lượt đang tải", func() bool { return s.hits.Load() == 2 })
	post("r-3", "5", img)
	waitFor(t, "lượt ảnh thứ ba nhận câu bận ngay", func() bool { return e.chat.hits() == 1 })
	if cb := e.callbackN(0); cb.text() != busyAnswer {
		t.Errorf("lượt ảnh thứ ba: %+v, muốn câu bận", cb)
	}
	post("r-4", "7", nil)
	waitFor(t, "câu chữ phòng khác vẫn chạy khi hai lượt ảnh còn treo", func() bool { return e.chat.hits() == 2 })
	if n := s.hits.Load(); n != 2 {
		t.Errorf("máy chủ ảnh bị gọi %d lần, muốn 2 (lượt thứ ba không tải)", n)
	}
	close(release)
	e.b.wg.Wait()
	mu.Lock()
	defer mu.Unlock()
	if peak != 2 || e.chat.hits() != 4 || e.up.hits() != 3 {
		t.Errorf("đồng thời tối đa %d, callback %d, model %d; muốn 2, 4, 3", peak, e.chat.hits(), e.up.hits())
	}
	if !strings.Contains(e.logs.String(), `"kết quả"="hết chỗ tải ảnh"`) {
		t.Errorf("thiếu dòng log hết chỗ:\n%s", e.logs)
	}
}

// Phần tử attachments sai khuôn bị bỏ ở cầu thật: câu hỏi vẫn 202 và đi đường không-ảnh (phòng đọc ảnh, câu trỏ ảnh ⇒ câu hỏi lại KO-15), 0 lần tải; phần
// tử tốt bên cạnh vẫn được đọc; attachments không phải mảng ⇒ đường thường; mỗi câu có phần tử bị bỏ một dòng log "tệp bị bỏ", lý do ngắn, không URL.
func TestAnhPhanTuSaiBiBo(t *testing.T) {
	e, s, _ := anhEnv(t, traAnh(pngAnh(8, 6)), chatOK("đáp ảnh"), nil)
	if cbs := e.hoiAnh("5", "r-1", "@bot trong ảnh có gì", anhKem("https://İmg.example.com/duong-bi-mat/a.png")); s.hits.Load() != 0 || e.up.hits() != 0 ||
		len(cbs) != 1 || cbs[0].text() != defaultImageRefReply {
		t.Errorf("URL không-ASCII: tải %d, model %d, callback %+v; muốn bỏ phần tử, câu hỏi lại KO-15", s.hits.Load(), e.up.hits(), cbs)
	}
	mix := append(anhKem("https://anh.example.com/duong-bi-mat/a.png"), anhKem("http://anh.example.com/duong-bi-mat/b.png")...)
	cbs := e.hoiAnh("5", "r-2", "@bot trong ảnh có gì", mix)
	if _, _, last := anhReq(t, e.up.bodyN(t, 0)); s.hits.Load() != 1 || len(last) != 2 || len(cbs) != 1 || !strings.HasPrefix(cbs[0].text(), defaultImageLabel) {
		t.Errorf("một tốt một xấu: tải %d, phần gửi model %d, callback %+v; muốn đọc đúng ảnh tốt", s.hits.Load(), len(last), cbs)
	}
	if c := e.post(e.body(map[string]any{"conversation_id": "5", "request_id": "r-3", "question": "@bot giá bao nhiêu", "attachments": "chuỗi"})); c != http.StatusAccepted {
		t.Fatalf("attachments là chuỗi → %d", c)
	}
	e.b.wg.Wait()
	if _, msgs := chatReq(t, e.up.bodyN(t, 1)); msgs[len(msgs)-1].Content != "[người 300] giá bao nhiêu" {
		t.Errorf("attachments là chuỗi: tin cuối %+v", msgs[len(msgs)-1])
	}
	logs := e.logs.String()
	if strings.Count(logs, `msg="tệp bị bỏ"`) != 3 || !strings.Contains(logs, "ASCII") || !strings.Contains(logs, "không phải mảng") ||
		strings.Contains(logs, "duong-bi-mat") {
		t.Errorf("dòng log tệp bị bỏ sai:\n%s", logs)
	}
}

// relation=recent (ảnh gửi gần trước câu hỏi) mà ảnh cũ hơn câu hỏi quá recentWindow (luật giờ KO-18 không áp, xem TestAnhRecentTheoGio): chỉ đi đường
// ảnh khi câu (đã bỏ @bot) trỏ tới ảnh hoặc chỉ là lời gọi; câu tra kho thuần đi đường thường — phòng EAIS hỏi EAIS, phòng llm hỏi model dạng chữ —, 0 lần
// tải. self / quoted luôn đi đường ảnh.
func TestAnhRecent(t *testing.T) {
	for _, c := range []struct {
		room, rel, q string
		anh          bool
	}{
		{"5", "recent", "@bot giá bao nhiêu", false},
		{"2", "recent", "@bot quy trình pha thế nào", false},
		{"5", "recent", "@bot trong ảnh có gì", true},
		{"2", "recent", "@bot như hình trên bị gì", true},
		{"5", "recent", "@bot", true},
		{"5", "quoted", "@bot giá bao nhiêu", true},
		{"2", "self", "@bot quy trình pha thế nào", true},
	} {
		e, s, ea := anhEnv(t, traAnh(pngAnh(8, 6)), chatOK("đáp"), nil)
		att := anhKem("https://anh.example.com/a.png")
		att[0]["relation"], att[0]["sent_at"] = c.rel, time.Now().Add(-10*time.Minute).UTC().Format(time.RFC3339)
		cbs := e.hoiAnh(c.room, "r-1", c.q, att)
		gotAnh := s.hits.Load() == 1 && len(cbs) == 1 && strings.HasPrefix(cbs[0].text(), defaultImageLabel)
		switch {
		case gotAnh != c.anh:
			t.Errorf("phòng %s, %s, %q: đường ảnh %v (tải %d, callback %+v), muốn %v", c.room, c.rel, c.q, gotAnh, s.hits.Load(), cbs, c.anh)
		case !c.anh && c.room == "2" && (ea.hits() != 1 || e.up.hits() != 0):
			t.Errorf("phòng EAIS, %q: EAIS %d, model %d; muốn hỏi EAIS", c.q, ea.hits(), e.up.hits())
		case !c.anh && c.room == "5":
			if _, msgs := chatReq(t, e.up.bodyN(t, 0)); msgs[len(msgs)-1].Content != "[người 300] giá bao nhiêu" {
				t.Errorf("phòng llm, %q: tin cuối %+v", c.q, msgs[len(msgs)-1])
			}
		}
	}
}

// relation=recent theo GIỜ (KO-18): câu hỏi có sent_at và ảnh recent gửi trong ≤ recentWindow (60 s) TRƯỚC câu hỏi ⇒ đường ảnh dù câu không nhắc chữ
// "ảnh" (ca thật: đăng ảnh rồi 13–17 s sau gõ "nguyên nhân là gì"). 61 s, ảnh SAU câu hỏi, hay câu hỏi thiếu sent_at ⇒ luật chữ cũ: câu tra kho thuần đi
// đường thường — phòng EAIS hỏi EAIS —, 0 lần tải.
func TestAnhRecentTheoGio(t *testing.T) {
	q := time.Now().UTC().Truncate(time.Second)
	for _, c := range []struct {
		ten    string
		cau    any // sent_at của câu hỏi; nil = vắng
		anhLuc time.Time
		anh    bool
	}{
		{"cùng giây", q.Format(time.RFC3339), q, true},
		{"ảnh trước 13 s", q.Format(time.RFC3339), q.Add(-13 * time.Second), true},
		{"ảnh trước đúng 60 s", q.Format(time.RFC3339), q.Add(-60 * time.Second), true},
		{"ảnh trước 61 s", q.Format(time.RFC3339), q.Add(-61 * time.Second), false},
		{"ảnh sau câu 1 s", q.Format(time.RFC3339), q.Add(time.Second), false},
		{"câu thiếu sent_at", nil, q.Add(-13 * time.Second), false},
	} {
		for _, room := range []string{"2", "5"} {
			e, s, ea := anhEnv(t, traAnh(pngAnh(8, 6)), chatOK("đáp"), nil)
			att := anhKem("https://anh.example.com/a.png")
			att[0]["relation"], att[0]["sent_at"] = "recent", c.anhLuc.Format(time.RFC3339)
			over := map[string]any{"conversation_id": room, "request_id": "r-1", "question": "@bot nguyên nhân là gì", "sent_at": c.cau, "attachments": att}
			if code := e.post(e.body(over)); code != http.StatusAccepted {
				t.Fatalf("%s, phòng %s: webhook %d", c.ten, room, code)
			}
			e.b.wg.Wait()
			gotAnh := s.hits.Load() == 1 && e.chat.hits() == 1 && strings.HasPrefix(e.callbackN(0).text(), defaultImageLabel)
			switch {
			case gotAnh != c.anh:
				t.Errorf("%s, phòng %s: đường ảnh %v (tải %d), muốn %v", c.ten, room, gotAnh, s.hits.Load(), c.anh)
			case !c.anh && (s.hits.Load() != 0 || room == "2" && (ea.hits() != 1 || e.up.hits() != 0)):
				t.Errorf("%s, phòng %s: tải %d, EAIS %d, model %d; muốn đường thường", c.ten, room, s.hits.Load(), ea.hits(), e.up.hits())
			}
		}
	}
}

// Ảnh gửi model theo thứ tự THỜI GIAN, cũ → mới (KO-18): bên chat xếp mới nhất trước, mà câu "như hình trên" cần ảnh cũ đứng trước. Xếp theo sent_at của
// từng ảnh; cùng sent_at thì đảo thứ tự nhận. Thứ tự nhận ở đây cố ý KHÔNG đơn điệu, để chỉ đảo thứ tự nhận, chỉ xếp theo sent_at hay giữ nguyên đều ra sai.
// Máy chủ ảnh trả byte theo đường dẫn, nên phần ảnh gửi model buộc đúng với URL. Lời dặn ảnh mặc định nói thứ tự.
func TestAnhThuTuThoiGian(t *testing.T) {
	anh := map[string][]byte{"/a.png": pngAnh(1, 1), "/b.png": pngAnh(2, 1), "/c.png": pngAnh(3, 1), "/d.png": pngAnh(4, 1)}
	e, _, _ := anhEnv(t, func(_ int, w http.ResponseWriter, r *http.Request) { _, _ = w.Write(anh[r.URL.Path]) }, chatOK("đáp"), nil)
	att := anhKem("https://anh.example.com/c.png", "https://anh.example.com/d.png", "https://anh.example.com/b.png", "https://anh.example.com/a.png")
	q := time.Now().UTC()
	for i, lui := range []time.Duration{10 * time.Second, 0, 10 * time.Second, 30 * time.Second} { // nhận c, d (mới nhất), b (cùng giây với c), a (cũ nhất)
		att[i]["sent_at"] = q.Add(-lui).Format(time.RFC3339)
	}
	e.hoiAnh("5", "r-1", "@bot như hình trên bị gì", att)
	_, _, last := anhReq(t, e.up.bodyN(t, 0))
	var got, want []string
	for _, p := range last[1:] {
		got = append(got, p.ImageURL.URL)
	}
	for _, k := range []string{"/a.png", "/b.png", "/c.png", "/d.png"} {
		want = append(want, dataURI("image/png", anh[k]))
	}
	if !slices.Equal(got, want) {
		t.Errorf("thứ tự ảnh gửi model sai: %d phần, muốn a, b, c, d", len(got))
	}
	if !strings.Contains(defaultImagePrompt, "theo thứ tự gửi, cũ trước") {
		t.Error("lời dặn ảnh mặc định không nói thứ tự ảnh")
	}
}

// attachments rất dài (KO-18): phần tử thứ maxAttachments+1 trở đi bị bỏ mà không cấp phát theo số phần tử — ~100 nghìn phần tử SỐ (ca xấu nhất: đọc-bỏ
// phần tử số bằng json.Decoder cấp phát mỗi phần tử) trong trần thân thì số lần cấp phát của decodeInbound chỉ hơn mảng 5 phần tử một hằng nhỏ (bộ đệm bộ
// giải mã nhân đôi: ~log₂ cỡ thân), không phải ~100 nghìn. Ngữ nghĩa giữ: giữ 4 phần tử đầu, một lý do bỏ "quá 4 phần tử".
func TestAnhMangLonKhongCapPhatTuyenTinh(t *testing.T) {
	js, _ := json.Marshal(map[string]any{"attachments": anhKem("https://a.example.com/1", "https://a.example.com/2", "https://a.example.com/3",
		"https://a.example.com/4")})
	body := func(extra int) []byte {
		return []byte(strings.TrimSuffix(string(js), "]}") + strings.Repeat(",1", extra) + "]}")
	}
	nho, lon := body(1), body(100_000)
	if len(lon) > maxBody {
		t.Fatalf("thân %d byte vượt trần %d", len(lon), maxBody)
	}
	for extra, b := range map[int][]byte{1: nho, 100_000: lon} {
		in, err := decodeInbound(b)
		if err != nil || len(in.Attachments) != 4 || len(in.Dropped) != 1 || !strings.Contains(in.Dropped[0], "quá 4 phần tử") {
			t.Errorf("%d phần tử thừa: lỗi %v, giữ %d, lý do %q", extra, err, len(in.Attachments), in.Dropped)
		}
	}
	if _, err := decodeInbound([]byte(strings.TrimSuffix(string(lon), "]}") + ",{]}")); err == nil {
		t.Error("JSON hỏng sau phần tử thứ 5 mà không lỗi: phần không đọc vẫn phải được kiểm cú pháp")
	}
	a := testing.AllocsPerRun(5, func() { _, _ = decodeInbound(nho) })
	b := testing.AllocsPerRun(5, func() { _, _ = decodeInbound(lon) })
	t.Logf("cấp phát: 5 phần tử %.0f, 100 004 phần tử %.0f", a, b)
	if b > a+64 {
		t.Errorf("cấp phát tăng theo số phần tử: 5 phần tử %.0f lần, 100 004 phần tử %.0f lần", a, b)
	}
}

// Lịch sử: lượt ảnh đã giao ghi [câu hỏi gắn nhãn, chữ đã giao bỏ IMAGE_LABEL] — không ảnh, không base64, không URL; lượt sau (chữ) gửi model lịch sử đó.
// Câu giao có chuỗi giống bí mật (đọc từ ảnh) thì không vào lịch sử.
func TestAnhLichSuKhongCoAnh(t *testing.T) {
	for _, room := range []string{"5", "2"} {
		e, _, _ := anhEnv(t, traAnh(pngAnh(8, 6)), chatOK("Mẫu bị rỗ.\n\nDo bọt khí."), map[string]string{"EAIS_FALLBACK_LLM": "1"})
		cbs := e.hoiAnh(room, "r-1", "@bot nguyên nhân là gì", anhKem("https://anh.example.com/duong-bi-mat/a.png"))
		if len(cbs) != 1 {
			t.Fatalf("phòng %s: %d callback", room, len(cbs))
		}
		want := []chatMessage{{"user", "[người 300] nguyên nhân là gì"}, {"assistant", "Mẫu bị rỗ.\n\nDo bọt khí."}}
		if h := e.b.ans.(*llmAnswerer).hist.get(room, time.Now()); !slices.Equal(h, want) {
			t.Errorf("phòng %s: lịch sử %+v, muốn %+v", room, h, want)
		}
		if room == "5" {
			e.hoiAnh(room, "r-2", "còn cách khắc phục?", nil)
			body := string(e.up.bodyN(t, 1))
			if _, msgs := chatReq(t, e.up.bodyN(t, 1)); !slices.Equal(msgs[1:3], want) || strings.Contains(body, "base64") || strings.Contains(body, "duong-bi-mat") {
				t.Errorf("lượt sau: %s", body)
			}
		}
	}
	e, _, _ := anhEnv(t, traAnh(pngAnh(8, 6)), chatOK("Trong ảnh có khoá sk-abcdefghij0123456789zzzz."), nil)
	e.hoiAnh("5", "r-1", "đọc giúp", anhKem("https://anh.example.com/a.png"))
	if h := e.b.ans.(*llmAnswerer).hist.get("5", time.Now()); len(h) != 0 {
		t.Errorf("câu giao có chuỗi giống bí mật mà lịch sử có %+v", h)
	}
}

// Log lượt ảnh: một dòng "ảnh" với số ảnh, host, tổng byte, ms tải, kết quả — không đường dẫn URL, không base64, không câu hỏi, không câu trả lời.
func TestAnhLogKhongNoiDung(t *testing.T) {
	p := pngAnh(8, 6)
	e, _, _ := anhEnv(t, traAnh(p), chatOK("câu trả lời riêng tư"), nil)
	e.hoiAnh("5", "r-1", testQuestion, anhKem("https://anh.example.com/duong-bi-mat/a.png", "https://anh2.example.com/duong-bi-mat/b.png"))
	logs := e.logs.String()
	for _, want := range []string{`msg=ảnh `, `"số ảnh"=2`, "host=anh.example.com,anh2.example.com", fmt.Sprintf(`"tổng byte"=%d`, 2*len(p)), `"ms tải"=`,
		`"kết quả"="dùng model"`} {
		if !strings.Contains(logs, want) {
			t.Errorf("log thiếu %q:\n%s", want, logs)
		}
	}
	for _, cam := range []string{"duong-bi-mat", "base64", base64.StdEncoding.EncodeToString(p)[:16], testQuestion, "câu trả lời riêng tư"} {
		if strings.Contains(logs, cam) {
			t.Errorf("log lộ %q:\n%s", cam, logs)
		}
	}
}

// Cấu hình đường ảnh: mặc định tắt (IMAGE_ROOMS rỗng); IMAGE_ROOMS cần IMAGE_HOSTS và MODE=llm; phòng / host sai dạng là lỗi khởi động; mặc định trần.
func TestCauHinhAnh(t *testing.T) {
	load := func(vars map[string]string) (config, error) {
		return loadConfig(func(k string) string { return vars[strings.TrimPrefix(k, envPrefix)] })
	}
	base := map[string]string{"KEY": "k", "CALLBACK_HOSTS": "a:1", "LLM_BASE_URL": "http://127.0.0.1:1", "LLM_MODEL": "m"}
	if c, err := load(base); err != nil || len(c.ImageRooms) != 0 || c.ImageMaxBytes != 20<<20 || c.ImageMaxInflight != 2 ||
		c.ImagePrompt != defaultImagePrompt || c.ImageLabel != defaultImageLabel || c.ImageFailReply != defaultImageFailReply {
		t.Errorf("mặc định: %+v %v", c, err)
	}
	vars := maps.Clone(base)
	vars["IMAGE_ROOMS"] = "2,7"
	if _, err := load(vars); err == nil || !strings.Contains(err.Error(), "IMAGE_HOSTS") {
		t.Errorf("IMAGE_ROOMS mà thiếu IMAGE_HOSTS: %v", err)
	}
	vars["IMAGE_HOSTS"] = " .Cdn.Example , files.example "
	if c, err := load(vars); err != nil || !c.ImageRooms["2"] || !c.ImageRooms["7"] || len(c.ImageRooms) != 2 || !slices.Equal(c.ImageHosts, []string{"cdn.example", "files.example"}) {
		t.Errorf("IMAGE_ROOMS=2,7: %+v %v %v", c.ImageRooms, c.ImageHosts, err)
	}
	eais := maps.Clone(vars)
	eais["MODE"], eais["EAIS_URL"], eais["EAIS_TOKEN"] = "eais", "http://127.0.0.1:2", "t"
	if _, err := load(eais); err == nil || !strings.Contains(err.Error(), "IMAGE_ROOMS chỉ dùng với MODE=llm") {
		t.Errorf("MODE=eais kèm IMAGE_ROOMS: %v", err)
	}
	for k, bad := range map[string][]string{
		"IMAGE_ROOMS":        {"02", "0", "x", "2;7", strings.Repeat("1", maxIDDigits+1)},
		"IMAGE_HOSTS":        {"https://cdn.example", "cdn.example:443", "example", "cdn_x.example", "*.cdn.example", "cdn.example/a", "cdn..example", "-cdn.example"},
		"IMAGE_MAX_BYTES":    {"0", "x"},
		"IMAGE_MAX_INFLIGHT": {"0", "-1"},
	} {
		for _, v := range bad {
			bv := maps.Clone(vars)
			bv[k] = v
			if _, err := load(bv); err == nil || !strings.Contains(err.Error(), k) {
				t.Errorf("%s=%q mà không lỗi: %v", k, v, err)
			}
		}
	}
	hostsOnly := maps.Clone(base)
	hostsOnly["IMAGE_HOSTS"] = "cdn.example"
	if c, err := load(hostsOnly); err != nil || len(c.ImageRooms) != 0 {
		t.Errorf("chỉ IMAGE_HOSTS (đường ảnh vẫn tắt): %+v %v", c.ImageRooms, err)
	}
}

// webpSize đọc đúng cỡ của ảnh WebP thật ở cả ba dạng khối đầu (cả ba là 37×23); đầu cụt / khối lạ là lỗi.
func TestAnhWebpCo(t *testing.T) {
	for ten, b := range map[string][]byte{"VP8": webpMat, "VP8L": webpKhongMat, "VP8X": webpAlpha} {
		if w, h, err := webpSize(b); err != nil || w != 37 || h != 23 {
			t.Errorf("%s: %d×%d %v, muốn 37×23", ten, w, h, err)
		}
	}
	for ten, b := range map[string][]byte{"cụt": webpAlpha[:29], "khối lạ": append([]byte("RIFF\x00\x00\x00\x00WEBPVP8Z"), make([]byte, 20)...)} {
		if _, _, err := webpSize(b); err == nil {
			t.Errorf("%s: không lỗi", ten)
		}
	}
}
