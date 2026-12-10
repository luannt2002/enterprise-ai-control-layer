package reports

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"time"
)

func (s *PG) Receipt(ctx context.Context, batchID string) (Receipt, error) {
	es, err := s.Ledger(ctx, batchID)
	return BuildReceipt(batchID, es), err
}

func (s *PG) Totals(ctx context.Context) ([]Total, error) {
	rs, err := s.Records(ctx)
	if err != nil {
		return nil, err
	}
	return totalsOf(rs), nil
}

type pgTx struct {
	ctx    context.Context
	tx     pgx.Tx
	tenant string
	s      *PG
}

func (x *pgTx) before(op string) error {
	if x.s.hook != nil {
		return x.s.hook(x.ctx, x.tx, op)
	}
	return nil
}

func (x *pgTx) lock(k int64) error {
	_, err := x.tx.Exec(x.ctx, "SELECT pg_advisory_xact_lock($1)", k)
	return err
}

func (x *pgTx) getRecord(key string) (*Record, error) {
	rows, err := x.tx.Query(x.ctx, `SELECT `+recordCols+` FROM report_records WHERE unit_key = $1`, key)
	if err != nil {
		return nil, err
	}
	rs, err := x.scanRecords(rows)
	if err != nil || len(rs) == 0 {
		return nil, err
	}
	return rs[0], nil
}

func (x *pgTx) slotRecords(entity, day string) ([]*Record, error) {
	rows, err := x.tx.Query(x.ctx, `SELECT `+recordCols+` FROM report_records WHERE entity = $1 AND occurred_on = $2::date ORDER BY unit_key COLLATE "C"`, entity, day)
	if err != nil {
		return nil, err
	}
	return x.scanRecords(rows)
}

func (x *pgTx) scanRecords(rows pgx.Rows) ([]*Record, error) {
	defer rows.Close()
	var out []*Record
	for rows.Next() {
		r := &Record{Tenant: x.tenant}
		var sentAt, decidedAt *time.Time
		var raw []byte
		var att, kind, disp, reason, dec string
		var ver int32
		var pairs []string
		if err := rows.Scan(&r.Key, &r.Channel, &r.SourceType, &r.SenderID, &sentAt, &r.OccurredOn, &r.Entity, &r.Metric, &r.Value.Number, &r.Value.Unit, &r.Approx, &kind,
			&r.Corrects, &raw, &att, &r.Note, &disp, &reason, &r.Detail, &r.Recipient, &r.DuplicateOf, &r.SupersededBy, &ver, &r.DecidedBy, &decidedAt, &dec, &pairs,
			&r.PackVersion, &r.TraceID, &r.Fingerprint, &r.ContentHash); err != nil {
			return nil, err
		}
		if sentAt != nil {
			r.SentAt = sentAt.UTC()
		}
		if decidedAt != nil {
			r.DecidedAt = decidedAt.UTC()
		}
		r.Kind, r.Disposition, r.Reason, r.Decision, r.Version, r.Raw = Kind(kind), Disposition(disp), Reason(reason), Decision(dec), int(ver), string(raw)
		if err := json.Unmarshal([]byte(att), &r.Attachments); err != nil {
			return nil, fmt.Errorf("cột attachments của %q hỏng: %w", r.Key, err)
		}
		if len(r.Attachments) == 0 {
			r.Attachments = nil
		}
		if len(pairs) > 0 {
			r.ReviewedPairs = pairs
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (x *pgTx) versionsOf(key string) ([]versionRow, error) {
	rows, err := x.tx.Query(x.ctx, `SELECT version, content_sha256, fingerprint, raw, snapshot::text FROM report_versions WHERE unit_key = $1 ORDER BY version`, key)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []versionRow
	for rows.Next() {
		v := versionRow{Key: key}
		var ver int32
		var raw []byte
		var snap string
		if err := rows.Scan(&ver, &v.ContentHash, &v.Fingerprint, &raw, &snap); err != nil {
			return nil, err
		}
		v.Version, v.Raw, v.Snapshot = int(ver), string(raw), []byte(snap)
		out = append(out, v)
	}
	return out, rows.Err()
}

func (x *pgTx) findByFingerprint(fp string) (string, error) {
	var key string
	err := x.tx.QueryRow(x.ctx, `SELECT unit_key FROM report_versions WHERE fingerprint = $1 ORDER BY unit_key COLLATE "C" LIMIT 1`, fp).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return key, err
}

func nullTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func recordArgs(r *Record) ([]any, error) {
	att := r.Attachments
	if att == nil {
		att = []Attachment{}
	}
	attJSON, err := json.Marshal(att)
	if err != nil {
		return nil, err
	}
	pairs := r.ReviewedPairs
	if pairs == nil {
		pairs = []string{}
	}
	raw := []byte(r.Raw)
	if raw == nil {
		raw = []byte{}
	}
	return []any{r.Key, r.Channel, r.SourceType, r.SenderID, nullTime(r.SentAt), r.OccurredOn, r.Entity, r.Metric, r.Value.Number, r.Value.Unit, r.Approx, string(r.Kind),
		r.Corrects, raw, string(attJSON), r.Note, string(r.Disposition), string(r.Reason), r.Detail, r.Recipient, r.DuplicateOf, r.SupersededBy, int32(r.Version), r.DecidedBy,
		nullTime(r.DecidedAt), string(r.Decision), pairs, r.PackVersion, r.TraceID, r.Fingerprint, r.ContentHash}, nil
}

func (x *pgTx) insertRecord(r *Record) error {
	if err := x.before("insertRecord"); err != nil {
		return err
	}
	args, err := recordArgs(r)
	if err != nil {
		return err
	}
	tag, err := x.tx.Exec(x.ctx, sqlInsertRecord, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errKeyRace
	}
	return nil
}

func (x *pgTx) updateRecord(r *Record) error {
	if err := x.before("updateRecord"); err != nil {
		return err
	}
	args, err := recordArgs(r)
	if err != nil {
		return err
	}
	tag, err := x.tx.Exec(x.ctx, sqlUpdateRecord, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return contracts.Errorf(contracts.FaultCode, fmt.Sprintf("cập nhật bản ghi %q: %d dòng đổi, muốn 1", r.Key, tag.RowsAffected()))
	}
	return nil
}

func (x *pgTx) insertVersion(v versionRow) error {
	if err := x.before("insertVersion"); err != nil {
		return err
	}
	raw := []byte(v.Raw)
	if raw == nil {
		raw = []byte{}
	}
	_, err := x.tx.Exec(x.ctx, sqlInsertVersion, v.Key, int32(v.Version), v.ContentHash, v.Fingerprint, raw, string(v.Snapshot))
	return err
}

func (x *pgTx) insertHistory(h HistoryEntry) error {
	if err := x.before("insertHistory"); err != nil {
		return err
	}
	_, err := x.tx.Exec(x.ctx, sqlInsertHistory, h.Key, h.At, h.Actor, h.Event, string(h.From), string(h.To), string(h.Reason), h.Detail, int32(h.Version), h.DuplicateOf, string(h.Decision), h.PackVersion)
	return err
}

func (x *pgTx) insertLedger(e DeliveryEntry) error {
	if err := x.before("insertLedger"); err != nil {
		return err
	}
	_, err := x.tx.Exec(x.ctx, sqlInsertLedger, e.BatchID, int32(e.Ordinal), e.Key, string(e.Outcome), string(e.Reason), e.Detail, e.RecordRef, e.PackVersion, e.TraceID, e.RecordedAt)
	return err
}
