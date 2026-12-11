package rag

import (
	"context"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func TestPreLLMWorldClassInvariants(t *testing.T) {
	ctx := context.Background()
	pr := contracts.Principal{ID: "u1", Kind: contracts.PrincipalUser, TenantID: "t1", Roles: []string{"staff"}}

	t.Run("Pillar1_InformationPreservationAndNeedleInHaystack", func(t *testing.T) {
		var b strings.Builder
		b.WriteString("SKU,Size,Brand,PriceVND\n")
		for i := 1; i <= 200; i++ {
			if i == 137 {
				b.WriteString("LP-NEEDLE-999,275/55R20,MichelinPilot,4850000\n")
				continue
			}
			fmt.Fprintf(&b, "LP-%03d,205/55R16,StandardTire,%d\n", i, 1500000+i*1000)
		}
		md, err := ConvertBytesToMarkdown("tires_200.csv", []byte(b.String()))
		if err != nil {
			t.Fatalf("ConvertBytesToMarkdown: %v", err)
		}
		for _, mustExist := range []string{"LP-001", "LP-NEEDLE-999", "4850000", "LP-200"} {
			if !strings.Contains(md, mustExist) {
				t.Fatalf("information loss: %q missing from converted markdown", mustExist)
			}
		}

		ix := NewMemoryIndex("t1", []Document{{ID: "tires", Tenant: "t1", Title: "Tires", Body: md, ACL: []string{"staff"}, Status: StatusApproved}})
		ix.LexicalScorer = DefaultBM25Scorer()
		ev, err := ix.Retrieve(ctx, pr, "LP-NEEDLE-999 MichelinPilot 275/55R20", 3)
		if err != nil || len(ev) == 0 || !strings.Contains(ev[0].Text, "4850000") {
			t.Fatalf("Needle-in-Haystack Top-1 failed: got len=%d err=%v ev=%+v", len(ev), err, ev)
		}
	})

	t.Run("Pillar2_MetamorphicPerturbationDiacriticsCaseWhitespace", func(t *testing.T) {
		md, _ := ConvertBytesToMarkdown("spa.csv", []byte("Vùng triệt,Combo 10 (VND)\nMép,899000\nToàn thân,11999000\n"))
		ix := NewMemoryIndex("t1", []Document{{ID: "spa", Tenant: "t1", Title: "Bảng giá triệt lông", Body: md, ACL: []string{"staff"}, Status: StatusApproved}})
		ix.LexicalScorer = DefaultBM25Scorer()

		variants := []string{
			"Bảng giá triệt lông Toàn thân Combo 10",
			"bang gia triet long toan than combo 10",
			"  BANG   GIA   TRIET LONG   TOAN THAN  combo 10  ",
		}
		for _, q := range variants {
			ev, err := ix.Retrieve(ctx, pr, q, 3)
			if err != nil || len(ev) == 0 {
				t.Fatalf("metamorphic query %q failed: len=%d err=%v", q, len(ev), err)
			}
			found := false
			for _, item := range ev {
				if strings.Contains(item.Text, "11999000") {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("metamorphic query %q missed 11999000 in top-3", q)
			}
		}
	})

	t.Run("Pillar3_IdempotencyWithBOMAndExtraBlankLines", func(t *testing.T) {
		clean := "Code,Price\nA1,100\nA2,200\n"
		dirty := "\ufeffCode,Price\r\n\r\nA1,100\r\n,\r\nA2,200\r\n\r\n"
		md1, err1 := ConvertBytesToMarkdown("p.csv", []byte(clean))
		md2, err2 := ConvertBytesToMarkdown("p.csv", []byte(dirty))
		if err1 != nil || err2 != nil || md1 != md2 {
			t.Fatalf("idempotency failed:\nclean=%q\ndirty=%q\nerrs=%v/%v", md1, md2, err1, err2)
		}
	})

	t.Run("Pillar4_VectorCosineFailClosedOnZeroAndNaN", func(t *testing.T) {
		if s := cosine([]float32{1, 0}, []float32{1, 0}); math.Abs(s-1.0) > 1e-6 {
			t.Fatalf("identical unit vector cosine = %v, want 1.0", s)
		}
		if s := cosine([]float32{1, 0}, []float32{0, 1}); math.Abs(s) > 1e-6 {
			t.Fatalf("orthogonal cosine = %v, want 0.0", s)
		}
		if s := cosine([]float32{0, 0}, []float32{1, 0}); s != 0 {
			t.Fatalf("zero vector cosine must be 0, got %v", s)
		}
		if s := cosine([]float32{float32(math.NaN()), 1}, []float32{1, 0}); s != 0 {
			t.Fatalf("NaN vector cosine must fail-closed to 0, got %v", s)
		}
		if s := cosine([]float32{1, 0, 0}, []float32{1, 0}); s != 0 {
			t.Fatalf("mismatched dimension cosine must fail-closed to 0, got %v", s)
		}
	})

	t.Run("Pillar5_SuppressSyntheticPartitionGhostHeadings", func(t *testing.T) {
		md := "## Tires — 1..2 (1/2)\n| SKU | Price |\n|---|---|\n| T1 | 1500000 |\n\n## Tires — 3..4 (2/2)\n| SKU | Price |\n|---|---|\n| T2 | 1750000 |\n"
		ix := NewMemoryIndex("t", []Document{{ID: "D1", Tenant: "t", Title: "Tires", ACL: []string{"user"}, Body: md}})
		if got := len(ix.EmbedTexts()); got != 2 {
			t.Fatalf("expected exactly 2 table-row chunks (no ghost partition headings), got %d: %v", got, ix.EmbedTexts())
		}
	})

	t.Run("Pillar6_AutoCleanFloodCellsInEmbedTextsPreservingRawText", func(t *testing.T) {
		flood := "155/80R13, 155 80 13, 155-80-13, 155/80 R13, 155/80/13, 155/80r13, 155 80r13, lop 155/80R13, vo 155/80R13, tire 155/80R13, size 155/80R13"
		md := "| Question | Answer |\n|---|---|\n| " + flood + " | Gia lop 155/80R13 la 950000 VND |\n"
		ix := NewMemoryIndex("t", []Document{{ID: "D2", Tenant: "t", Title: "Tires", ACL: []string{"user"}, Body: md}})
		texts := ix.EmbedTexts()
		if len(texts) != 1 {
			t.Fatalf("expected 1 chunk, got %d", len(texts))
		}
		if strings.Contains(texts[0], "155-80-13") {
			t.Fatalf("EmbedTexts must strip flood cell variants, got: %s", texts[0])
		}
		if !strings.Contains(texts[0], "950000 VND") {
			t.Fatalf("EmbedTexts must preserve answer column, got: %s", texts[0])
		}
		if !strings.Contains(ix.chunks[0].text, "155-80-13") {
			t.Fatalf("raw chunk text must stay intact for display/citation")
		}
		if ix.chunks[0].key != EmbedKey(texts[0]) {
			t.Fatalf("chunk key must match EmbedKey(EmbedTexts()[0])")
		}
	})

	t.Run("Pillar7_MergeOrphanLegalHeadingsDownward", func(t *testing.T) {
		body := "Chương I\n\nQUY ĐỊNH CHUNG\n\nĐiều 1. Phạm vi điều chỉnh\n\nThông tư này quy định chi tiết về quy chuẩn an toàn thông tin doanh nghiệp.\n"
		ix := NewMemoryIndex("t", []Document{{ID: "D3", Tenant: "t", Title: "ThongTu", ACL: []string{"user"}, Body: body}})
		texts := ix.EmbedTexts()
		if len(texts) != 1 {
			t.Fatalf("expected 1 merged chunk binding orphan headings downward, got %d: %v", len(texts), texts)
		}
		if !strings.Contains(texts[0], "Chương I\nQUY ĐỊNH CHUNG\nĐiều 1. Phạm vi điều chỉnh\nThông tư này") {
			t.Fatalf("unexpected merged chunk text: %q", texts[0])
		}
	})

	t.Run("Pillar8_SuppressDuplicateRootTitleGhostChunk", func(t *testing.T) {
		md := CSVToMarkdown("Vùng triệt,Giá\nMép,899000\nNách,1199000\n", "BangGiaSpa", 25, 550)
		ix := NewMemoryIndex("t", []Document{{ID: "D4", Tenant: "t", Title: "BangGiaSpa", ACL: []string{"user"}, Body: md}})
		texts := ix.EmbedTexts()
		if len(texts) != 2 {
			t.Fatalf("expected 2 table row chunks without duplicate root-title ghost chunk, got %d: %v", len(texts), texts)
		}
	})

	t.Run("Pillar9_StripDecorativeHorizontalRules", func(t *testing.T) {
		body := "Section A\n________________\nReal content line.\n--------\nAnother real line.\n"
		ix := NewMemoryIndex("t", []Document{{ID: "D5", Tenant: "t", Title: "Doc", ACL: []string{"user"}, Body: body}})
		for _, txt := range ix.EmbedTexts() {
			if strings.Contains(txt, "____") || strings.Contains(txt, "----") {
				t.Fatalf("decorative horizontal rule must not appear in chunks: %q", txt)
			}
		}
	})
}
