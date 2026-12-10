package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant/meta"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/models"
	"github.com/luannt2002/enterprise-ai-control-layer/platform/pgstore"
)

func TestPackThresholdModelMismatchBlocksStartup(t *testing.T) {
	m := newMayNhungGia(t)
	for _, c := range []struct {
		ten, model, minEnv, muon string
		xep                      bool
	}{
		{"model khác", "xep-khac", "", `rerank_thresholds chọn cho model xếp lại "xep-gia" nhưng EAIS_RERANK_MODEL đang là "xep-khac"`, true},
		{"không xếp lại", "", "", `EAIS_RERANK_MODEL đang là ""`, false},
		{"còn biến ngưỡng", "xep-gia", "0.175", "EAIS_RAG_MIN_SCORE", true},
		{"đúng model", "xep-gia", "", "cần kho PG", true},
	} {
		datBienLai(t, m.srv.URL, c.xep)
		if c.xep {
			t.Setenv("EAIS_RERANK_MODEL", c.model)
		}
		t.Setenv("EAIS_RAG_MIN_SCORE", c.minEnv)
		packDir, dataRoot := tenantFixtures(t, uniqTenant("nguong"))
		p := filepath.Join(packDir, "pack.yaml")
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		them := "hybrid_retrieval: true\nrerank_thresholds: {model: xep-gia, min_score: 0.3, chunk_floor: 0.2, min_ratio: 0.5}\n"
		if err := os.WriteFile(p, append(b, them...), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err = newApp(config{Pack: packDir, Data: dataRoot, Now: clockForTest}, newMemStore(), slog.New(slog.DiscardHandler))
		if err == nil || !strings.Contains(err.Error(), c.muon) {
			t.Errorf("%s: muốn lỗi khởi động chứa %q, được %v", c.ten, c.muon, err)
		}
	}
	if m.nhung.Load() != 0 || m.xep.Load() != 0 {
		t.Errorf("lỗi cấu hình mà đã gửi %d yêu cầu nhúng, %d xếp lại", m.nhung.Load(), m.xep.Load())
	}
}

func TestPackThresholdValues(t *testing.T) {
	t.Setenv("EAIS_RERANK_PROVIDER", models.ProtocolRerank)
	t.Setenv("EAIS_RERANK_MODEL", "xep-gia")
	t.Setenv("EAIS_RAG_MIN_SCORE", "0.175")
	if th, err := hybridThresholds(nil); err != nil || th != (meta.RerankThresholds{MinScore: 0.175}) {
		t.Errorf("không khai, biến 0.175: muốn {MinScore 0.175}, sàn tắt; được %+v %v", th, err)
	}
	for _, sai := range []string{"-1", "NaN", "Inf", "cao"} {
		t.Setenv("EAIS_RAG_MIN_SCORE", sai)
		if _, err := hybridThresholds(nil); err == nil || !strings.Contains(err.Error(), "EAIS_RAG_MIN_SCORE") {
			t.Errorf("biến %q: muốn lỗi nhắc EAIS_RAG_MIN_SCORE, được %v", sai, err)
		}
	}
	t.Setenv("EAIS_RAG_MIN_SCORE", "")
	if th, err := hybridThresholds(nil); err != nil || th != (meta.RerankThresholds{}) {
		t.Errorf("không khai, biến trống: muốn rỗng, được %+v %v", th, err)
	}
	p := meta.RerankThresholds{Model: "xep-gia", MinScore: 0.3, ChunkFloor: 0.2, MinRatio: 0.5}
	if th, err := hybridThresholds(&p); err != nil || th != p {
		t.Errorf("khai, đúng model: muốn %+v, được %+v %v", p, th, err)
	}
}

func TestPackThresholdsWiredToIndex(t *testing.T) {
	m := newMayNhungGia(t)
	datBienLai(t, m.srv.URL, true)
	for _, c := range []struct {
		ten, bien string
		pack      *meta.RerankThresholds
		muon      [3]float64
	}{
		{"pack khai", "", &meta.RerankThresholds{Model: "xep-gia", MinScore: 0.3, ChunkFloor: 0.2, MinRatio: 0.5}, [3]float64{0.3, 0.2, 0.5}},
		{"pack không khai, biến 0.175", "0.175", nil, [3]float64{0.175, 0, 0}},
	} {
		t.Setenv("EAIS_RAG_MIN_SCORE", c.bien)
		ps := &pgstore.Store{}
		a := &app{rt: &tenant.Runtime{Meta: meta.Meta{HybridRetrieval: true, RerankThresholds: c.pack}}, st: ps, log: slog.New(slog.DiscardHandler)}
		if err := a.enableHybrid(); err != nil {
			t.Fatalf("%s: %v", c.ten, err)
		}
		s := ps.Semantic
		if s == nil || s.Reranker == nil || [3]float64{s.MinScore, s.ChunkFloor, s.MinRatio} != c.muon {
			t.Errorf("%s: chỉ mục phải nhận ngưỡng %v + model xếp lại, được %+v", c.ten, c.muon, s)
		}
	}
	if m.nhung.Load() != 0 || m.xep.Load() != 0 {
		t.Errorf("chỉ dựng mà đã gửi %d yêu cầu nhúng, %d xếp lại", m.nhung.Load(), m.xep.Load())
	}
}

func TestEvidenceLogWithFloor(t *testing.T) {
	const vet = "sàn từng đoạn loại 1 đoạn khỏi ngữ cảnh (sàn 0.250): E@v1#0 0.200"
	kv := evidenceLog(contracts.Principal{}, "câu", 6, contracts.RetrievalReport{Floored: vet}, nil, time.Now())
	for i := 0; i+1 < len(kv); i += 2 {
		if kv[i] == "sàn" {
			if kv[i+1] != vet {
				t.Errorf("trường sàn: muốn %q, được %v", vet, kv[i+1])
			}
			return
		}
	}
	t.Errorf("log /v1/evidence thiếu trường sàn: %v", kv)
}
