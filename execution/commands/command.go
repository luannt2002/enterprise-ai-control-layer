package commands

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/policy"
)

const CommandOpenDiscrepancyTicket = "open_discrepancy_ticket"

const TicketOpen = "OPEN"

const CapMetricsRead = policy.CapMetricsRead

type Status string

const (
	StatusDone    Status = "DONE"
	StatusUnknown Status = "UNKNOWN"
	StatusFailed  Status = "FAILED"
)

type ReasonCode string

const (
	ReasonInvalidRequest       ReasonCode = "INVALID_REQUEST"
	ReasonIdempotencyKeyReused ReasonCode = "IDEMPOTENCY_KEY_REUSED"
	ReasonPermissionDenied     ReasonCode = ReasonCode(contracts.OutcomePermissionDenied)
	ReasonInsufficientEvidence ReasonCode = ReasonCode(contracts.OutcomeInsufficientEvidence)
	ReasonHumanReviewRequired  ReasonCode = ReasonCode(contracts.OutcomeHumanReviewRequired)
	ReasonNoDiscrepancy        ReasonCode = "NO_DISCREPANCY"
	ReasonDuplicateOpenTicket  ReasonCode = "DUPLICATE_OPEN_TICKET"
	ReasonStoreUnavailable     ReasonCode = "STORE_UNAVAILABLE"
	ReasonCommitUnknown        ReasonCode = "COMMIT_UNKNOWN"
	ReasonReadbackUnavailable  ReasonCode = "READBACK_UNAVAILABLE"
	ReasonVerifyMismatch       ReasonCode = "VERIFY_MISMATCH"
	ReasonInternalError        ReasonCode = "INTERNAL_ERROR"
)

type Retry string

const (
	RetryNone       Retry = "none"
	RetrySameKey    Retry = "same_key"
	RetryFixRequest Retry = "fix_request"
	RetryLater      Retry = "later"
)

type Request struct {
	CommandID  string `json:"command_id"`
	SubjectKey string `json:"subject_key"`
	Metric     string `json:"metric"`
	Day        string `json:"day"`
}

type Operand struct {
	Metric string `json:"metric"`
	Value  string `json:"value"`
	Unit   string `json:"unit"`
}

type Ticket struct {
	ID         string   `json:"id"`
	Status     string   `json:"status"`
	SubjectKey string   `json:"subject_key,omitempty"`
	Metric     string   `json:"metric,omitempty"`
	Day        string   `json:"day,omitempty"`
	Left       *Operand `json:"left,omitempty"`
	Right      *Operand `json:"right,omitempty"`
	Diff       string   `json:"diff,omitempty"`
	Approx     *bool    `json:"approx,omitempty"`
}

type Result struct {
	Status     Status     `json:"status"`
	ReasonCode ReasonCode `json:"reason_code"`

	Detail string `json:"detail"`

	InvalidFields []string `json:"invalid_fields,omitempty"`

	Fault    string  `json:"fault,omitempty"`
	Retry    Retry   `json:"retry"`
	Replayed bool    `json:"replayed"`
	Ticket   *Ticket `json:"ticket,omitempty"`

	TraceID string `json:"trace_id"`
}

func (r Result) HTTPStatus() int {
	if r.Status == StatusDone {
		return http.StatusOK
	}
	return contracts.HTTPStatus(contracts.Errorf(r.Fault, string(r.ReasonCode)))
}

func (r Result) FaultClass() string {
	class, _, _ := strings.Cut(r.Fault, ":")
	return class
}

func (r Result) MarshalJSON() ([]byte, error) {
	type plain Result
	p := plain(r)
	p.Fault = r.FaultClass()
	return json.Marshal(p)
}

func (r Result) withFields(fields []string) Result {
	if len(fields) > 0 {
		r.InvalidFields = fields
	}
	return r
}

type reasonInfo struct {
	status Status
	fault  string
	retry  Retry
	detail string
}

var reasons = map[ReasonCode]reasonInfo{
	ReasonInvalidRequest: {StatusFailed, "input", RetryFixRequest,
		"Yêu cầu không hợp lệ: sửa các trường sai (nếu có nêu ở invalid_fields) rồi gửi lại; tenant, người gọi, vai và phạm vi chỉ lấy từ token, không đưa vào thân yêu cầu."},
	ReasonIdempotencyKeyReused: {StatusFailed, "input", RetryFixRequest,
		"command_id này đã dùng cho một yêu cầu khác nội dung: gửi lại đúng nội dung cũ, hoặc dùng command_id mới cho yêu cầu mới."},
	ReasonPermissionDenied: {StatusFailed, "policy", RetryNone,
		"Bạn không có quyền tạo phiếu cho yêu cầu này."},
	ReasonInsufficientEvidence: {StatusFailed, "data", RetryLater,
		"Chưa đủ số liệu có thẩm quyền để tính chênh lệch của thực thể trong ngày này (thiếu một vế); thử lại khi dữ liệu đã bổ sung."},
	ReasonHumanReviewRequired: {StatusFailed, "data", RetryLater,
		"Một vế có hai nguồn ngang thẩm quyền nói khác nhau quá dung sai; cần người quyết trước khi tạo phiếu."},
	ReasonNoDiscrepancy: {StatusFailed, "data", RetryNone,
		"Chênh lệch không vượt ngưỡng nên không tạo phiếu."},
	ReasonDuplicateOpenTicket: {StatusFailed, "data", RetryNone,
		"Đã có phiếu đang mở cho cùng thực thể, chỉ số và ngày; xem mã phiếu ở trường ticket."},
	ReasonStoreUnavailable: {StatusFailed, contracts.Infra("postgres"), RetrySameKey,
		"Hệ thống lưu trữ tạm thời không dùng được và yêu cầu chưa được ghi; gửi lại với cùng command_id."},
	ReasonCommitUnknown: {StatusUnknown, contracts.Infra("postgres"), RetrySameKey,
		"Chưa biết yêu cầu đã được ghi hay chưa; gửi lại với cùng command_id để biết kết quả."},
	ReasonReadbackUnavailable: {StatusUnknown, contracts.Infra("postgres"), RetrySameKey,
		"Yêu cầu đã được ghi nhưng chưa đọc lại để xác nhận được; gửi lại với cùng command_id."},
	ReasonVerifyMismatch: {StatusUnknown, contracts.FaultCode, RetryNone,
		"Phiếu đã được ghi nhưng đọc lại không khớp; cần người xem audit, không tạo lại bằng command_id mới."},

	ReasonInternalError: {StatusFailed, contracts.FaultCode, RetryNone,
		"Lỗi hệ thống không lường trước; yêu cầu chưa được ghi. Báo người vận hành kèm trace_id."},
}

const internalUnknownDetail = "Lỗi hệ thống không lường trước và chưa biết yêu cầu đã được ghi hay chưa. Báo người vận hành kèm trace_id."

func resultFor(code ReasonCode) Result {
	ri := reasons[code]
	return Result{Status: ri.status, ReasonCode: code, Detail: ri.detail, Fault: ri.fault, Retry: ri.retry}
}

func internalResult(status Status) Result {
	r := resultFor(ReasonInternalError)
	if status == StatusUnknown {
		r.Status, r.Detail = StatusUnknown, internalUnknownDetail
	}
	return r
}
