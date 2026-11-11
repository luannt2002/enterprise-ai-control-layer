package models

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

// Băm của lời dặn lõi TRƯỚC bước 10 (đo trên bản chụp cây trước khi sửa). Pack không khai gì thì lời dặn gửi model phải y hệt từng byte.
const (
	bamMessagesCu = "79fd467fddc78cf882b5a5120331a55e3318ceb26a36bb3144f39829123ef612"
	bamChatCu     = "98bd378eb69adddae6f08a5d3bde9488f40365d396e74b00b01da2a9ff3a510b"
)

// chatGia là máy chủ chat completions giả: ghi lời dặn hệ thống của lần gọi cuối, trả nội dung cho trước.
func chatGia(t *testing.T, content string) (*Chat, *string) {
	t.Helper()
	var system string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body chatBody
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &body)
		system = body.Messages[0].Content
		c, _ := json.Marshal(content)
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":`+string(c)+`},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`)
	}))
	t.Cleanup(srv.Close)
	return &Chat{caller: caller{Provider: ProtocolChat}, BaseURL: srv.URL + "/v1", APIKey: "k", Model: "m", MaxTokens: 64}, &system
}

var yeuCauMau = Request{Question: "Vì sao mẫu bị rỗ?", Evidence: []contracts.Evidence{{ID: "D#1", Text: "Độ nhớt 30 giây.", Source: contracts.SourceRef{Name: "Tài liệu mẫu"}}}}

// Pack không khai chế độ, không khai lời dặn: lời dặn gửi đi y hệt từng byte bản trước bước 10, khuôn JSON và cách đọc như cũ (claim không mang kiểu).
func TestLoiDanMacDinhYNhuCu(t *testing.T) {
	if got := fmt.Sprintf("%x", sha256.Sum256([]byte(messagesSystem))); got != bamMessagesCu {
		t.Errorf("messagesSystem đổi so với trước bước 10: băm %s", got)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256([]byte(chatSystem))); got != bamChatCu {
		t.Errorf("chatSystem đổi so với trước bước 10: băm %s", got)
	}
	m, system := chatGia(t, `{"answer": "Độ nhớt 30 giây.", "evidence_ids": ["D#1"]}`)
	d, err := m.Generate(context.Background(), yeuCauMau)
	if err != nil {
		t.Fatal(err)
	}
	if *system != chatSystem {
		t.Errorf("pack không khai gì: lời dặn phải đúng chatSystem, được %q", *system)
	}
	if len(d.Claims) != 1 || d.Claims[0].Kind != "" || d.Text != "Độ nhớt 30 giây." {
		t.Errorf("bản nháp chế độ cũ phải y như cũ, được %+v", d)
	}
	if systemFor(messagesSystem, "", Request{}) != messagesSystem {
		t.Error("Messages: pack không khai gì thì lời dặn phải đúng messagesSystem")
	}
}

// Lời dặn của pack (answer_prompt) chỉ THÊM vai trò trước luật lõi: chế độ chỉ bằng chứng giữ nguyên lời dặn cũ — cả luật sự thật (a)–(e) (soát vòng 2,
// nhỏ-2: (c) "không có" là câu trả lời, (d) nêu cả hai số, (e) ví dụ không phải kết quả đo — S9 không ép được) — và luật đọc thẻ của Chat. Chế độ kiến
// thức nghề: vai trò + luật ý có kiểu, mang cùng các luật sự thật cho ý bang_chung.
func TestLoiDanTheoPack(t *testing.T) {
	const vai = "Bạn là đồng nghiệp giỏi nghề, trả lời ngắn gọn."
	m, system := chatGia(t, `{"answer": "", "evidence_ids": []}`)
	if _, err := m.Generate(context.Background(), Request{Question: "x", Role: vai}); err != nil {
		t.Fatal(err)
	}
	if *system != vai+"\n\n"+chatSystem {
		t.Errorf("chế độ chỉ bằng chứng + lời dặn pack: vai trò + lời dặn lõi cũ nguyên vẹn; được %q", *system)
	}
	if got := systemFor(messagesSystem, "", Request{Role: vai}); got != vai+"\n\n"+messagesSystem {
		t.Errorf("Messages: vai trò + messagesSystem nguyên vẹn, được %q", got)
	}
	for _, luat := range []string{"chỉ dùng đoạn nói về đúng đối tượng đó", "Không tự viết số hiệu bảng, mục hay mã tài liệu", `"không có", "không áp dụng"`,
		"số khác nhau thì nêu cả hai", "Ví dụ minh hoạ hay khuyến nghị chung không phải kết quả đo", "giữ nguyên số"} {
		if !strings.Contains(coreExpert, luat) {
			t.Errorf("luật lõi của chế độ kiến thức nghề thiếu luật sự thật %q", luat)
		}
	}
	if _, err := m.Generate(context.Background(), Request{Question: "x", Role: vai, Expert: true}); err != nil {
		t.Fatal(err)
	}
	if *system != vai+"\n\n"+coreExpert+chatTags {
		t.Errorf("chế độ kiến thức nghề: vai trò + luật ý có kiểu + luật thẻ, được %q", *system)
	}
	if got := systemFor(messagesSystem, "", Request{Expert: true}); got != coreExpert {
		t.Errorf("chế độ kiến thức nghề không lời dặn pack: chỉ luật lõi, được %q", got)
	}
}

// Chế độ kiến thức nghề: model trả {"claims": [...]} — mỗi ý giữ kiểu, id bằng chứng; kiểu lạ ("tinh_ra") giữ nguyên để S9 chặn, khoá thừa
// ("numbers") bỏ qua. Không ý nào = từ chối (không có gì để nói); sai khuôn = không claim, không phải từ chối (S9 chặn).
func TestYCoKieuPhanTich(t *testing.T) {
	m, _ := chatGia(t, "```json\n"+`{"claims": [
	  {"kind": "bang_chung", "text": "Độ nhớt 30 giây.", "evidence_ids": ["D#1"], "numbers": [{"value": "30 giây", "kind": "bang_chung", "evidence_id": "D#1"}]},
	  {"kind": "kien_thuc_nghe", "text": "  Rỗ thường do bọt khí chưa thoát kịp.  ", "evidence_ids": []},
	  {"kind": "tinh_ra", "text": "2 kg × 2 % = 0,04 kg", "numbers": [{"value": "2 kg", "kind": "nguoi_hoi"}, {"value": "2 %", "kind": "bang_chung", "evidence_id": "D#1"}]},
	  {"kind": "kien_thuc_nghe", "text": "   "}
	]}`+"\n```")
	req := yeuCauMau
	req.Expert = true
	d, err := m.Generate(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Claims) != 3 || d.Refused || d.Text != "Độ nhớt 30 giây.\nRỗ thường do bọt khí chưa thoát kịp.\n2 kg × 2 % = 0,04 kg" {
		t.Fatalf("ba ý có chữ, nối bằng xuống dòng; được %+v", d)
	}
	c := d.Claims
	if c[0].Kind != contracts.ClaimEvidence || c[0].EvidenceIDs[0] != "D#1" || c[1].Kind != contracts.ClaimExpert || c[2].Kind != "tinh_ra" {
		t.Errorf("kiểu sai: %+v", c)
	}
	for _, raw := range []string{`{"claims": []}`, `{"claims": [{"kind": "kien_thuc_nghe", "text": ""}]}`} {
		m, _ := chatGia(t, raw)
		if d, err := m.Generate(context.Background(), req); err != nil || !d.Refused || len(d.Claims) != 0 {
			t.Errorf("%s: không ý nào = từ chối, được %+v %v", raw, d, err)
		}
	}
	for _, raw := range []string{`{"answer": "Độ nhớt 30 giây.", "evidence_ids": ["D#1"]}`, `văn xuôi`, `{"claims": null}`} {
		m, _ := chatGia(t, raw)
		if d, err := m.Generate(context.Background(), req); err != nil || d.Refused || len(d.Claims) != 0 {
			t.Errorf("%s: sai khuôn = không claim, không phải từ chối; được %+v %v", raw, d, err)
		}
	}
}
