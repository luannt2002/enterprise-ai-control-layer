// Package contracts chứa các kiểu dữ liệu dùng chung giữa mọi thành phần của EAIS.
//
// Package này chỉ chứa KIỂU, không chứa hành vi phụ thuộc hạ tầng, và không import
// package nào khác của EAIS — nhờ vậy mọi package đều dùng được nó mà không sinh
// vòng import. Interface (Normalizer, Router, Validator…) do bên dùng khai báo cạnh
// chỗ dùng, theo thành ngữ Go.
//
// Ba luật mà các kiểu ở đây phục vụ (xem docs/01-architecture.md):
//   - model không bao giờ là nguồn của một con số → giá trị luôn có kiểu (Value) và
//     luôn gắn với bằng chứng (Evidence) có nguồn;
//   - tenant lấy từ danh tính đã xác thực (Principal), không từ nội dung request;
//   - mọi lượt truy được: route, bằng chứng, phán quyết kiểm, phiên bản pack.
package contracts

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// TenantID là định danh tổ chức / công ty sở hữu dữ liệu (ranh giới cô lập cứng RLS).
type TenantID string

// WorkspaceID là định danh không gian làm việc / nhóm / phòng ban bên trong một Tenant.
type WorkspaceID string

// PrincipalKind phân biệt loại tác nhân: người thật, dịch vụ tự động, hoặc tác nhân AI.
type PrincipalKind string

const (
	PrincipalUser    PrincipalKind = "user"
	PrincipalService PrincipalKind = "service"
	PrincipalAgent   PrincipalKind = "agent"
)

// Valid kiểm tra PrincipalKind thuộc tập hợp lệ.
func (k PrincipalKind) Valid() bool {
	return k == PrincipalUser || k == PrincipalService || k == PrincipalAgent
}

// DefaultWorkspaceID là workspace mặc định dùng tường minh khi tenant chưa phân chia nhiều workspace.
const DefaultWorkspaceID WorkspaceID = "default"

// ScopeInheritAll là phạm vi ủy quyền tường minh cho phép Actor kế thừa toàn bộ quyền của Principal.
// Tuyệt đối không dùng slice rỗng để ngầm hiểu là toàn quyền (fail-closed).
const ScopeInheritAll = "*"

// ExecutionMode phân loại TƯỜNG MINH ai đang thực thi lượt hiện tại.
type ExecutionMode string

const (
	ModeHumanDirect          ExecutionMode = "human_direct"             // Chính nhân viên trực tiếp thao tác
	ModeAgentOnBehalfOfHuman ExecutionMode = "agent_on_behalf_of_human" // AI Agent hành động thay mặt nhân viên
	ModeServiceDirect        ExecutionMode = "service_direct"           // Hệ thống/cron tự động chạy ngầm
	ModeAgentAutonomous      ExecutionMode = "agent_autonomous"         // AI Agent chạy độc lập không gắn nhân viên
	ModeDelegatedOther       ExecutionMode = "delegated_other"          // Các trường hợp ủy quyền hợp lệ khác
	ModeInvalid              ExecutionMode = "invalid"                  // Danh tính không hợp lệ (fail-closed)
)

// Actor biểu diễn tác nhân trực tiếp thực thi hành động THAY MẶT cho Principal
// (mô hình Dual Identity theo chuẩn RFC 8693 `act` claim).
type Actor struct {
	ID           string        `json:"id"`
	Kind         PrincipalKind `json:"kind"`
	DelegationID string        `json:"delegation_id,omitempty"`
	// Scopes liệt kê TƯỜNG MINH các quyền được ủy quyền (fail-closed: rỗng = từ chối; dùng ScopeInheritAll="*" nếu kế thừa hết).
	Scopes []string `json:"scopes"`
}

// Validate kiểm tra tính hợp lệ của Actor ủy quyền (fail-closed).
func (a *Actor) Validate() error {
	if a == nil {
		return nil
	}
	if strings.TrimSpace(a.ID) == "" {
		return Errorf(FaultPolicy, "actor ủy quyền thiếu id")
	}
	if !a.Kind.Valid() {
		return Errorf(FaultPolicy, fmt.Sprintf("actor kind không hợp lệ: %q", a.Kind))
	}
	if len(a.Scopes) == 0 {
		return Errorf(FaultPolicy, "actor ủy quyền phải khai báo scopes tường minh (không được để rỗng)")
	}
	for _, sc := range a.Scopes {
		if strings.TrimSpace(sc) == "" {
			return Errorf(FaultPolicy, "actor ủy quyền chứa scope rỗng")
		}
	}
	return nil
}

// AllowsScope kiểm tra phạm vi ủy quyền có cho phép capability/scope này không (fail-closed).
func (a *Actor) AllowsScope(scope string) bool {
	if a == nil {
		return true
	}
	if scope == "" || len(a.Scopes) == 0 {
		return false
	}
	return slices.Contains(a.Scopes, ScopeInheritAll) || slices.Contains(a.Scopes, scope)
}

// Clone trả bản sao độc lập của Actor.
func (a *Actor) Clone() *Actor {
	if a == nil {
		return nil
	}
	cp := *a
	cp.Scopes = slices.Clone(a.Scopes)
	return &cp
}

// Principal là danh tính ĐÃ XÁC THỰC (phi-PII) của bên gọi đi vào lõi kiểm soát.
//
// Tenant và Workspace luôn lấy từ token đã xác thực tại cổng Auth, tuyệt đối không lấy từ body request.
type Principal struct {
	ID          string            `json:"id"`
	TenantID    TenantID          `json:"tenant_id"`
	WorkspaceID WorkspaceID       `json:"workspace_id,omitempty"`
	Kind        PrincipalKind     `json:"kind"`
	ActedBy     *Actor            `json:"acted_by,omitempty"`
	Roles       []string          `json:"roles"`
	Permissions []string          `json:"permissions,omitempty"`
	Attributes  map[string]string `json:"attributes,omitempty"`
}

// Validate kiểm tra ràng buộc bất biến của Principal trước khi cho vào lõi kiểm soát (fail-closed).
func (p Principal) Validate() error {
	if strings.TrimSpace(p.ID) == "" {
		return Errorf(FaultPolicy, "principal thiếu id")
	}
	if strings.TrimSpace(string(p.TenantID)) == "" {
		return Errorf(FaultPolicy, "principal thiếu tenant_id")
	}
	if !p.Kind.Valid() {
		return Errorf(FaultPolicy, fmt.Sprintf("principal kind không hợp lệ: %q", p.Kind))
	}
	if p.ActedBy != nil {
		if err := p.ActedBy.Validate(); err != nil {
			return err
		}
		if p.ActedBy.ID == p.ID {
			return Errorf(FaultPolicy, "actor ủy quyền không được trùng id với principal")
		}
	}
	return nil
}

// HasRole báo principal có vai trò nghiệp vụ đó không.
func (p Principal) HasRole(role string) bool {
	return slices.Contains(p.Roles, role)
}

// HasPermission báo principal có quyền tường minh (từ IdP/SSO) đó không.
func (p Principal) HasPermission(perm string) bool {
	return perm != "" && slices.Contains(p.Permissions, perm)
}

// ExecutionMode trả về chế độ thực thi tường minh (Single Source of Truth cho Policy & Audit).
func (p Principal) ExecutionMode() ExecutionMode {
	if !p.Kind.Valid() {
		return ModeInvalid
	}
	if p.ActedBy == nil {
		switch p.Kind {
		case PrincipalUser:
			return ModeHumanDirect
		case PrincipalService:
			return ModeServiceDirect
		case PrincipalAgent:
			return ModeAgentAutonomous
		default:
			return ModeInvalid
		}
	}
	if !p.ActedBy.Kind.Valid() {
		return ModeInvalid
	}
	if p.Kind == PrincipalUser && p.ActedBy.Kind == PrincipalAgent {
		return ModeAgentOnBehalfOfHuman
	}
	return ModeDelegatedOther
}

// IsHumanDirect trả true khi đích thân con người trực tiếp thao tác (không qua AI/service ủy quyền).
func (p Principal) IsHumanDirect() bool {
	return p.ExecutionMode() == ModeHumanDirect
}

// IsDelegated trả true khi hành động đang được thực thi thay mặt chủ thẻ.
func (p Principal) IsDelegated() bool {
	return p.ActedBy != nil
}

// IsAgentActing trả true khi tác nhân AI trực tiếp thực thi (dù độc lập hay thay mặt nhân viên).
func (p Principal) IsAgentActing() bool {
	mode := p.ExecutionMode()
	return mode == ModeAgentOnBehalfOfHuman || mode == ModeAgentAutonomous
}

// EffectiveActorID trả ID của tác nhân trực tiếp bấm nút (Actor nếu ủy quyền, ngược lại là chủ thẻ).
func (p Principal) EffectiveActorID() string {
	if p.ActedBy != nil && p.ActedBy.ID != "" {
		return p.ActedBy.ID
	}
	return p.ID
}

// DelegationAllows kiểm tra lớp ủy quyền (nếu có) có cho phép scope/capability này không.
func (p Principal) DelegationAllows(scope string) bool {
	if p.ActedBy == nil {
		return true
	}
	return p.ActedBy.AllowsScope(scope)
}

// AuditIdentity trả chuỗi truy vết danh tính chuẩn cho Trace/Audit (sạch PII).
func (p Principal) AuditIdentity() string {
	if p.ActedBy != nil {
		return fmt.Sprintf("%s (acted_by: %s:%s)", p.ID, p.ActedBy.Kind, p.ActedBy.ID)
	}
	return p.ID
}

// Clone trả bản sao độc lập của Principal để các request không dùng chung slice/map.
func (p Principal) Clone() Principal {
	p.Roles = slices.Clone(p.Roles)
	p.Permissions = slices.Clone(p.Permissions)
	p.ActedBy = p.ActedBy.Clone()
	if p.Attributes != nil {
		m := make(map[string]string, len(p.Attributes))
		for k, v := range p.Attributes {
			m[k] = v
		}
		p.Attributes = m
	}
	return p
}

// ---------------------------------------------------------------------------
// Giá trị có kiểu và kết quả chuẩn hoá
// ---------------------------------------------------------------------------

type ValueKind string

const (
	ValueNumber   ValueKind = "number"
	ValueQuantity ValueKind = "quantity"
	ValueMoney    ValueKind = "money"
	ValueDate     ValueKind = "date"
	ValuePeriod   ValueKind = "period"
	ValueTime     ValueKind = "time"
	ValueCode     ValueKind = "code"
	ValueTerm     ValueKind = "term"
)

func (k ValueKind) Valid() bool {
	switch k {
	case ValueNumber, ValueQuantity, ValueMoney, ValueDate, ValuePeriod, ValueTime, ValueCode, ValueTerm:
		return true
	default:
		return false
	}
}

// Value: Number lưu chuỗi thập phân chuẩn (không dùng float64 để tránh sai số); Approx=true là ước lượng, không dùng chốt sổ.
type Value struct {
	Kind   ValueKind `json:"kind"`
	Number string    `json:"number,omitempty"`
	Unit   string    `json:"unit,omitempty"`
	Text   string    `json:"text,omitempty"`
	Approx bool      `json:"approx,omitempty"`
}

func (v Value) Validate() error {
	if !v.Kind.Valid() {
		return Errorf(FaultData, fmt.Sprintf("value kind không hợp lệ: %q", v.Kind))
	}
	switch v.Kind {
	case ValueNumber:
		if strings.TrimSpace(v.Number) == "" {
			return Errorf(FaultData, "value number thiếu trường number")
		}
	case ValueQuantity, ValueMoney:
		if strings.TrimSpace(v.Number) == "" || strings.TrimSpace(v.Unit) == "" {
			return Errorf(FaultData, fmt.Sprintf("value %s phải có đủ number và unit", v.Kind))
		}
	case ValueDate:
		if _, err := time.Parse("2006-01-02", v.Text); err != nil {
			return Errorf(FaultData, fmt.Sprintf("value date sai định dạng YYYY-MM-DD: %q", v.Text))
		}
	case ValuePeriod:
		start, end, ok := strings.Cut(v.Text, "/")
		if !ok {
			return Errorf(FaultData, fmt.Sprintf("value period sai định dạng YYYY-MM-DD/YYYY-MM-DD: %q", v.Text))
		}
		t1, err1 := time.Parse("2006-01-02", start)
		t2, err2 := time.Parse("2006-01-02", end)
		if err1 != nil || err2 != nil || t2.Before(t1) {
			return Errorf(FaultData, fmt.Sprintf("value period không hợp lệ: %q", v.Text))
		}
	case ValueTime:
		if _, err := time.Parse("15:04", v.Text); err != nil {
			return Errorf(FaultData, fmt.Sprintf("value time sai định dạng HH:MM: %q", v.Text))
		}
	case ValueCode, ValueTerm:
		if strings.TrimSpace(v.Text) == "" {
			return Errorf(FaultData, fmt.Sprintf("value %s thiếu trường text", v.Kind))
		}
	}
	return nil
}

type Span struct {
	Kind       ValueKind `json:"kind"`
	Raw        string    `json:"raw"`
	Start      int       `json:"start"`
	End        int       `json:"end"`
	Value      Value     `json:"value"`
	Confidence float64   `json:"confidence"`
	Rule       string    `json:"rule"`
}

func (s Span) Validate() error {
	if s.Start < 0 || s.End < s.Start {
		return Errorf(FaultData, fmt.Sprintf("span có vị trí không hợp lệ: [%d:%d]", s.Start, s.End))
	}
	if s.Confidence < 0 || s.Confidence > 1 {
		return Errorf(FaultData, fmt.Sprintf("span confidence ngoài [0,1]: %v", s.Confidence))
	}
	if s.Kind != s.Value.Kind {
		return Errorf(FaultData, fmt.Sprintf("span.kind (%q) lệch với span.value.kind (%q)", s.Kind, s.Value.Kind))
	}
	return s.Value.Validate()
}

type Ambiguity struct {
	Raw        string  `json:"raw"`
	Candidates []Value `json:"candidates"`
	Reason     string  `json:"reason"`
}

type NormalizedInput struct {
	Raw          string      `json:"raw"`
	Text         string      `json:"text"`
	Folded       string      `json:"folded"`
	Canonical    string      `json:"canonical"`
	Spans        []Span      `json:"spans"`
	Ambiguities  []Ambiguity `json:"ambiguities,omitempty"`
	InvalidDates []string    `json:"invalid_dates,omitempty"`
}

func (n NormalizedInput) HasBlockingIssues() bool {
	return len(n.InvalidDates) > 0 || len(n.Ambiguities) > 0
}

func (n NormalizedInput) SpansOf(kinds ...ValueKind) []Span {
	var out []Span
	for _, s := range n.Spans {
		if slices.Contains(kinds, s.Kind) {
			out = append(out, s)
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// Thực thể
// ---------------------------------------------------------------------------

// EntityRef là một thực thể chuẩn đã nhận ra trong đầu vào.
type EntityRef struct {
	ID         string  `json:"id"`
	Type       string  `json:"type"` // loại do pack định nghĩa: project, equipment, team…
	Key        string  `json:"key"`  // khoá chuẩn trong tenant, ví dụ "EX-03"
	Name       string  `json:"name"`
	Mention    string  `json:"mention"` // cụm đã khớp, ở dạng khoá so khớp ("may 3")
	Confidence float64 `json:"confidence"`
	// Start, End: vị trí byte của cụm đã khớp trong văn bản NFC — cùng hệ toạ độ với Span, để
	// biết phần nào của câu đã "thuộc về" thực thể (ví dụ "03" trong "máy 03" không phải lượng).
	Start int `json:"start"`
	End   int `json:"end"`
}

// AmbiguousMention là cụm từ khớp nhiều thực thể mà không phân định được.
type AmbiguousMention struct {
	Mention    string      `json:"mention"`
	Type       string      `json:"type"`
	Candidates []EntityRef `json:"candidates"`
	// Start, End: vị trí byte của cụm trong NormalizedInput.Raw, cùng hệ toạ độ với EntityRef.Start/End và Span. Một thực
	// thể do router gỡ từ bí danh mơ hồ lấy từ Candidates nên KHÔNG mang vị trí; muốn biết phần nào của câu đã "thuộc về" một tên
	// thực thể (ví dụ "03" của "máy 03" không phải con số) thì phải dùng vị trí của cụm mơ hồ này.
	Start int `json:"start"`
	End   int `json:"end"`
}

// Resolution là kết quả chặng S3.
type Resolution struct {
	Entities  []EntityRef        `json:"entities"`
	Ambiguous []AmbiguousMention `json:"ambiguous,omitempty"`
}

// OfType trả thực thể đầu tiên thuộc một trong các loại cho trước.
func (r Resolution) OfType(types ...string) (EntityRef, bool) {
	for _, e := range r.Entities {
		for _, t := range types {
			if e.Type == t {
				return e, true
			}
		}
	}
	return EntityRef{}, false
}

// ---------------------------------------------------------------------------
// Ý định và route
// ---------------------------------------------------------------------------

// EntryType là lối vào của một yêu cầu (docs/01-architecture.md §2.1).
type EntryType string

const (
	EntryQuery   EntryType = "QUERY"
	EntryCommand EntryType = "COMMAND"
	EntryEvent   EntryType = "EVENT"
)

// RouteKind là một trong 12 đường xử lý (docs/CONVENTIONS.md §4.1).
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

// AllRoutes liệt kê đủ 12 route — để kiểm cấu hình pack và để test đếm.
var AllRoutes = []RouteKind{
	RouteDirectLLM, RouteSQLQuery, RouteFullTextSearch, RouteRAG, RouteHybrid, RouteCalculation,
	RouteTool, RouteWorkflow, RouteAgent, RouteClarification, RouteHumanEscalation, RouteReject,
}

// Valid báo route có thuộc danh sách 12 route không.
func (r RouteKind) Valid() bool {
	for _, k := range AllRoutes {
		if r == k {
			return true
		}
	}
	return false
}

// NeedsModel báo route có cần model diễn đạt không. Route trả lời bằng mẫu câu của
// tenant thì không gọi model (luật cứng 1 của luồng hỏi).
func (r RouteKind) NeedsModel() bool {
	switch r {
	case RouteDirectLLM, RouteRAG, RouteHybrid, RouteAgent:
		return true
	default:
		return false
	}
}

// Slot là một khe đã điền của ý định.
type Slot struct {
	Name   string     `json:"name"`
	Entity *EntityRef `json:"entity,omitempty"`
	Value  *Value     `json:"value,omitempty"`
	Text   string     `json:"text,omitempty"`
}

// Intent là kết quả chặng S4.
type Intent struct {
	Name       string          `json:"name"`
	Confidence float64         `json:"confidence"`
	Slots      map[string]Slot `json:"slots,omitempty"`
	Missing    []string        `json:"missing,omitempty"` // khe bắt buộc còn thiếu
	Rule       string          `json:"rule"`              // luật nào đã khớp
}

// StepKind là loại một bước trong kế hoạch.
type StepKind string

const (
	StepTool      StepKind = "tool"
	StepRetrieve  StepKind = "retrieve"
	StepCalculate StepKind = "calculate"
	StepGenerate  StepKind = "generate"
)

// Step là một bước trong kế hoạch route.
type Step struct {
	Kind StepKind          `json:"kind"`
	Name string            `json:"name"`
	Args map[string]string `json:"args,omitempty"`
}

// RoutePlan là kết quả chặng S5.
type RoutePlan struct {
	Route  RouteKind `json:"route"`
	Intent Intent    `json:"intent"`
	Steps  []Step    `json:"steps,omitempty"`
	// Template là tên mẫu câu của tenant dùng khi route không cần model.
	Template string `json:"template,omitempty"`
	Reason   string `json:"reason"`
	// Outcome do router quyết khi kết thúc sớm (hỏi lại, từ chối); rỗng = chặng thực thi quyết.
	Outcome Outcome `json:"outcome,omitempty"`
	// Checked: các bậc kiểm router đã đi qua theo thứ tự, kể cả bậc đã chặn — đường quyết định ghi đúng lúc quyết định (R2-03), chỉ để
	// giải thích: không bậc nào đọc lại nó để quyết.
	Checked []RouteCheck `json:"checked,omitempty"`
	// Narrowed: lần router gỡ bí danh mơ hồ bằng ngữ cảnh (thực thể cha đã nêu, phạm vi dữ liệu của người hỏi). Slot rỗng = không gỡ lần nào.
	Narrowed Narrowing `json:"narrowed,omitzero"`
}

// RouteCheck là MỘT bậc kiểm của router (RoutePlan.Checked). Bậc nào chưa được xét vì bậc trước đã chặn thì không có mặt.
type RouteCheck struct {
	Rule   string    `json:"rule"`             // tên bậc kiểm: "nhiều ý định cùng khớp", "capability của ý định", "phạm vi dữ liệu"…
	Route  RouteKind `json:"route"`            // route mà bậc này chọn khi nó chặn (hay khi nó áp dụng)
	Fired  bool      `json:"fired"`            // bậc này đã chặn / áp dụng — quyết định route
	Detail string    `json:"detail,omitempty"` // dữ kiện đã kiểm và kết quả của nó
}

// NarrowByScope (Narrowing.By): khe còn thiếu — giữ ứng viên nằm trong phạm vi dữ liệu của người hỏi. Khi khe đã điền bằng một thực thể
// thuộc KIỂU CHA do pack khai (intents.yaml narrow_parent), By là tên kiểu đó: giữ ứng viên thuộc thực thể ấy (F-005).
const NarrowByScope = "scope"

// Narrowing ghi một lần router gỡ bí danh mơ hồ: ứng viên TRƯỚC và SAU khi lọc, và thực thể được chọn.
type Narrowing struct {
	Slot   string   `json:"slot"`
	By     string   `json:"by"`
	Before []string `json:"before"`           // khoá các ứng viên của cụm mơ hồ trước khi lọc (không trùng, theo thứ tự gặp)
	After  []string `json:"after"`            // khoá các ứng viên còn lại sau khi lọc
	Chosen string   `json:"chosen,omitempty"` // khoá thực thể được chọn; rỗng = lọc xong vẫn không gỡ được
	// ByLabel: tên gọi kiểu cha của pack ("dự án") cho lời giải thích khi By là kiểu cha; không vào JSON (suy lại được từ pack).
	ByLabel string `json:"-"`
}

// Outcome là kết quả CÓ KIỂU của một lượt hỏi (docs/04 §4): client đọc trường này, không đoán
// từ câu chữ của mẫu.
type Outcome string

// Các kết quả. Xung đột giải được bằng thẩm quyền vẫn là RESOLVED (xung đột được liệt kê kèm);
// nguồn ngang thẩm quyền lệch nhau là HUMAN_REVIEW_REQUIRED.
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

// ---------------------------------------------------------------------------
// Bằng chứng và ngữ cảnh
// ---------------------------------------------------------------------------

// EvidenceKind là loại một bằng chứng.
type EvidenceKind string

const (
	EvidenceFact        EvidenceKind = "fact"        // số liệu có kiểu từ nguồn có cấu trúc
	EvidencePassage     EvidenceKind = "passage"     // đoạn tài liệu
	EvidenceEvent       EvidenceKind = "event"       // sự kiện trong event store
	EvidenceCalculation EvidenceKind = "calculation" // kết quả phép tính tất định, có công thức
	EvidencePolicy      EvidenceKind = "policy"      // luật/chính sách của tenant
	EvidenceHistory     EvidenceKind = "history"     // tin trước trong hội thoại
	EvidenceQuestion    EvidenceKind = "question"    // con số do chính người hỏi đưa ra (câu xác nhận) — không phải số liệu
)

// SourceRef chỉ ra một bằng chứng đến từ đâu.
type SourceRef struct {
	SourceID        string `json:"source_id,omitempty"`
	SourceType      string `json:"source_type"` // warehouse_slip, site_report, sop, provider_feed…
	Name            string `json:"name"`
	DocumentID      string `json:"document_id,omitempty"`
	DocumentVersion int    `json:"document_version,omitempty"`
	URI             string `json:"uri,omitempty"`
}

// KnowledgeNoticeKind là lý do capability tri thức không trả đoạn dù có tài liệu khớp câu hỏi.
type KnowledgeNoticeKind string

const (
	NoticeVersionConflict    KnowledgeNoticeKind = "version_conflict"     // ≥ 2 bản cùng đang hiệu lực (BR-DOC-01)
	NoticeNoEffectiveVersion KnowledgeNoticeKind = "no_effective_version" // không bản nào đã duyệt và đang hiệu lực
)

// DocumentVersionInfo là một bản của tài liệu nêu trong thông báo.
type DocumentVersionInfo struct {
	Version                                  int
	Status, EffectiveFrom, EffectiveTo, Hold string
}

// KnowledgeNotice: tài liệu khớp câu hỏi nhất không có ĐÚNG MỘT bản làm căn cứ. KnowledgeRetriever trả nó dưới dạng
// error, nhưng đây KHÔNG phải lỗi hệ thống: pipeline nói rõ cho người hỏi, không chọn bản ngầm. Chỉ nêu các bản
// người hỏi được thấy.
type KnowledgeNotice struct {
	Kind              KnowledgeNoticeKind
	DocumentID, Title string
	Versions          []DocumentVersionInfo // theo thứ tự bản
}

func (n *KnowledgeNotice) Error() string {
	return "tài liệu " + n.DocumentID + ": " + string(n.Kind)
}

// Evidence là đơn vị duy nhất đi vào ngữ cảnh, và là thứ duy nhất một câu trả lời
// được phép dựa vào.
type Evidence struct {
	ID     string       `json:"id"` // "E1", "E2"… ổn định trong một lượt
	Kind   EvidenceKind `json:"kind"`
	Text   string       `json:"text"`
	Values []Value      `json:"values,omitempty"` // giá trị có kiểu nằm trong bằng chứng — để kiểm số
	Source SourceRef    `json:"source"`
	// Authority là hạng thẩm quyền của nguồn trong CÙNG một chỉ số (nhỏ = mạnh hơn).
	Authority  int       `json:"authority"`
	ObservedAt time.Time `json:"observed_at"`
	Confidence float64   `json:"confidence"`
	// Formula chỉ có ở bằng chứng phép tính: công thức + mã bằng chứng đầu vào.
	Formula string `json:"formula,omitempty"`
	// Subject, Metric, Period: chủ thể (id thực thể) / chỉ số / kỳ ("YYYY-MM-DD" hoặc
	// "YYYY-MM-DD/YYYY-MM-DD") của bằng chứng số liệu — để ràng buộc claim đủ bộ (G5). Trống ở
	// bằng chứng văn bản.
	Subject string `json:"subject,omitempty"`
	Metric  string `json:"metric,omitempty"`
	Period  string `json:"period,omitempty"`
}

// Conflict là chỗ các nguồn cùng chỉ số nói khác nhau.
type Conflict struct {
	Key         string   `json:"key"` // chỉ số|thực thể|kỳ
	EvidenceIDs []string `json:"evidence_ids"`
	Policy      string   `json:"policy"`    // chính sách đã áp
	ChosenID    string   `json:"chosen_id"` // bằng chứng được chọn (rỗng nếu chờ người duyệt)
	NeedsReview bool     `json:"needs_review"`
	Reason      string   `json:"reason"`
	// Others: giá trị của các nguồn KHÔNG được chọn (có cấu trúc, để câu trả lời kê có nhãn).
	Others []SourceValue `json:"others,omitempty"`
}

// SourceValue là giá trị một loại nguồn báo cho một chỉ số.
type SourceValue struct {
	SourceType string `json:"source_type"`
	Number     string `json:"number"`
	Unit       string `json:"unit"`
	// EvidenceIDs: các fact của nguồn này cộng lại thành Number.
	EvidenceIDs []string `json:"evidence_ids,omitempty"`
}

// Dropped ghi bằng chứng bị loại khỏi ngữ cảnh và vì sao.
type Dropped struct {
	EvidenceID string `json:"evidence_id"`
	Reason     string `json:"reason"`
}

// ContextPackage là kết quả chặng S7 — toàn bộ thứ model hoặc mẫu câu được nhìn thấy.
type ContextPackage struct {
	Evidence  []Evidence `json:"evidence"`
	Conflicts []Conflict `json:"conflicts,omitempty"`
	Dropped   []Dropped  `json:"dropped,omitempty"`
	Chars     int        `json:"chars"`
}

// ByID tìm bằng chứng theo mã.
func (p ContextPackage) ByID(id string) (Evidence, bool) {
	for _, e := range p.Evidence {
		if e.ID == id {
			return e, true
		}
	}
	return Evidence{}, false
}

// ---------------------------------------------------------------------------
// Sinh câu trả lời và kiểm
// ---------------------------------------------------------------------------

// Usage là lượng token một lời gọi model đã dùng.
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	CacheRead    int `json:"cache_read"`
	CacheWrite   int `json:"cache_write"`
}

// Claim là một khẳng định trong câu trả lời kèm bằng chứng đỡ nó.
type Claim struct {
	Text        string   `json:"text"`
	EvidenceIDs []string `json:"evidence_ids"`
	// Ràng buộc đủ bộ của MỘT con số trong câu (G5): chủ thể / chỉ số / kỳ / giá trị (kèm đơn vị)
	// / nguồn. Claim chỉ trích văn bản tài liệu thì để trống phần này.
	Subject string `json:"subject,omitempty"`
	Metric  string `json:"metric,omitempty"`
	Period  string `json:"period,omitempty"`
	Value   *Value `json:"value,omitempty"`
	Source  string `json:"source,omitempty"` // loại nguồn: warehouse_slip, erp, calculation, question…
	// Kind: kiểu của ý khi pack chọn chế độ trả lời bang_chung_va_kien_thuc_nghe (ClaimEvidence, ClaimExpert); rỗng = claim của chế độ chỉ bằng
	// chứng (như cũ).
	Kind string `json:"kind,omitempty"`
}

// Kiểu ý (Claim.Kind) của chế độ trả lời bang_chung_va_kien_thuc_nghe. Không có kiểu "số tính ra" hay loại "số người hỏi đưa": mọi số trong câu giao
// chỉ có một nguồn là bằng chứng (soát bước 10 vòng 1, CHẶN-1 / CHẶN-2).
const (
	ClaimEvidence = "bang_chung"     // ý lấy từ bằng chứng: trỏ id đoạn, số phải có trong bằng chứng như cũ
	ClaimExpert   = "kien_thuc_nghe" // ý kiến thức nghề (cơ chế, nguyên nhân, hướng xử lý): không bằng chứng, không được mang số / mã (P4)
)

// Draft là câu trả lời CHƯA được kiểm.
type Draft struct {
	Text   string  `json:"text"`
	Claims []Claim `json:"claims,omitempty"`
	Model  string  `json:"model,omitempty"`
	Usage  Usage   `json:"usage"`
	// FromTemplate = câu dựng bằng mẫu câu của tenant, không qua model.
	FromTemplate bool `json:"from_template"`
	// Refused = model trả ĐÚNG khuôn và nói bằng chứng không trả lời được (answer rỗng). Bản nháp rỗng KHÔNG có cờ này là đầu ra hỏng
	// (sai khuôn, khoảng trắng, null) — đi qua S9 và bị chặn, không được hiểu là "không có" (soát độc lập 23/10, như C2 F-04).
	Refused bool `json:"refused,omitempty"`
	// Verbatim = chữ của bản nháp là nguyên văn bằng chứng (model tất định trích), không phải model viết lại: câu giao dùng mẫu chính, không dùng
	// mẫu <mẫu>_model. Tên model (Model) chỉ để ghi vết — lượt dự phòng ghi lý do vào đó.
	Verbatim bool `json:"verbatim,omitempty"`
}

// Severity là mức nghiêm trọng (docs/CONVENTIONS.md §4.4).
type Severity string

const (
	SeverityS1 Severity = "S1"
	SeverityS2 Severity = "S2"
	SeverityS3 Severity = "S3"
	SeverityS4 Severity = "S4"
)

// Violation là một vi phạm validator phát hiện.
type Violation struct {
	Validator string   `json:"validator"`
	Code      string   `json:"code"`
	Severity  Severity `json:"severity"`
	Detail    string   `json:"detail"`
}

// Action là việc làm sau khi kiểm.
type Action string

const (
	ActionAccept   Action = "accept"
	ActionFallback Action = "fallback" // trả mẫu câu "chưa đủ dữ liệu chính xác" của tenant
	ActionClarify  Action = "clarify"
	ActionEscalate Action = "escalate"
)

// Verdict là kết quả chặng S9.
type Verdict struct {
	Pass       bool        `json:"pass"`
	Violations []Violation `json:"violations,omitempty"`
	Action     Action      `json:"action"`
}

// ---------------------------------------------------------------------------
// Hợp đồng HTTP của lối vào QUERY
// ---------------------------------------------------------------------------

// AskRequest là một câu hỏi. Không có tenant ở đây — tenant lấy từ Principal.
type AskRequest struct {
	ConversationID string `json:"conversation_id"`
	MessageID      string `json:"message_id"`
	Text           string `json:"text"`
}

// Citation trỏ một câu trả lời về nguồn.
type Citation struct {
	EvidenceID string    `json:"evidence_id"`
	Source     SourceRef `json:"source"`
}

// Clarification là câu hỏi lại khi đầu vào thiếu/mơ hồ.
type Clarification struct {
	Question   string      `json:"question"`
	Missing    []string    `json:"missing,omitempty"`
	Candidates []EntityRef `json:"candidates,omitempty"`
}

// AskResponse là kết quả một lượt hỏi.
type AskResponse struct {
	Answer        string         `json:"answer"`
	Outcome       Outcome        `json:"outcome"`
	Route         RouteKind      `json:"route"`
	Intent        string         `json:"intent"`
	Citations     []Citation     `json:"citations,omitempty"`
	Conflicts     []Conflict     `json:"conflicts,omitempty"`
	Clarification *Clarification `json:"clarification,omitempty"`
	Verdict       Verdict        `json:"verdict"`
	PackVersion   string         `json:"pack_version"`
	TraceID       string         `json:"trace_id"`
}
