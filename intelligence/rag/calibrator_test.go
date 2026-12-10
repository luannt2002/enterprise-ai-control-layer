package rag

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type staticReranker struct {
	scores []float64
}

func (r staticReranker) Rerank(_ context.Context, _ string, docs []string) ([]float64, error) {
	out := make([]float64, len(docs))
	for i := range docs {
		if i < len(r.scores) {
			out[i] = r.scores[i]
		}
	}
	return out, nil
}

func TestRelativePeakCalibratorNormalizesCompressedScale(t *testing.T) {
	cal := RelativePeakCalibrator{MinRawPeak: 0.05}
	got := cal.Calibrate([]float64{0.20, 0.10, 0.02})
	if len(got) != 3 {
		t.Fatalf("got %d scores, want 3", len(got))
	}
	if math.Abs(got[0]-1.0) > 1e-9 || math.Abs(got[1]-0.5) > 1e-9 || math.Abs(got[2]-0.1) > 1e-9 {
		t.Fatalf("unexpected calibrated scores: %v", got)
	}
}

func TestRelativePeakCalibratorFailClosedBelowMinRawPeak(t *testing.T) {
	cal := RelativePeakCalibrator{MinRawPeak: 0.05}
	got := cal.Calibrate([]float64{0.03, 0.01, math.NaN(), math.Inf(1)})
	for i, s := range got {
		if s != 0 {
			t.Fatalf("index %d = %v, want 0 (off-topic must never inflate)", i, s)
		}
	}
}

func TestSigmoidLogitCalibratorHandlesExtremes(t *testing.T) {
	cal := SigmoidLogitCalibrator{Scale: 1.0, Bias: 0.0}
	got := cal.Calibrate([]float64{0.0, 10.0, -10.0, math.NaN(), math.Inf(1), math.Inf(-1)})
	if math.Abs(got[0]-0.5) > 1e-9 {
		t.Fatalf("sigmoid(0) = %v, want 0.5", got[0])
	}
	if got[1] <= 0.99 || got[2] >= 0.01 {
		t.Fatalf("expected extreme logits near 1 and 0, got %v", got)
	}
	if got[3] != 0 || got[4] != 1 || got[5] != 0 {
		t.Fatalf("unexpected non-finite handling: %v", got[3:])
	}
}

func TestHybridRetrieveWithCalibratorEnforcesSilenceOnOOS(t *testing.T) {
	docs := []Document{
		{ID: "D1", Tenant: "t", Version: 1, Status: StatusApproved, ACL: []string{"emp"}, Title: "Policy", Body: "Standard leave approval takes two business days."},
	}
	ix := NewMemoryIndex("t", docs)
	ix.Now = func() time.Time { return time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC) }
	emb := &nhungGia{khaiNiem: [][]string{{"leave", "policy"}}}
	texts := ix.EmbedTexts()
	vecs, err := emb.Embed(context.Background(), texts, false)
	if err != nil {
		t.Fatal(err)
	}
	sem := &Semantic{
		Embedder:   emb,
		Vectors:    map[string][]float32{EmbedKey(texts[0]): vecs[0]},
		Reranker:   staticReranker{scores: []float64{0.02}},
		Calibrator: RelativePeakCalibrator{MinRawPeak: 0.05},
		MinScore:   0.50,
	}
	ix.Semantic = sem
	pr := contracts.Principal{ID: "u1", TenantID: "t", Kind: contracts.PrincipalUser, Roles: []string{"emp"}}
	var rep contracts.RetrievalReport
	ctx := contracts.WithKnowledgeQuery(context.Background(), contracts.KnowledgeQuery{Report: &rep})
	ev, err := ix.Retrieve(ctx, pr, "unrelated weather question", 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ev) != 0 || rep.Silence == "" {
		t.Fatalf("expected fail-closed silence on OOS calibrated score, got %d chunks, silence=%q", len(ev), rep.Silence)
	}
}
