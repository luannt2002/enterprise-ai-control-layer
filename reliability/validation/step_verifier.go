package validation

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
)

type PipelineStep string

const (
	StepParse     PipelineStep = "STEP_1_PARSE"
	StepChunk     PipelineStep = "STEP_2_CHUNK"
	StepEmbed     PipelineStep = "STEP_3_EMBED"
	StepRetrieval PipelineStep = "STEP_4_RETRIEVAL"
	StepAnswerS9  PipelineStep = "STEP_5_ANSWER_S9"
)

type VerifyStatus string

const (
	VerifyPass    VerifyStatus = "PASS"
	VerifyWarn    VerifyStatus = "WARN"
	VerifyFail    VerifyStatus = "FAIL"
	VerifySkipped VerifyStatus = "SKIPPED"
)

type StepCheck struct {
	Name     string `json:"name"`
	Passed   bool   `json:"passed"`
	Critical bool   `json:"critical"`
	Expected string `json:"expected"`
	Actual   string `json:"actual"`
	Detail   string `json:"detail,omitempty"`
}

type StepVerification struct {
	Step       PipelineStep `json:"step"`
	Status     VerifyStatus `json:"status"`
	Score      int          `json:"score"`
	DurationMs int64        `json:"duration_ms,omitempty"`
	Checks     []StepCheck  `json:"checks"`
}

type PipelineVerificationReport struct {
	RunID           string             `json:"run_id,omitempty"`
	DocumentID      string             `json:"document_id,omitempty"`
	Query           string             `json:"query,omitempty"`
	OverallStatus   VerifyStatus       `json:"overall_status"`
	OverallScore    int                `json:"overall_score"`
	Steps           []StepVerification `json:"steps"`
	CertificateHash string             `json:"certificate_hash"`
}

type ParseVerifyInput struct {
	RawBytes          int
	ParsedRunes       int
	Coverage          float64
	DefangedInjection bool
	Blocked           bool
	DurationMs        int64
}

type ChunkVerifyInput struct {
	TotalChunks        int
	TinyChunks         int
	LowQualityChunks   int
	BrokenTableHeaders int
	GhostHeadings      int
	OversizedChunks    int
	DuplicateChunks    int
	DurationMs         int64
}

type EmbedVerifyInput struct {
	ExpectedCount int
	ExpectedDim   int
	Vectors       [][]float32
	DurationMs    int64
}

type RetrievalVerifyInput struct {
	Query            string
	ExpectOutOfScope bool
	RetrievedIDs     []string
	ExpectedIDs      []string
	Scores           []float64
	MinScore         float64
	FlooredCount     int
	DurationMs       int64
}

type AnswerS9VerifyInput struct {
	Outcome           string
	ExpectedOutcome   string
	AnswerText        string
	CitationIDs       []string
	RetrievedIDs      []string
	S9Violations      []string
	DLPRedactionCount int
	MaxLatencyMs      int64
	ActualLatencyMs   int64
}

type PipelineVerifyInput struct {
	RunID      string
	DocumentID string
	Query      string
	Parse      *ParseVerifyInput
	Chunk      *ChunkVerifyInput
	Embed      *EmbedVerifyInput
	Retrieval  *RetrievalVerifyInput
	AnswerS9   *AnswerS9VerifyInput
}

func VerifyPipeline(in PipelineVerifyInput) PipelineVerificationReport {
	rep := PipelineVerificationReport{
		RunID:      in.RunID,
		DocumentID: in.DocumentID,
		Query:      in.Query,
		Steps:      make([]StepVerification, 0, 5),
	}
	add := func(sv StepVerification) { rep.Steps = append(rep.Steps, sv) }
	if in.Parse != nil {
		add(VerifyParseStep(*in.Parse))
	} else {
		add(StepVerification{Step: StepParse, Status: VerifySkipped})
	}
	if in.Chunk != nil {
		add(VerifyChunkStep(*in.Chunk))
	} else {
		add(StepVerification{Step: StepChunk, Status: VerifySkipped})
	}
	if in.Embed != nil {
		add(VerifyEmbedStep(*in.Embed))
	} else {
		add(StepVerification{Step: StepEmbed, Status: VerifySkipped})
	}
	if in.Retrieval != nil {
		add(VerifyRetrievalStep(*in.Retrieval))
	} else {
		add(StepVerification{Step: StepRetrieval, Status: VerifySkipped})
	}
	if in.AnswerS9 != nil {
		add(VerifyAnswerS9Step(*in.AnswerS9))
	} else {
		add(StepVerification{Step: StepAnswerS9, Status: VerifySkipped})
	}

	var scoreSum, active int
	overall := VerifyPass
	for _, st := range rep.Steps {
		if st.Status == VerifySkipped {
			continue
		}
		active++
		scoreSum += st.Score
		if st.Status == VerifyFail {
			overall = VerifyFail
		} else if st.Status == VerifyWarn && overall != VerifyFail {
			overall = VerifyWarn
		}
	}
	if active == 0 {
		rep.OverallStatus = VerifySkipped
	} else {
		rep.OverallStatus = overall
		rep.OverallScore = scoreSum / active
	}
	rep.CertificateHash = SignPipelineReport(rep)
	return rep
}

func SignPipelineReport(rep PipelineVerificationReport) string {
	rep.CertificateHash = ""
	raw, _ := json.Marshal(rep)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:16])
}

func VerifyPipelineCertificate(rep PipelineVerificationReport) bool {
	if rep.CertificateHash == "" {
		return false
	}
	return rep.CertificateHash == SignPipelineReport(rep)
}

func finalizeStep(step PipelineStep, checks []StepCheck, durationMs int64) StepVerification {
	if len(checks) == 0 {
		return StepVerification{Step: step, Status: VerifyPass, Score: 100, DurationMs: durationMs}
	}
	var passed int
	status := VerifyPass
	for _, c := range checks {
		if c.Passed {
			passed++
			continue
		}
		if c.Critical {
			status = VerifyFail
		} else if status != VerifyFail {
			status = VerifyWarn
		}
	}
	return StepVerification{
		Step:       step,
		Status:     status,
		Score:      passed * 100 / len(checks),
		DurationMs: durationMs,
		Checks:     checks,
	}
}

func detectVectorCollapse(vecs [][]float32) bool {
	if len(vecs) < 3 {
		return false
	}
	limit := min(len(vecs), 8)
	var pairs, nearIdentical int
	for i := 0; i < limit; i++ {
		for j := i + 1; j < limit; j++ {
			if len(vecs[i]) != len(vecs[j]) || len(vecs[i]) == 0 {
				continue
			}
			pairs++
			if cosine32(vecs[i], vecs[j]) > 0.999 {
				nearIdentical++
			}
		}
	}
	return pairs > 0 && nearIdentical == pairs
}

func cosine32(a, b []float32) float64 {
	var dot, na, nb float64
	for i := range a {
		fa, fb := float64(a[i]), float64(b[i])
		dot += fa * fb
		na += fa * fa
		nb += fb * fb
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

func hasOverlap(got, want []string) bool {
	set := make(map[string]struct{}, len(got))
	for _, g := range got {
		set[g] = struct{}{}
	}
	for _, w := range want {
		if _, ok := set[w]; ok {
			return true
		}
	}
	return false
}

func citationsGrounded(cites, retrieved []string) bool {
	if len(cites) == 0 {
		return true
	}
	set := make(map[string]struct{}, len(retrieved))
	for _, r := range retrieved {
		set[r] = struct{}{}
	}
	for _, c := range cites {
		if _, ok := set[c]; !ok {
			return false
		}
	}
	return true
}
