package contracts

import (
	"fmt"
	"slices"
	"strings"
)

type EntryType string

const (
	EntryQuery   EntryType = "QUERY"
	EntryCommand EntryType = "COMMAND"
	EntryEvent   EntryType = "EVENT"
)

func (e EntryType) Valid() bool {
	return e == EntryQuery || e == EntryCommand || e == EntryEvent
}

type RouteKind string

const (
	RouteDirectLLM       RouteKind = "DIRECT_LLM"
	RouteSQLQuery        RouteKind = "SQL_QUERY"
	RouteFullTextSearch  RouteKind = "FULL_TEXT_SEARCH"
	RouteRAG             RouteKind = "RAG"
	RouteHybrid          RouteKind = "HYBRID_RETRIEVAL"
	RouteCalculation     RouteKind = "CALCULATION"
	RouteTool            RouteKind = "TOOL"
	RouteWorkflow        RouteKind = "WORKFLOW"
	RouteAgent           RouteKind = "AGENT"
	RouteClarification   RouteKind = "CLARIFICATION"
	RouteHumanEscalation RouteKind = "HUMAN_ESCALATION"
	RouteReject          RouteKind = "REJECT"
)

var allRoutes = []RouteKind{
	RouteDirectLLM, RouteSQLQuery, RouteFullTextSearch, RouteRAG, RouteHybrid, RouteCalculation,
	RouteTool, RouteWorkflow, RouteAgent, RouteClarification, RouteHumanEscalation, RouteReject,
}

var implementedRoutes = []RouteKind{
	RouteSQLQuery, RouteCalculation, RouteRAG, RouteHybrid,
	RouteClarification, RouteHumanEscalation, RouteReject,
}

func AllRoutes() []RouteKind {
	return slices.Clone(allRoutes)
}

func ImplementedRoutes() []RouteKind {
	return slices.Clone(implementedRoutes)
}

func (r RouteKind) Valid() bool {
	switch r {
	case RouteDirectLLM, RouteSQLQuery, RouteFullTextSearch, RouteRAG, RouteHybrid, RouteCalculation,
		RouteTool, RouteWorkflow, RouteAgent, RouteClarification, RouteHumanEscalation, RouteReject:
		return true
	default:
		return false
	}
}

func (r RouteKind) Implemented() bool {
	switch r {
	case RouteSQLQuery, RouteCalculation, RouteRAG, RouteHybrid,
		RouteClarification, RouteHumanEscalation, RouteReject:
		return true
	default:
		return false
	}
}

func (r RouteKind) NeedsModel() bool {
	switch r {
	case RouteDirectLLM, RouteRAG, RouteHybrid, RouteAgent:
		return true
	default:
		return false
	}
}

type Slot struct {
	Name   string     `json:"name"`
	Entity *EntityRef `json:"entity,omitempty"`
	Value  *Value     `json:"value,omitempty"`
	Text   string     `json:"text,omitempty"`
}

type Intent struct {
	Name       string          `json:"name"`
	Confidence float64         `json:"confidence"`
	Slots      map[string]Slot `json:"slots,omitempty"`
	Missing    []string        `json:"missing,omitempty"`
	Rule       string          `json:"rule"`
}

type StepKind string

const (
	StepTool      StepKind = "tool"
	StepRetrieve  StepKind = "retrieve"
	StepCalculate StepKind = "calculate"
	StepGenerate  StepKind = "generate"
)

func (k StepKind) Valid() bool {
	return k == StepTool || k == StepRetrieve || k == StepCalculate || k == StepGenerate
}

type Step struct {
	Kind StepKind          `json:"kind"`
	Name string            `json:"name"`
	Args map[string]string `json:"args,omitempty"`
}

type RoutePlan struct {
	Route    RouteKind    `json:"route"`
	Intent   Intent       `json:"intent"`
	Steps    []Step       `json:"steps,omitempty"`
	Template string       `json:"template,omitempty"`
	Reason   string       `json:"reason"`
	Outcome  Outcome      `json:"outcome,omitempty"`
	Checked  []RouteCheck `json:"checked,omitempty"`
	Narrowed Narrowing    `json:"narrowed,omitzero"`
}

func (p RoutePlan) Validate() error {
	if !p.Route.Valid() {
		return Errorf(FaultCode, fmt.Sprintf("route không hợp lệ: %q", p.Route))
	}
	if p.Outcome != "" && !p.Outcome.Valid() {
		return Errorf(FaultCode, fmt.Sprintf("outcome không hợp lệ: %q", p.Outcome))
	}
	if !(p.Intent.Confidence >= 0 && p.Intent.Confidence <= 1) {
		return Errorf(FaultCode, fmt.Sprintf("intent confidence ngoài [0,1]: %v", p.Intent.Confidence))
	}
	for i, st := range p.Steps {
		if !st.Kind.Valid() {
			return Errorf(FaultCode, fmt.Sprintf("step[%d] kind không hợp lệ: %q", i, st.Kind))
		}
		if strings.TrimSpace(st.Name) == "" {
			return Errorf(FaultCode, fmt.Sprintf("step[%d] thiếu tên", i))
		}
	}
	return nil
}

type RouteCheck struct {
	Rule   string    `json:"rule"`
	Route  RouteKind `json:"route"`
	Fired  bool      `json:"fired"`
	Detail string    `json:"detail,omitempty"`
}

const NarrowByScope = "scope"

type Narrowing struct {
	Slot    string   `json:"slot"`
	By      string   `json:"by"`
	Before  []string `json:"before"`
	After   []string `json:"after"`
	Chosen  string   `json:"chosen,omitempty"`
	ByLabel string   `json:"-"`
}

type Outcome string

const (
	OutcomeResolved              Outcome = "RESOLVED"
	OutcomeClarificationRequired Outcome = "CLARIFICATION_REQUIRED"
	OutcomeInsufficientEvidence  Outcome = "INSUFFICIENT_EVIDENCE"
	OutcomeSourceConflict        Outcome = "SOURCE_CONFLICT"
	OutcomePermissionDenied      Outcome = "PERMISSION_DENIED"
	OutcomeHumanReviewRequired   Outcome = "HUMAN_REVIEW_REQUIRED"
	OutcomeOutOfScope            Outcome = "OUT_OF_SCOPE"
	OutcomeSystemFailure         Outcome = "SYSTEM_FAILURE"
)

var allOutcomes = []Outcome{
	OutcomeResolved, OutcomeClarificationRequired, OutcomeInsufficientEvidence, OutcomeSourceConflict,
	OutcomePermissionDenied, OutcomeHumanReviewRequired, OutcomeOutOfScope, OutcomeSystemFailure,
}

func AllOutcomes() []Outcome {
	return slices.Clone(allOutcomes)
}

func (o Outcome) Valid() bool {
	switch o {
	case OutcomeResolved, OutcomeClarificationRequired, OutcomeInsufficientEvidence, OutcomeSourceConflict,
		OutcomePermissionDenied, OutcomeHumanReviewRequired, OutcomeOutOfScope, OutcomeSystemFailure:
		return true
	default:
		return false
	}
}
