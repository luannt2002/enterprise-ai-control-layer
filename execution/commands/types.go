package commands

import (
	"context"
	"errors"
	"github.com/luannt2002/enterprise-ai-control-layer/core/policy"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"time"
)

const (
	StepOK      = "ok"
	StepSkipped = "skipped"
	StepDeviant = "deviant"
	StepError   = "error"
)

const (
	stAccept = iota
	stTenant
	stUnderstand
	stParams
	stPermission
	stLedger
	stRules
	stWrite
	stVerify
	numStages
)

var stages = [numStages]struct{ code, name string }{
	{"C0", "accept"}, {"C1", "tenant"}, {"C2", "understand"}, {"C3", "params"}, {"C4", "permission"},
	{"C4b", "ledger"}, {"C5", "rules"}, {"C6", "write"}, {"C7", "verify"},
}

type Step struct {
	Code     string
	Name     string
	Status   string
	Input    []string
	Output   []string
	Decision string
	Reason   string
	Rejected []string
	Evidence []string

	Fault string

	Error string
}

type Outcome struct {
	Result Result
	Steps  []Step

	Question string
	Entity   string
	Evidence []string

	Cause error
}

type Caller struct {
	ID          string
	Roles       []string
	EntityScope string
}

type EvidenceSnap struct {
	ID         string
	Kind       string
	SourceType string
	SourceRef  string
	Value      string
	Unit       string
	Day        string
	Authority  int
}

type TicketRecord struct {
	ID          string
	Status      string
	EntityID    string
	SubjectKey  string
	Metric      string
	Day         string
	Left, Right Operand
	Diff        string
	Approx      bool
	Formula     string
	Evidence    []EvidenceSnap
	CreatedBy   string
	PackVersion string
	CodeVersion string
	CommandID   string
}

type LedgerRecord struct {
	Caller      string
	CommandID   string
	Fingerprint string
	TicketID    string
}

type AuditOutcome string

const (
	AuditExecuted     AuditOutcome = "EXECUTED"
	AuditReplayed     AuditOutcome = "REPLAYED"
	AuditRefused      AuditOutcome = "REFUSED"
	AuditVerifyFailed AuditOutcome = "VERIFY_FAILED"
)

type Audit struct {
	Outcome      AuditOutcome
	ReasonCode   ReasonCode
	ReasonDetail string
	Caller       Caller
	CommandID    string
	Action       string
	SubjectKey   string
	Metric       string
	Day          string
	TicketID     string
	Fingerprint  string
	PackVersion  string
	CodeVersion  string
	TraceID      string
}

type WriteUnit struct {
	Ticket TicketRecord
	Ledger LedgerRecord
	Audit  Audit
}

type Stored struct {
	Tickets  []TicketRecord
	Ledger   []LedgerRecord
	Executed []Audit
}

type TicketRef struct{ ID, Status string }

var (
	ErrBeforeCommit = errors.New("lỗi trước khi gửi COMMIT, chắc chắn chưa ghi")

	ErrCommitUnknown = errors.New("lỗi từ lúc gửi COMMIT, không biết kết quả")

	ErrUniqueViolation = errors.New("vi phạm khoá duy nhất")
)

type Store interface {
	FindLedger(ctx context.Context, caller, commandID string) (LedgerRecord, bool, error)

	FindOpenTicket(ctx context.Context, subjectKey, metric, day string) (TicketRef, bool, error)

	WriteTicket(ctx context.Context, u WriteUnit) error

	ReadBack(ctx context.Context, caller, commandID, ticketID string) (Stored, error)

	WriteAudit(ctx context.Context, a Audit) error
}

type Deps struct {
	Tenant    string
	Location  *time.Location
	Tool      Tool
	Policy    policy.Policy
	Catalog   *sourceoftruth.Catalog
	Facts     sourceoftruth.Store
	Directory entityresolution.Directory
	Store     Store

	PackVersion string
	CodeVersion string

	Now   func() time.Time
	NewID func() string
}

type Pipeline struct{ d Deps }
