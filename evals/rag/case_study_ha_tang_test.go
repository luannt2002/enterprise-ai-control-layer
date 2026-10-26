package ragcases

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/pipeline"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/platform/pgstore"
)

// Lượt lỗi hạ tầng / bên thứ ba (hay vết ghi lỗi bên thứ ba bị nuốt giữa lượt) là KHÔNG CHẤM ĐƯỢC, không phải "sai": tách khỏi bảng đạt /
// tổng và khỏi danh sách câu trượt, ket-qua.jsonl mang KhongCham + HaTang để bộ chấm bỏ qua. Lỗi của mã và lượt bị S9 chặn vẫn là sai.
func TestHaTangKhongChamDuoc(t *testing.T) {
	hoi := caChung{Ma: "q", Hoi: "Phạm vi?", Chua: []string{"phạm vi"}}
	rag := func(o contracts.Outcome, ans string) pipeline.Outcome {
		return pipeline.Outcome{Response: contracts.AskResponse{Outcome: o, Answer: ans}, Plan: contracts.RoutePlan{Route: contracts.RouteRAG}}
	}
	nuot := []traces.Step{{Stage: "S8", Reason: "tri thức: model lỗi (" + contracts.ThirdParty(models.ProtocolChat, contracts.KindUnavailable) + ")"}}
	co := lanTruy{ev: []contracts.Evidence{{ID: "D#1", Text: "Phạm vi điều chỉnh"}}, calls: 1}
	for name, c := range map[string]struct {
		herr   error
		out    pipeline.Outcome
		steps  []traces.Step
		haTang bool
		tang   string
	}{
		"bên thứ ba lỗi":         {contracts.Errorf(contracts.ThirdParty(models.ProtocolChat, "http_503"), "503"), pipeline.Outcome{}, nil, true, ""},
		"hạ tầng lỗi":            {contracts.Errorf(contracts.Infra("postgres"), "mất kết nối"), pipeline.Outcome{}, nil, true, ""},
		"lỗi bên thứ ba bị nuốt": {nil, rag(contracts.OutcomeResolved, "Phạm vi điều chỉnh là…"), nuot, false, ""}, // vẫn chấm (soát 26/10)
		"model sai khuôn":        {contracts.Errorf(contracts.ThirdParty(models.ProtocolChat, contracts.KindBadResponse), "rác"), pipeline.Outcome{}, nil, false, "lỗi hệ thống"},
		"hết hạn mức":            {contracts.Errorf(contracts.ThirdParty(models.ProtocolChat, contracts.KindRateLimit), "429"), pipeline.Outcome{}, nil, true, ""},
		"lỗi của mã: vẫn là sai": {contracts.Errorf(contracts.FaultCode, "panic"), pipeline.Outcome{}, nil, false, "lỗi hệ thống"},
		"S9 chặn: vẫn là sai":    {nil, rag(contracts.OutcomeSystemFailure, ""), nil, false, "S9 kiểm đầu ra chặn"},
		"lượt thường không đổi":  {nil, rag(contracts.OutcomeResolved, "Phạm vi điều chỉnh là…"), []traces.Step{{Stage: "S8", Reason: "ok"}}, false, ""},
	} {
		kq := haTang(danhGia("t", hoi, c.out, c.herr, co), c.herr, c.steps)
		if kq.HaTang != c.haTang || kq.KhongCham != c.haTang || kq.TangSai != c.tang || (c.haTang && kq.Dat) {
			t.Errorf("%s: HaTang %v KhongCham %v Dat %v tầng %q; muốn HaTang %v tầng %q", name, kq.HaTang, kq.KhongCham, kq.Dat, kq.TangSai, c.haTang, c.tang)
		}
	}

	loi := haTang(danhGia("t", hoi, pipeline.Outcome{}, contracts.Errorf(contracts.ThirdParty(models.ProtocolChat, "http_503"), "503"), lanTruy{}),
		contracts.Errorf(contracts.ThirdParty(models.ProtocolChat, "http_503"), "503"), nil)
	loi.Ma = "ha-tang"
	sai := danhGia("t", hoi, rag(contracts.OutcomeInsufficientEvidence, ""), nil, co)
	sai.Ma = "sai"
	dat := danhGia("t", hoi, rag(contracts.OutcomeResolved, "Phạm vi điều chỉnh là…"), nil, co)
	tong := tongHop([]ketQuaCa{loi, sai, dat}, "x", 1, nil, "")
	for _, want := range []string{"Không chấm được — hạ tầng (lỗi hạ tầng / bên thứ ba, KHÔNG phải sai của hệ): 1 câu", "| t | 1 | 2 |",
		"## Câu không chấm được — hạ tầng\n\n- t/ha-tang — không chấm được — hạ tầng: third_party:"} {
		if !strings.Contains(tong, want) {
			t.Errorf("tổng hợp thiếu %q:\n%s", want, tong)
		}
	}
	if i, j := strings.Index(tong, "## Câu trượt"), strings.Index(tong, "## Câu không chấm được"); i < 0 || j < i || strings.Contains(tong[i:j], "ha-tang") {
		t.Errorf("lượt hạ tầng lọt vào danh sách câu trượt:\n%s", tong)
	}
	if b, _ := json.Marshal(loi); !strings.Contains(string(b), `"KhongCham":true`) || !strings.Contains(string(b), `"HaTang":true`) {
		t.Errorf("ket-qua.jsonl phải mang KhongCham + HaTang: %s", b)
	}
}

// Dấu cấu hình: chỉ các biến của động cơ, không phụ thuộc thứ tự, đổi khi một giá trị / cấu hình model hiệu lực / phiên bản pack đổi,
// không in giá trị (khoá).
func TestDauCauHinh(t *testing.T) {
	env := []string{"EAIS_MODEL=m-1", "EAIS_MODEL_API_KEY=khoa-bi-mat-123", "EAIS_EMBED_PROVIDER=", "PATH=/bin", "EAIS_PG_DSN=x"}
	mo := models.Config{Provider: models.ProtocolChat, Model: "m-1", APIKey: "khoa-bi-mat-123"}
	goc, tung := dauCauHinh("p1", env, mo)
	if len(tung) != 4 {
		t.Fatalf("muốn 3 biến của động cơ (kể cả biến đặt rỗng) + model hiệu lực, được %v", tung)
	}
	if lai, _ := dauCauHinh("p1", []string{env[4], env[3], env[2], env[1], env[0], "HOME=/x"}, mo); lai != goc {
		t.Error("đổi thứ tự / thêm biến ngoài động cơ không được đổi dấu")
	}
	khac := mo
	khac.Model = "m-2" // model đổi qua đường không phải biến EAIS_ (tiền tố tương thích cũ): biến EAIS_ y nguyên
	for name, d := range map[string]string{
		"đổi model":          first(dauCauHinh("p1", append([]string{"EAIS_MODEL=m-2"}, env[1:]...), mo)),
		"đổi pack":           first(dauCauHinh("p2", env, mo)),
		"thêm rewrite":       first(dauCauHinh("p1", append(env, "EAIS_REWRITE_MODEL=r"), mo)),
		"bật động cơ thật":   first(dauCauHinh("p1", append(env, "EAIS_RAG_DONG_CO=1"), mo)),
		"model hiệu lực đổi": first(dauCauHinh("p1", env, khac)),
	} {
		if d == goc {
			t.Errorf("%s: dấu không đổi", name)
		}
	}
	if k := khoiCauHinh(goc, "p1", tung); strings.Contains(k, "khoa-bi-mat-123") || strings.Contains(k, "m-1") || !strings.Contains(k, "EAIS_MODEL_API_KEY ") {
		t.Errorf("khối cấu hình phải nêu tên biến và băm, không giá trị:\n%s", k)
	}
}

func first(a string, _ []string) string { return a }

// "Model thật, truy hồi từ khoá": EAIS_EMBED_PROVIDER trống thì không đòi embedding (không dựng Semantic); rerank không có embedding là lỗi
// cấu hình, không lặng lẽ bỏ. Không gọi mạng: chỉ dựng gateway.
func TestDongCoTuKhoaKhongCanEmbedding(t *testing.T) {
	t.Setenv("EAIS_MODEL_PROVIDER", models.ProtocolChat)
	t.Setenv("EAIS_MODEL_BASE_URL", "https://api.example.com")
	t.Setenv("EAIS_MODEL", "model-gia")
	t.Setenv("EAIS_MODEL_API_KEY", "k")
	t.Setenv("EAIS_EMBED_PROVIDER", "")
	t.Setenv("EAIS_RERANK_PROVIDER", "")
	s := &pgstore.Store{}
	gw, dongCo, err := dongCoThat(t, s)
	if _, gia := gw.(*models.Extractive); err != nil || gia || s.Semantic != nil || !strings.Contains(dongCo, "truy hồi từ khoá") {
		t.Fatalf("muốn model thật + từ khoá, không Semantic: gw %T Semantic %v %q %v", gw, s.Semantic, dongCo, err)
	}
	t.Setenv("EAIS_RERANK_PROVIDER", models.ProtocolRerank)
	if _, _, err := dongCoThat(t, s); err == nil || !strings.Contains(err.Error(), "EAIS_EMBED_PROVIDER") {
		t.Errorf("rerank không có embedding phải lỗi cấu hình, được %v", err)
	}
}
