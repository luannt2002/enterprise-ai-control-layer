package rag

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type DefectSeverity string

const (
	SeverityCritical DefectSeverity = "CRITICAL"
	SeverityWarning  DefectSeverity = "WARNING"
)

type DefectCode string

const (
	DefectEmptyOutput       DefectCode = "EMPTY_OUTPUT"
	DefectLowCoverage       DefectCode = "LOW_COVERAGE"
	DefectPromptInjection   DefectCode = "PROMPT_INJECTION"
	DefectBrokenTableHeader DefectCode = "BROKEN_TABLE_HEADER"
	DefectGhostHeading      DefectCode = "GHOST_HEADING"
	DefectTinyOrphan        DefectCode = "TINY_ORPHAN"
	DefectOversizedChunk    DefectCode = "OVERSIZED_CHUNK"
	DefectLowQualityOCR     DefectCode = "LOW_QUALITY_OCR"
	DefectDuplicateChunk    DefectCode = "DUPLICATE_CHUNK"
	DefectSelfRetrievalMiss DefectCode = "SELF_RETRIEVAL_MISS"
)

type AuditVerdict string

const (
	VerdictPass AuditVerdict = "PASS"
	VerdictWarn AuditVerdict = "WARN"
	VerdictFail AuditVerdict = "FAIL"
)

type ChunkDefect struct {
	Code     DefectCode     `json:"code"`
	Severity DefectSeverity `json:"severity"`
	ChunkID  string         `json:"chunk_id,omitempty"`
	Detail   string         `json:"detail"`
}

type StageScores struct {
	Parse         int `json:"parse"`
	Chunking      int `json:"chunking"`
	EmbedPrep     int `json:"embed_prep"`
	SelfRetrieval int `json:"self_retrieval"`
	Overall       int `json:"overall"`
}

type ChunkAuditCertificate struct {
	DocumentID      string        `json:"document_id"`
	Verdict         AuditVerdict  `json:"verdict"`
	Scores          StageScores   `json:"scores"`
	SelfRecallAt3   float64       `json:"self_recall_at_3"`
	ProbeCount      int           `json:"probe_count"`
	Defects         []ChunkDefect `json:"defects"`
	CertificateHash string        `json:"certificate_hash"`
}

func AuditDocumentChunks(doc Document, ix *MemoryIndex, dry IngestDryRunReport) ChunkAuditCertificate {
	cert := ChunkAuditCertificate{
		DocumentID: doc.ID,
		Defects:    []ChunkDefect{},
	}
	parseScore := scoreParseStage(dry, &cert.Defects)
	if ix == nil || len(ix.chunks) == 0 {
		cert.Scores = StageScores{Parse: parseScore, Overall: parseScore / 4}
		cert.Verdict = VerdictFail
		cert.CertificateHash = signAuditCertificate(cert)
		return cert
	}

	chunkScore, embedScore := scoreChunkAndEmbedStages(ix, &cert.Defects)
	recall, probes := runSelfRetrievalSmoke(doc, ix, &cert.Defects)
	retScore := int(recall*100 + 0.5)
	if probes == 0 {
		retScore = 100
		recall = 1.0
	}
	overall := (parseScore*25 + chunkScore*35 + embedScore*20 + retScore*20) / 100
	cert.Scores = StageScores{
		Parse:         parseScore,
		Chunking:      chunkScore,
		EmbedPrep:     embedScore,
		SelfRetrieval: retScore,
		Overall:       overall,
	}
	cert.SelfRecallAt3 = recall
	cert.ProbeCount = probes
	cert.Verdict = classifyAuditVerdict(overall, cert.Defects)
	cert.CertificateHash = signAuditCertificate(cert)
	return cert
}

func scoreParseStage(dry IngestDryRunReport, defects *[]ChunkDefect) int {
	score := 100
	if dry.TotalChunks == 0 {
		*defects = append(*defects, ChunkDefect{
			Code:     DefectEmptyOutput,
			Severity: SeverityCritical,
			Detail:   "zero indexable chunks produced after parsing",
		})
		return 0
	}
	if dry.Coverage > 0 && dry.Coverage < 0.60 {
		score -= 50
		*defects = append(*defects, ChunkDefect{
			Code:     DefectLowCoverage,
			Severity: SeverityCritical,
			Detail:   fmt.Sprintf("parse coverage %.1f%% below 60%% threshold", dry.Coverage*100),
		})
	} else if dry.Coverage > 0 && dry.Coverage < 0.85 {
		score -= 20
		*defects = append(*defects, ChunkDefect{
			Code:     DefectLowCoverage,
			Severity: SeverityWarning,
			Detail:   fmt.Sprintf("parse coverage %.1f%% below 85%% target", dry.Coverage*100),
		})
	}
	if dry.Sanitize.DefangedInjection {
		sev := SeverityWarning
		penalty := 15
		if dry.Status == IngestRed {
			sev = SeverityCritical
			penalty = 50
		}
		score -= penalty
		*defects = append(*defects, ChunkDefect{
			Code:     DefectPromptInjection,
			Severity: sev,
			Detail:   "prompt injection directive detected in document content",
		})
	}
	return clampScore(score)
}

func scoreChunkAndEmbedStages(ix *MemoryIndex, defects *[]ChunkDefect) (int, int) {
	chunkScore, embedScore := 100, 100
	seenKeys := make(map[string]string, len(ix.chunks))
	for i := range ix.chunks {
		c := &ix.chunks[i]
		cid := fmt.Sprintf("%s#%d", c.doc.ID, c.seq)
		em := embedText(c)
		eRunes := utf8.RuneCountInString(em)
		if eRunes < 35 {
			chunkScore -= 8
			*defects = append(*defects, ChunkDefect{
				Code: DefectTinyOrphan, Severity: SeverityWarning, ChunkID: cid,
				Detail: fmt.Sprintf("chunk has only %d runes (<35)", eRunes),
			})
		}
		if eRunes > 1200 {
			embedScore -= 10
			*defects = append(*defects, ChunkDefect{
				Code: DefectOversizedChunk, Severity: SeverityWarning, ChunkID: cid,
				Detail: fmt.Sprintf("embed text has %d runes (>1200)", eRunes),
			})
		}
		if isGhostHeadingChunk(c.text) {
			chunkScore -= 10
			*defects = append(*defects, ChunkDefect{
				Code: DefectGhostHeading, Severity: SeverityWarning, ChunkID: cid,
				Detail: "heading chunk without body content",
			})
		}
		if c.table && !hasValidTableHeader(c.text) {
			chunkScore -= 20
			*defects = append(*defects, ChunkDefect{
				Code: DefectBrokenTableHeader, Severity: SeverityCritical, ChunkID: cid,
				Detail: "table chunk missing header row or column pipes",
			})
		}
		if q := ScoreChunkQuality(c.text, 0.45); !q.Passed {
			chunkScore -= 15
			*defects = append(*defects, ChunkDefect{
				Code: DefectLowQualityOCR, Severity: SeverityCritical, ChunkID: cid,
				Detail: fmt.Sprintf("chunk quality %.2f below 0.45 threshold", q.Score),
			})
		}
		if prev, dup := seenKeys[c.key]; dup {
			embedScore -= 8
			*defects = append(*defects, ChunkDefect{
				Code: DefectDuplicateChunk, Severity: SeverityWarning, ChunkID: cid,
				Detail: fmt.Sprintf("duplicate embed key with %s", prev),
			})
		} else {
			seenKeys[c.key] = cid
		}
	}
	return clampScore(chunkScore), clampScore(embedScore)
}

func runSelfRetrievalSmoke(doc Document, ix *MemoryIndex, defects *[]ChunkDefect) (float64, int) {
	maxProbes := 5
	step := max(1, len(ix.chunks)/maxProbes)
	pr := contracts.Principal{
		ID:       "audit-probe",
		TenantID: contracts.TenantID(doc.Tenant),
		Kind:     contracts.PrincipalUser,
		Roles:    doc.ACL,
	}
	ctx := context.Background()
	var probes, hits int
	for i := 0; i < len(ix.chunks) && probes < maxProbes; i += step {
		c := &ix.chunks[i]
		query := extractAnchorQuery(c.text)
		if query == "" {
			continue
		}
		probes++
		wantID := fmt.Sprintf("%s#%d", c.doc.ID, c.seq)
		ev, err := ix.Retrieve(ctx, pr, query, 3)
		if err == nil && hasMatchingChunk(ev, wantID, c.doc.ID) {
			hits++
		} else {
			*defects = append(*defects, ChunkDefect{
				Code: DefectSelfRetrievalMiss, Severity: SeverityWarning, ChunkID: wantID,
				Detail: fmt.Sprintf("anchor query %q missed target in top-3", query),
			})
		}
	}
	if probes == 0 {
		return 1.0, 0
	}
	return float64(hits) / float64(probes), probes
}

func extractAnchorQuery(text string) string {
	cleaned := strings.NewReplacer("|", " ", "#", " ", "\n", " ", "\t", " ").Replace(text)
	words := strings.Fields(cleaned)
	seen := make(map[string]struct{}, 6)
	var picked []string
	for _, w := range words {
		if utf8.RuneCountInString(w) < 2 {
			continue
		}
		low := strings.ToLower(w)
		if _, dup := seen[low]; dup {
			continue
		}
		seen[low] = struct{}{}
		picked = append(picked, w)
		if len(picked) >= 6 {
			break
		}
	}
	if len(picked) < 2 {
		return ""
	}
	return strings.Join(picked, " ")
}

func hasMatchingChunk(ev []contracts.Evidence, wantID, docID string) bool {
	for _, e := range ev {
		if e.ID == wantID || strings.HasPrefix(e.ID, docID+"#") || e.Source.DocumentID == docID {
			return true
		}
	}
	return false
}

func isGhostHeadingChunk(text string) bool {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) != 1 {
		return false
	}
	line := strings.TrimSpace(lines[0])
	return strings.HasPrefix(line, "#") && utf8.RuneCountInString(line) < 80
}

func hasValidTableHeader(text string) bool {
	var pipeLines int
	for _, line := range strings.Split(text, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "|") && strings.Count(t, "|") >= 2 {
			pipeLines++
		}
	}
	return pipeLines >= 2
}

func classifyAuditVerdict(overall int, defects []ChunkDefect) AuditVerdict {
	for _, d := range defects {
		if d.Severity == SeverityCritical {
			return VerdictFail
		}
	}
	if overall < 70 {
		return VerdictFail
	}
	if overall < 90 || len(defects) > 0 {
		return VerdictWarn
	}
	return VerdictPass
}

func clampScore(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func signAuditCertificate(cert ChunkAuditCertificate) string {
	cert.CertificateHash = ""
	raw, _ := json.Marshal(cert)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:16])
}
