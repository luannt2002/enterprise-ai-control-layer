package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type TxBeginner interface {
	BeginTenantTx(ctx context.Context) (pgx.Tx, error)
}

type PGStore struct {
	db TxBeginner

	beforeAuditInsert func() error
}

func NewPGStore(db TxBeginner) *PGStore { return &PGStore{db: db} }

var _ Store = (*PGStore)(nil)

const (
	sqlFindLedger = `SELECT caller_id, command_id, fingerprint, ticket_id FROM commands WHERE caller_id = $1 AND command_id = $2`

	sqlFindOpenTicket = `SELECT id, status FROM discrepancy_tickets
		WHERE subject_key = $1 AND metric = $2 AND day = $3::date AND status = 'OPEN'`

	sqlInsertTicket = `INSERT INTO discrepancy_tickets (tenant_id, id, status, entity_id, subject_key, metric, day,
			left_metric, left_value, left_unit, right_metric, right_value, right_unit, diff, approx, formula, evidence,
			created_by, pack_version, code_version, command_id)
		VALUES (current_setting('eais.tenant_id'), $1, $2, $3, $4, $5, $6::date,
			$7, $8::numeric, $9, $10, $11::numeric, $12, $13::numeric, $14, $15, $16::jsonb,
			$17, $18, $19, $20)`

	sqlInsertLedger = `INSERT INTO commands (tenant_id, caller_id, command_id, fingerprint, ticket_id)
		VALUES (current_setting('eais.tenant_id'), $1, $2, $3, $4)`

	sqlInsertAudit = `INSERT INTO audit_log (tenant_id, outcome, reason_code, reason_detail, caller_id, caller_roles, entity_scope,
			command_id, action, subject_key, metric, day, ticket_id, fingerprint, pack_version, code_version, trace_id)
		VALUES (current_setting('eais.tenant_id'), $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::date, $12, $13, $14, $15, $16)`

	sqlReadTicket = `SELECT id, status, entity_id, subject_key, metric, to_char(day, 'YYYY-MM-DD'),
			left_metric, left_value::text, left_unit, right_metric, right_value::text, right_unit, diff::text, approx, formula,
			evidence::text, created_by, pack_version, code_version, command_id
		FROM discrepancy_tickets WHERE id = $1`

	sqlReadExecuted = `SELECT outcome, reason_code, caller_id, caller_roles, entity_scope, command_id, action,
			subject_key, metric, to_char(day, 'YYYY-MM-DD'), ticket_id, fingerprint, pack_version, code_version, trace_id
		FROM audit_log WHERE outcome = 'EXECUTED' AND caller_id = $1 AND command_id = $2 ORDER BY id`
)

type evidenceRow struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	SourceType string `json:"source_type"`
	SourceRef  string `json:"source_ref"`
	Value      string `json:"value"`
	Unit       string `json:"unit"`
	Day        string `json:"day"`
	Authority  int    `json:"authority"`
}

func requireTenant(ctx context.Context) error {
	if _, ok := contracts.TenantFrom(ctx); !ok {
		return contracts.Errorf(contracts.FaultPolicy, "truy vấn không mang tenant trong ngữ cảnh")
	}
	return nil
}

func (s *PGStore) read(ctx context.Context, fn func(tx pgx.Tx) error) error {
	if err := requireTenant(ctx); err != nil {
		return err
	}
	tx, err := s.db.BeginTenantTx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	return fn(tx)
}

func (s *PGStore) FindLedger(ctx context.Context, caller, commandID string) (LedgerRecord, bool, error) {
	var out LedgerRecord
	found := false
	err := s.read(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, sqlFindLedger, caller, commandID).Scan(&out.Caller, &out.CommandID, &out.Fingerprint, &out.TicketID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		found = err == nil
		return err
	})
	if err != nil || !found {
		return LedgerRecord{}, false, err
	}
	return out, true, nil
}

func (s *PGStore) FindOpenTicket(ctx context.Context, subjectKey, metric, day string) (TicketRef, bool, error) {
	var out TicketRef
	found := false
	err := s.read(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, sqlFindOpenTicket, subjectKey, metric, day).Scan(&out.ID, &out.Status)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		found = err == nil
		return err
	})
	if err != nil || !found {
		return TicketRef{}, false, err
	}
	return out, true, nil
}

func (s *PGStore) WriteTicket(ctx context.Context, u WriteUnit) error {
	if err := requireTenant(ctx); err != nil {
		return fmt.Errorf("%w: %w", ErrBeforeCommit, err)
	}
	tx, err := s.db.BeginTenantTx(ctx)
	if err != nil {
		return fmt.Errorf("%w: mở giao dịch: %w", ErrBeforeCommit, err)
	}
	sent := false
	defer func() {
		if !sent {
			_ = tx.Rollback(ctx)
		}
	}()
	if err := s.insertUnit(ctx, tx, u); err != nil {
		return classifyStatement(err)
	}
	sent = true
	return classifyCommit(tx.Commit(ctx))
}

func (s *PGStore) insertUnit(ctx context.Context, tx pgx.Tx, u WriteUnit) error {
	t := u.Ticket
	ev := make([]evidenceRow, 0, len(t.Evidence))
	for _, e := range t.Evidence {
		ev = append(ev, evidenceRow{ID: e.ID, Kind: e.Kind, SourceType: e.SourceType, SourceRef: e.SourceRef, Value: e.Value, Unit: e.Unit, Day: e.Day, Authority: e.Authority})
	}
	evJSON, err := json.Marshal(ev)
	if err != nil {
		return fmt.Errorf("mã hoá bằng chứng: %w", err)
	}
	if _, err := tx.Exec(ctx, sqlInsertTicket, t.ID, t.Status, t.EntityID, t.SubjectKey, t.Metric, t.Day,
		t.Left.Metric, t.Left.Value, t.Left.Unit, t.Right.Metric, t.Right.Value, t.Right.Unit, t.Diff, t.Approx, t.Formula, string(evJSON),
		t.CreatedBy, t.PackVersion, t.CodeVersion, t.CommandID); err != nil {
		return fmt.Errorf("INSERT phiếu: %w", err)
	}
	l := u.Ledger
	if _, err := tx.Exec(ctx, sqlInsertLedger, l.Caller, l.CommandID, l.Fingerprint, l.TicketID); err != nil {
		return fmt.Errorf("INSERT sổ lệnh: %w", err)
	}
	if hook := s.beforeAuditInsert; hook != nil {
		if err := hook(); err != nil {
			return fmt.Errorf("INSERT audit: %w", err)
		}
	}
	if err := insertAudit(ctx, tx, u.Audit); err != nil {
		return fmt.Errorf("INSERT audit: %w", err)
	}
	return nil
}

func insertAudit(ctx context.Context, tx pgx.Tx, a Audit) error {
	roles := a.Caller.Roles
	if roles == nil {
		roles = []string{}
	}
	_, err := tx.Exec(ctx, sqlInsertAudit, string(a.Outcome), string(a.ReasonCode), a.ReasonDetail, a.Caller.ID, roles, a.Caller.EntityScope,
		a.CommandID, a.Action, a.SubjectKey, a.Metric, a.Day, a.TicketID, a.Fingerprint, a.PackVersion, a.CodeVersion, a.TraceID)
	return err
}

func (s *PGStore) ReadBack(ctx context.Context, caller, commandID, ticketID string) (Stored, error) {
	var st Stored
	err := s.read(ctx, func(tx pgx.Tx) error {
		var t TicketRecord
		var ev string
		err := tx.QueryRow(ctx, sqlReadTicket, ticketID).Scan(&t.ID, &t.Status, &t.EntityID, &t.SubjectKey, &t.Metric, &t.Day,
			&t.Left.Metric, &t.Left.Value, &t.Left.Unit, &t.Right.Metric, &t.Right.Value, &t.Right.Unit, &t.Diff, &t.Approx, &t.Formula,
			&ev, &t.CreatedBy, &t.PackVersion, &t.CodeVersion, &t.CommandID)
		switch {
		case err == nil:
			var rows []evidenceRow
			if err := json.Unmarshal([]byte(ev), &rows); err != nil {
				return fmt.Errorf("giải mã bằng chứng của phiếu %s: %w", ticketID, err)
			}
			for _, r := range rows {
				t.Evidence = append(t.Evidence, EvidenceSnap{ID: r.ID, Kind: r.Kind, SourceType: r.SourceType, SourceRef: r.SourceRef, Value: r.Value, Unit: r.Unit, Day: r.Day, Authority: r.Authority})
			}
			st.Tickets = append(st.Tickets, t)
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}

		var l LedgerRecord
		switch err := tx.QueryRow(ctx, sqlFindLedger, caller, commandID).Scan(&l.Caller, &l.CommandID, &l.Fingerprint, &l.TicketID); {
		case err == nil:
			st.Ledger = append(st.Ledger, l)
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}

		rows, err := tx.Query(ctx, sqlReadExecuted, caller, commandID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var a Audit
			var outcome, code string
			if err := rows.Scan(&outcome, &code, &a.Caller.ID, &a.Caller.Roles, &a.Caller.EntityScope, &a.CommandID, &a.Action,
				&a.SubjectKey, &a.Metric, &a.Day, &a.TicketID, &a.Fingerprint, &a.PackVersion, &a.CodeVersion, &a.TraceID); err != nil {
				return err
			}
			a.Outcome, a.ReasonCode = AuditOutcome(outcome), ReasonCode(code)
			if len(a.Caller.Roles) == 0 {
				a.Caller.Roles = nil
			}
			st.Executed = append(st.Executed, a)
		}
		return rows.Err()
	})
	if err != nil {
		return Stored{}, err
	}
	return st, nil
}

func (s *PGStore) WriteAudit(ctx context.Context, a Audit) error {
	if err := requireTenant(ctx); err != nil {
		return err
	}
	if a.Outcome == AuditExecuted {
		return errors.New("audit EXECUTED chỉ được ghi trong đơn vị ghi phiếu (WriteTicket), không ghi riêng")
	}
	tx, err := s.db.BeginTenantTx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := insertAudit(ctx, tx, a); err != nil {
		return fmt.Errorf("INSERT audit: %w", err)
	}
	return tx.Commit(ctx)
}

const sqlstateUniqueViolation = "23505"

func pgError(err error) (*pgconn.PgError, bool) {
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		return pe, true
	}
	return nil, false
}

func isUniqueViolation(err error) bool {
	pe, ok := pgError(err)
	return ok && pe.Code == sqlstateUniqueViolation
}

func isStatementError(err error) bool {
	pe, ok := pgError(err)
	if !ok {
		return false
	}
	sev := pe.SeverityUnlocalized
	if sev == "" {
		sev = pe.Severity
	}
	return sev == "ERROR"
}

func classifyStatement(err error) error {
	if isUniqueViolation(err) {
		return fmt.Errorf("%w: %w", ErrUniqueViolation, err)
	}
	return fmt.Errorf("%w: %w", ErrBeforeCommit, err)
}

func classifyCommit(err error) error {
	switch {
	case err == nil:
		return nil
	case isUniqueViolation(err):
		return fmt.Errorf("%w: %w", ErrUniqueViolation, err)
	case errors.Is(err, pgx.ErrTxCommitRollback), isStatementError(err), notSentYet(err):
		return fmt.Errorf("%w: %w", ErrBeforeCommit, err)
	}
	return fmt.Errorf("%w: %w", ErrCommitUnknown, err)
}

func notSentYet(err error) bool {
	return pgconn.SafeToRetry(err) && !errors.Is(err, pgconn.ErrConnClosed)
}
