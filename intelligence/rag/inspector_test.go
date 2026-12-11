package rag

import (
	"strings"
	"testing"
)

func TestInspectDocumentDualViewAndHistogram(t *testing.T) {
	flood := strings.Repeat("195/65R15, ", 20)
	doc := Document{
		ID:      "catalog",
		Title:   "Price List",
		Summary: "Service price catalog",
		Tenant:  "t1",
		ACL:     []string{"*"},
		Body: strings.Join([]string{
			"# Catalog",
			"| Item | Variants | Price |",
			"| --- | --- | --- |",
			"| Model A | " + flood + " | 1200000 |",
			"| Model B | Standard fitment | 950000 |",
		}, "\n"),
	}

	rep := InspectDocument(doc, 0)
	if rep.DryRun.Status == IngestRed {
		t.Fatalf("unexpected RED status: %+v", rep.DryRun)
	}
	if rep.Scorecard.TotalChunks < 2 {
		t.Fatalf("expected >= 2 chunks, got %d", rep.Scorecard.TotalChunks)
	}
	if rep.Scorecard.FloodCellsCleaned == 0 {
		t.Fatalf("expected flood cell to be detected and cleaned")
	}
	if rep.Scorecard.P50Runes <= 0 {
		t.Fatalf("expected positive P50Runes, got %d", rep.Scorecard.P50Runes)
	}
	if rep.Audit.CertificateHash == "" || rep.Audit.Scores.Overall <= 0 {
		t.Fatalf("expected signed audit certificate, got %+v", rep.Audit)
	}
	if rep.Audit.CertificateHash != signAuditCertificate(rep.Audit) {
		t.Fatalf("certificate hash is not deterministic")
	}
	var foundDiff bool
	for _, ch := range rep.Chunks {
		if ch.FloodCleaned && ch.CanonicalText != ch.EmbedText {
			foundDiff = true
			if !strings.Contains(ch.EmbedText, "Service price catalog") {
				t.Fatalf("expected summary prepended in EmbedText: %q", ch.EmbedText)
			}
		}
	}
	if !foundDiff {
		t.Fatalf("expected at least one chunk with Dual-View CanonicalText != EmbedText")
	}
}

func TestInspectDocumentEmptyAndCapped(t *testing.T) {
	emptyRep := InspectDocument(Document{ID: "empty", Body: "   "}, 5)
	if emptyRep.DryRun.Status != IngestRed || emptyRep.Scorecard.ParseStatus != IngestRed || emptyRep.Audit.Verdict != VerdictFail {
		t.Fatalf("expected RED/FAIL status for empty doc, got %+v", emptyRep)
	}

	var b strings.Builder
	b.WriteString("| Col1 | Col2 |\n| --- | --- |\n")
	for i := 0; i < 6; i++ {
		b.WriteString("| RowValueAlpha | RowDescriptionBeta |\n")
	}
	capped := InspectDocument(Document{ID: "big", Body: b.String()}, 2)
	if !capped.ChunksCapped || len(capped.Chunks) != 2 {
		t.Fatalf("expected ChunksCapped=true and len=2, got capped=%v len=%d", capped.ChunksCapped, len(capped.Chunks))
	}
}

func TestInspectorScoreHelpersAndHistogramBuckets(t *testing.T) {
	hist := emptyLengthHistogram()
	for _, n := range []int{10, 50, 200, 500, 900, 1500} {
		incrementHistogram(hist, n)
	}
	for i, b := range hist {
		if b.Count != 1 {
			t.Fatalf("bucket %d (%s) expected count 1, got %d", i, b.Label, b.Count)
		}
	}
	if percentileInt(nil, 50) != 0 || percentileInt([]int{30, 10, 20}, 50) != 20 {
		t.Fatalf("unexpected percentileInt result")
	}
	if parseStageStatus(IngestDryRunReport{Coverage: 0.50, TotalChunks: 1}) != IngestRed {
		t.Fatalf("expected RED for coverage < 0.60")
	}
	if parseStageStatus(IngestDryRunReport{Coverage: 0.75, TotalChunks: 1}) != IngestYellow {
		t.Fatalf("expected YELLOW for coverage 0.75")
	}
	if parseStageStatus(IngestDryRunReport{Coverage: 0.95, TotalChunks: 1}) != IngestGreen {
		t.Fatalf("expected GREEN for coverage 0.95")
	}
	if chunkStageStatus(IngestDryRunReport{TotalChunks: 0}) != IngestRed {
		t.Fatalf("expected RED for 0 chunks")
	}
	if chunkStageStatus(IngestDryRunReport{TotalChunks: 4, LowQualityChunks: 2}) != IngestRed {
		t.Fatalf("expected RED for >20%% low quality")
	}
	if chunkStageStatus(IngestDryRunReport{TotalChunks: 10, TinyChunks: 1}) != IngestYellow {
		t.Fatalf("expected YELLOW for tiny chunk")
	}
	if chunkStageStatus(IngestDryRunReport{TotalChunks: 10, MaxRunes: 500}) != IngestGreen {
		t.Fatalf("expected GREEN for clean chunks")
	}
}

func TestChunkAuditDetectsAllDefectCategories(t *testing.T) {
	var defects []ChunkDefect
	if s := scoreParseStage(IngestDryRunReport{TotalChunks: 0}, &defects); s != 0 {
		t.Fatalf("expected 0 parse score for empty, got %d", s)
	}
	defects = nil
	if s := scoreParseStage(IngestDryRunReport{TotalChunks: 3, Coverage: 0.50, Status: IngestRed, Sanitize: SanitizeReport{DefangedInjection: true}}, &defects); s != 0 {
		t.Fatalf("expected clamped 0 parse score, got %d", s)
	}
	defects = nil
	if s := scoreParseStage(IngestDryRunReport{TotalChunks: 3, Coverage: 0.75, Status: IngestYellow, Sanitize: SanitizeReport{DefangedInjection: true}}, &defects); s != 65 {
		t.Fatalf("expected 65 parse score, got %d", s)
	}

	doc := &Document{ID: "defective", Title: "Audit", Tenant: "t1", ACL: []string{"*"}}
	huge := strings.Repeat("word ", 300)
	ix := &MemoryIndex{
		tenant: "t1",
		chunks: []chunk{
			{doc: doc, seq: 1, text: "# GhostOnly", key: "k1"},
			{doc: doc, seq: 2, text: "| broken single line", table: true, key: "k2"},
			{doc: doc, seq: 3, text: "??? @@@ ### ???", key: "k3"},
			{doc: doc, seq: 4, text: huge, key: "k4"},
			{doc: doc, seq: 5, text: huge, key: "k4"},
		},
	}
	defects = nil
	cs, es := scoreChunkAndEmbedStages(ix, &defects)
	if cs >= 100 || es >= 100 {
		t.Fatalf("expected penalties on defective chunks, got chunk=%d embed=%d", cs, es)
	}
	found := map[DefectCode]bool{}
	for _, d := range defects {
		found[d.Code] = true
	}
	for _, want := range []DefectCode{
		DefectTinyOrphan, DefectGhostHeading, DefectBrokenTableHeader,
		DefectLowQualityOCR, DefectOversizedChunk, DefectDuplicateChunk,
	} {
		if !found[want] {
			t.Fatalf("expected defect %s, got %+v", want, defects)
		}
	}

	if classifyAuditVerdict(95, nil) != VerdictPass {
		t.Fatalf("expected PASS")
	}
	if classifyAuditVerdict(85, nil) != VerdictWarn {
		t.Fatalf("expected WARN")
	}
	if classifyAuditVerdict(60, nil) != VerdictFail {
		t.Fatalf("expected FAIL for score < 70")
	}
	if classifyAuditVerdict(95, []ChunkDefect{{Severity: SeverityCritical}}) != VerdictFail {
		t.Fatalf("expected FAIL for critical defect")
	}
	if clampScore(-5) != 0 || clampScore(150) != 100 {
		t.Fatalf("clampScore out of bounds")
	}
	if extractAnchorQuery("a") != "" {
		t.Fatalf("expected empty anchor query for single short token")
	}
}
