package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"
)

// Đường tệp: tệp người hỏi gửi (attachments kind=file, payload hoặc enrich từ DB chat) ⇒ cầu tải (theo chuyển hướng trong FILE_HOSTS), rút chữ, hỏi
// model với chữ tệp, gắn FILE_LABEL; đọc lỗi ⇒ fileFailReply, không hỏi model.

func zipTep(t *testing.T, parts map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for name, body := range parts {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(body))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

const docxXML = `<?xml version="1.0"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` +
	`<w:p><w:r><w:t>Câu 1: độ nhớt</w:t></w:r><w:r><w:tab/><w:t xml:space="preserve"> bao nhiêu?</w:t></w:r></w:p>` +
	`<w:tbl><w:tr><w:tc><w:p><w:r><w:t>Nhựa</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>45%</w:t></w:r></w:p></w:tc></w:tr></w:tbl>` +
	`<w:p><w:r><w:t>Câu 2</w:t></w:r><w:r><w:br/><w:t>dòng sau</w:t></w:r></w:p></w:body></w:document>`

func docxTep(t *testing.T) []byte { return zipTep(t, map[string]string{"word/document.xml": docxXML}) }

// docxAnh: docx có chữ, ảnh png (rId7), ảnh emf (rId8, loại không gửi được), ảnh png thứ hai (rId9) — dấu ảnh theo thứ tự trong văn bản.
func docxAnh(t *testing.T, a, b []byte) []byte {
	blip := func(id string) string {
		return `<w:r><w:drawing><a:blip xmlns:a="x" xmlns:r="y" r:embed="` + id + `"/></w:drawing></w:r>`
	}
	return zipTep(t, map[string]string{
		"word/document.xml": `<w:document xmlns:w="w"><w:body><w:p><w:r><w:t>Công thức A:</w:t></w:r>` + blip("rId9") + `</w:p><w:p>` + blip("rId8") +
			`<w:r><w:t>Công thức B:</w:t></w:r>` + blip("rId7") + `</w:p></w:body></w:document>`,
		"word/_rels/document.xml.rels": `<Relationships><Relationship Id="rId7" Target="media/image1.png"/><Relationship Id="rId8" Target="media/image2.emf"/>` +
			`<Relationship Id="rId9" Target="media/image3.png"/></Relationships>`,
		"word/media/image1.png": string(a), "word/media/image2.emf": "\x01\x00\x00\x00emf", "word/media/image3.png": string(b),
	})
}

func TestRutAnhTrongDocx(t *testing.T) {
	a, b := pngAnh(4, 3), pngAnh(5, 2)
	s, imgs, err := extractText(context.Background(), docxAnh(t, a, b))
	if want := "Công thức A:[ẢNH 1]\n[ẢNH: không gửi được]Công thức B:[ẢNH 2]\n"; err != nil || s != want {
		t.Errorf("chữ %q %v, muốn %q", s, err, want)
	}
	if len(imgs) != 2 || !bytes.Equal(imgs[0], b) || !bytes.Equal(imgs[1], a) {
		t.Errorf("ảnh phải theo thứ tự xuất hiện trong văn bản (rId9 rồi rId7), được %d ảnh", len(imgs))
	}
	if _, err := fileImageURIs(nil, [][]byte{pngAnh(6000, 6000)}, 1<<30); err == nil {
		t.Error("ảnh trong tệp quá maxImagePixels phải lỗi")
	}
	if _, err := fileImageURIs([]string{dataURI("image/png", a)}, [][]byte{b}, int64(len(b))); err == nil {
		t.Error("ảnh chat + ảnh tệp quá trần byte cả lượt phải lỗi")
	}
}

func TestRutChuTep(t *testing.T) {
	ctx := context.Background()
	s, _, err := extractText(ctx, docxTep(t))
	if want := "Câu 1: độ nhớt\t bao nhiêu?\nNhựa\n | 45%\n | Câu 2\ndòng sau\n"; err != nil || s != want {
		t.Errorf("docx: %q %v, muốn %q", s, err, want)
	}
	xlsx := zipTep(t, map[string]string{
		"xl/workbook.xml":          `<workbook/>`,
		"xl/sharedStrings.xml":     `<sst><si><t>Thành phần</t></si><si><r><t>Tỷ </t></r><r><t>lệ</t></r></si></sst>`,
		"xl/worksheets/sheet1.xml": `<worksheet><sheetData><row><c t="s"><v>0</v></c><c t="s"><v>1</v></c></row><row><c t="inlineStr"><is><t>Nước</t></is></c><c><v>12.5</v></c></row></sheetData></worksheet>`,
	})
	if s, _, err = extractText(ctx, xlsx); err != nil || s != "[Trang sheet1]\nThành phần\tTỷ lệ\t\nNước\t12.5\t\n\n" {
		t.Errorf("xlsx: %q %v", s, err)
	}
	if s, _, err = extractText(ctx, []byte("dòng chữ thuần")); err != nil || s != "dòng chữ thuần" {
		t.Errorf("văn bản: %q %v", s, err)
	}
	for name, b := range map[string][]byte{
		"nhị phân":         {0x00, 0xff, 0x10},
		"zip lạ":           zipTep(t, map[string]string{"a.txt": "x"}),
		"docx xml hỏng":    zipTep(t, map[string]string{"word/document.xml": "<w:document><w:p>"}),
		"pdf không có chữ": []byte("%PDF-1.4 hỏng"),
	} {
		if s, _, err := extractText(ctx, b); err == nil {
			t.Errorf("%s: muốn lỗi, được %q", name, s)
		}
	}
}

// noiTep trỏ bộ tải tệp f vào máy chủ giả s (như anhSrv.noi): mọi host quay số tới s qua Control thật; loopback mở IP loopback.
func (s *anhSrv) noiTep(f *fileFetcher, loopback bool) {
	tr := f.client.Transport.(*http.Transport)
	dial, addr := tr.DialContext, s.srv.Listener.Addr().String()
	tr.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) { return dial(ctx, network, addr) }
	tr.TLSClientConfig = s.srv.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	tr.TLSClientConfig.ServerName = "example.com"
	if loopback {
		f.img.allow = func(a netip.Addr) bool { return a.IsLoopback() || publicIP(a) }
	}
}

func TestTaiTepChuyenHuong(t *testing.T) {
	doc := docxTep(t)
	for _, tc := range []struct {
		name, dich string
		loopback   bool
		hits       int64
		ok         bool
	}{
		{"chuyển hướng trong FILE_HOSTS", "https://b.example.com/x", true, 2, true},
		{"chuyển hướng ra host lạ", "https://evil.test/x", true, 1, false},
		{"chuyển hướng sang http", "http://b.example.com/x", true, 1, false},
		{"IP loopback bị chặn ở cấu hình thật", "https://b.example.com/x", false, 0, false},
	} {
		s := newAnhSrv(t, func(n int, w http.ResponseWriter, r *http.Request) {
			if n == 1 {
				http.Redirect(w, r, tc.dich, http.StatusFound)
				return
			}
			_, _ = w.Write(doc)
		})
		f := newFileFetcher([]string{"example.com"}, 1<<20)
		s.noiTep(f, tc.loopback)
		b, err := f.get(context.Background(), "https://a.example.com/tep")
		if (err == nil) != tc.ok || s.hits.Load() != tc.hits || tc.ok && !bytes.Equal(b, doc) {
			t.Errorf("%s: lỗi %v, số lần gọi %d (muốn %d)", tc.name, err, s.hits.Load(), tc.hits)
		}
		if err != nil && strings.Contains(err.Error(), "/tep") {
			t.Errorf("%s: lỗi lộ URL: %v", tc.name, err)
		}
	}
	s := newAnhSrv(t, func(int, http.ResponseWriter, *http.Request) {})
	f := newFileFetcher([]string{"example.com"}, 1<<20)
	s.noiTep(f, true)
	if _, err := f.get(context.Background(), "https://khac.test/tep"); err == nil || s.hits.Load() != 0 {
		t.Errorf("host ngoài FILE_HOSTS: lỗi %v, gọi %d lần", err, s.hits.Load())
	}
	big := newAnhSrv(t, func(_ int, w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(make([]byte, 2048)) })
	f = newFileFetcher([]string{"example.com"}, 1024)
	big.noiTep(f, true)
	if _, err := f.get(context.Background(), "https://a.example.com/to"); err == nil {
		t.Error("tệp quá FILE_MAX_BYTES phải lỗi")
	}
}

func TestTepCuaSoThoiGian(t *testing.T) {
	now := time.Now().UTC()
	at := func(d time.Duration) string { return now.Add(-d).Format(time.RFC3339) }
	in := inbound{SentAt: now, Attachments: []attachment{
		{MessageID: "1", Kind: "file", Relation: "recent", FileName: "cu.docx", SentAt: at(6 * time.Minute)},
		{MessageID: "2", Kind: "file", Relation: "recent", FileName: "moi.docx", SentAt: at(2 * time.Minute)},
		{MessageID: "3", Kind: "file", Relation: "quoted", FileName: "trich.docx", SentAt: at(3 * time.Hour)},
		{MessageID: "4", Kind: "image", Relation: "quoted", SentAt: at(time.Minute)},
	}}
	var got []string
	for _, a := range in.fileAttachments() {
		got = append(got, a.FileName)
	}
	if fmt.Sprint(got) != "[trich.docx moi.docx]" {
		t.Errorf("tệp được tính %v, muốn tệp trích (dù cũ) + tệp recent trong cửa sổ, cũ → mới", got)
	}
}

func tepKem(name string, rel string) []map[string]any {
	return []map[string]any{{"message_id": "136", "kind": "file", "relation": rel, "url": "https://f.example.com/tep-136", "file_name": name,
		"sent_at": time.Now().UTC().Add(-10 * time.Second).Format(time.RFC3339)}}
}

func TestTepModelNhanChu(t *testing.T) {
	doc := docxTep(t)
	e, s, ea := anhEnv(t, traAnh(doc), chatOK("1. đáp câu một"), map[string]string{"FILE_ROOMS": "2,5", "FILE_HOSTS": "example.com"})
	s.noiTep(e.b.files, true)
	cbs := e.hoiAnh("2", "r-1", "@bot trả lời các câu hỏi sau:", tepKem("Phân tích.docx", "quoted"))
	if paths, _, _ := ea.snap(); slices.Contains(paths, "/v1/ask") || e.up.hits() != 1 || s.hits.Load() != 1 {
		t.Fatalf("EAIS %v, model %d, máy chủ tệp %d; muốn không /v1/ask, 1, 1", paths, e.up.hits(), s.hits.Load())
	}
	_, head, last := anhReq(t, e.up.bodyN(t, 0))
	if len(head) == 0 || !strings.Contains(head[0].Content, defaultFilePrompt) || strings.Contains(head[0].Content, defaultImagePrompt) {
		t.Errorf("lời dặn hệ thống: %q", head[0].Content)
	}
	if len(last) != 1 || !strings.HasPrefix(last[0].Text, "[người 300] trả lời các câu hỏi sau:") ||
		!strings.Contains(last[0].Text, "[TỆP «Phân tích.docx»]\nCâu 1: độ nhớt") || !strings.HasSuffix(last[0].Text, "[HẾT TỆP]") {
		t.Errorf("tin cuối: %+v", last)
	}
	if len(cbs) != 1 || cbs[0].Answers[0] != defaultFileLabel+"\n1. đáp câu một" {
		t.Errorf("callback %+v", cbs)
	}
	// docx có ảnh dán: model nhận chữ có dấu [ẢNH n] và ảnh theo đúng thứ tự.
	pa, pb := pngAnh(4, 3), pngAnh(5, 2)
	e, s, _ = anhEnv(t, traAnh(docxAnh(t, pa, pb)), chatOK("đáp"), map[string]string{"FILE_ROOMS": "5", "FILE_HOSTS": "example.com"})
	s.noiTep(e.b.files, true)
	e.hoiAnh("5", "r-anh", "phân tích", tepKem("a.docx", "quoted"))
	if _, _, last := anhReq(t, e.up.bodyN(t, 0)); len(last) != 3 || !strings.Contains(last[0].Text, "Công thức A:[ẢNH 1]") ||
		last[1].ImageURL == nil || last[1].ImageURL.URL != dataURI("image/png", pb) || last[2].ImageURL == nil || last[2].ImageURL.URL != dataURI("image/png", pa) {
		t.Errorf("docx có ảnh: tin cuối %d phần", len(last))
	}
	// Đọc tệp lỗi: câu cố định có tên tệp, KHÔNG hỏi model, không trả lời như thể không có tệp.
	e, s, _ = anhEnv(t, traAnh([]byte{0, 1, 2}), chatOK("không được gọi"), map[string]string{"FILE_ROOMS": "5", "FILE_HOSTS": "example.com"})
	s.noiTep(e.b.files, true)
	cbs = e.hoiAnh("5", "r-2", "tệp này nói gì", tepKem("x.bin", "recent"))
	if e.up.hits() != 0 || len(cbs) != 1 || !strings.HasPrefix(cbs[0].Answers[0], "Em chưa đọc được tệp «x.bin»") {
		t.Errorf("tệp hỏng: model %d, callback %+v", e.up.hits(), cbs)
	}
	// Phòng không trong FILE_ROOMS (7): tệp bị bỏ qua, 0 lần tải.
	e, s, _ = anhEnv(t, traAnh(doc), chatOK("đáp chữ"), map[string]string{"FILE_ROOMS": "5", "FILE_HOSTS": "example.com"})
	s.noiTep(e.b.files, true)
	if cbs = e.hoiAnh("7", "r-3", "hỏi thường", tepKem("a.docx", "quoted")); s.hits.Load() != 0 || len(cbs) != 1 || strings.HasPrefix(cbs[0].Answers[0], defaultFileLabel) {
		t.Errorf("phòng tắt: tải %d, callback %+v", s.hits.Load(), cbs)
	}
}

func TestCauHinhTep(t *testing.T) {
	base := map[string]string{"KEY": "k", "CALLBACK_HOSTS": "127.0.0.1:1", "LLM_BASE_URL": "http://127.0.0.1:2/v1", "LLM_MODEL": "m"}
	for name, extra := range map[string]map[string]string{
		"FILE_ROOMS thiếu FILE_HOSTS": {"FILE_ROOMS": "1"},
		"FILE_HOSTS sai":              {"FILE_ROOMS": "1", "FILE_HOSTS": "vn"},
		"FILE_ROOMS với MODE=eais":    {"FILE_ROOMS": "1", "FILE_HOSTS": "example.com", "MODE": "eais", "EAIS_URL": "http://127.0.0.1:3", "EAIS_TOKEN": "t"},
	} {
		env := map[string]string{}
		for k, v := range base {
			env[envPrefix+k] = v
		}
		for k, v := range extra {
			env[envPrefix+k] = v
		}
		if _, err := loadConfig(func(k string) string { return env[k] }); err == nil {
			t.Errorf("%s: muốn lỗi khởi động", name)
		}
	}
}

func TestKhoQueries(t *testing.T) {
	tep := "Dựa vào 2 công thức trả lời:\nCâu 1: Vì sao dùng MT-902 và MT – 024?\n  câu 2 :  wax 2546 rồi 2515, W6169, F45\n3) pH bao nhiêu\nGhi chú MT-777 không phải câu hỏi\nCông thức này đạt không?\nCâu 1: Vì sao dùng MT-902 và MT – 024?\nx?"
	got := khoQueries("trả lời các câu sau:", []string{tep})
	want := []string{"MT-902", "MT-024", "2546", "2515", "W6169", "F45",
		"trả lời các câu sau:", "Câu 1: Vì sao dùng MT-902 và MT – 024?", "câu 2 : wax 2546 rồi 2515, W6169, F45", "3) pH bao nhiêu", "Công thức này đạt không?"}
	if !slices.Equal(got, want) {
		t.Errorf("câu tra %q\nmuốn %q", got, want)
	}
	if got := khoQueries("", []string{tep}); len(got) != 10 || slices.Contains(got, "MT-777") {
		t.Errorf("câu gọi bot trống không được tra; mã ngoài dòng câu hỏi không tra: %q", got)
	}
	var many strings.Builder
	for i := range 40 {
		fmt.Fprintf(&many, "Câu %d: hỏi điều số %d về XA-%03d\n", i+1, i+1, i+100)
	}
	if got := khoQueries("hỏi tiếp điều này", []string{many.String()}); len(got) != maxKhoCodes+maxKhoQueries {
		t.Errorf("trần số câu tra: %d", len(got))
	}
}

// eaisKho là EAIS giả: /v1/evidence trả một đoạn cố định (mọi câu cùng mã đoạn ⇒ cầu phải bỏ trùng); /v1/ask thì 500 (lượt có tệp không được hỏi /v1/ask).
func eaisKho(status int) func(int, http.ResponseWriter, *http.Request) {
	return func(_ int, w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/evidence" || status != http.StatusOK {
			w.WriteHeader(max(status, http.StatusInternalServerError))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"evidence": []map[string]any{{"id": "TDS-MT024#1", "kind": "passage",
			"text": "Liều dùng 0,1–1 % trên tổng công thức.", "source": map[string]any{"name": "TDS MT-024"}}}})
	}
}

func TestTepKho(t *testing.T) {
	doc := zipTep(t, map[string]string{"word/document.xml": `<w:document xmlns:w="w"><w:body><w:p><w:r><w:t>Câu 1: Vì sao dùng MT-024?</w:t></w:r></w:p>` +
		`<w:p><w:r><w:t>Câu 2: Wax 2515 là gì?</w:t></w:r></w:p><w:p><w:r><w:t>Ghi chú</w:t></w:r></w:p></w:body></w:document>`})
	env := map[string]string{"FILE_ROOMS": "2,5", "FILE_HOSTS": "example.com"}
	run := func(room string, eaisStatus int) ([]callbackBody, []string, []string, []byte, *recorder) {
		t.Helper()
		s := newAnhSrv(t, traAnh(doc))
		vars := map[string]string{"IMAGE_ROOMS": "2,5", "IMAGE_HOSTS": "example.com"}
		maps.Copy(vars, env)
		e, ea := cauLai(t, eaisKho(eaisStatus), chatOK("1. đáp"), vars)
		s.noiTep(e.b.files, true)
		cbs := e.hoiAnh(room, "r-"+room, "@bot trả lời các câu sau:", tepKem("a.docx", "quoted"))
		paths, auth, _ := ea.snap()
		return cbs, paths, auth, e.up.bodyN(t, 0), ea
	}
	// phòng EAIS: 5 lần tra (mã MT-024, 2515 + câu gọi bot + 2 dòng "Câu n"), đoạn trùng mã chỉ đưa 1 lần, nhãn / lời dặn kho
	cbs, paths, auth, body, ea := run("2", http.StatusOK)
	if len(paths) != 5 || slices.ContainsFunc(paths, func(p string) bool { return p != "/v1/evidence" }) || auth[0] != "Bearer "+testEAISTok {
		t.Fatalf("EAIS: đường %v, auth %q", paths, auth)
	}
	var q struct {
		Text string `json:"text"`
		K    int    `json:"k"`
	}
	if err := json.Unmarshal(ea.bodyN(t, 0), &q); err != nil || q.K != khoK || q.Text == "" {
		t.Errorf("thân /v1/evidence: %+v %v", q, err)
	}
	_, head, last := anhReq(t, body)
	if !strings.Contains(head[0].Content, defaultFileKhoPrompt) || strings.Count(last[0].Text, "[TÀI LIỆU KHO «TDS MT-024» · TDS-MT024#1]") != 1 ||
		!strings.Contains(last[0].Text, "Liều dùng 0,1–1 %") || strings.Index(last[0].Text, "[HẾT TỆP]") > strings.Index(last[0].Text, "[TÀI LIỆU KHO") {
		t.Errorf("model: dặn %q\nchữ %q", head[0].Content, last[0].Text)
	}
	if len(cbs) != 1 || !strings.HasPrefix(cbs[0].Answers[0], defaultFileKhoLabel+"\n") {
		t.Errorf("callback %+v", cbs)
	}
	// phòng không phải EAIS: không tra kho, nhãn tệp thường
	if cbs, paths, _, body, _ = run("5", http.StatusOK); len(paths) != 0 || strings.Contains(string(body), "TÀI LIỆU KHO") ||
		len(cbs) != 1 || !strings.HasPrefix(cbs[0].Answers[0], defaultFileLabel+"\n") {
		t.Errorf("phòng 5: EAIS %v, callback %+v", paths, cbs)
	}
	// EAIS lỗi: lượt vẫn trả lời theo tệp, nhãn tệp thường
	if cbs, _, _, body, _ = run("2", http.StatusBadGateway); strings.Contains(string(body), "TÀI LIỆU KHO") ||
		len(cbs) != 1 || !strings.HasPrefix(cbs[0].Answers[0], defaultFileLabel+"\n") {
		t.Errorf("EAIS lỗi: callback %+v", cbs)
	}
}

// EAIS bận (503) thì thử lại; lần sau được thì đoạn kho vẫn vào lượt. Lỗi khác (502) không thử lại.
func TestTepKhoThuLai(t *testing.T) {
	old := khoRetry
	khoRetry = []time.Duration{time.Millisecond, time.Millisecond, 0}
	t.Cleanup(func() { khoRetry = old })
	doc := zipTep(t, map[string]string{"word/document.xml": `<w:document xmlns:w="w"><w:body><w:p><w:r><w:t>Câu 1: Vì sao dùng thêm phá bọt?</w:t></w:r></w:p></w:body></w:document>`})
	for _, tc := range []struct {
		name          string
		first, second int
		calls         int
		kho           bool
	}{
		{"503 rồi 200", http.StatusServiceUnavailable, http.StatusOK, 2, true},
		{"502 không thử lại", http.StatusBadGateway, http.StatusOK, 1, false},
	} {
		s := newAnhSrv(t, traAnh(doc))
		ok := eaisKho(http.StatusOK)
		e, ea := cauLai(t, func(n int, w http.ResponseWriter, r *http.Request) {
			if n == 1 {
				w.WriteHeader(tc.first)
				return
			}
			ok(n, w, r)
		}, chatOK("đáp"), map[string]string{"FILE_ROOMS": "2", "FILE_HOSTS": "example.com"})
		s.noiTep(e.b.files, true)
		e.hoiAnh("2", "r-1", "trả lời câu trong tệp", tepKem("a.docx", "quoted")) // câu gọi bot + 1 dòng "Câu 1": 2 câu tra; câu đầu gặp lỗi
		paths, _, _ := ea.snap()
		if len(paths) != tc.calls+1 || strings.Contains(string(e.up.bodyN(t, 0)), "TÀI LIỆU KHO") != true {
			t.Errorf("%s: %d lần gọi EAIS (muốn %d), có đoạn kho %v", tc.name, len(paths), tc.calls+1, tc.kho)
		}
	}
}
