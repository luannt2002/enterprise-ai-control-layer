package reports

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"time"
)

type TxBeginner interface {
	BeginTenantTx(ctx context.Context) (pgx.Tx, error)
}

type PG struct {
	db  TxBeginner
	opt Options

	afterSlotRead func()
	hook          func(ctx context.Context, tx pgx.Tx, op string) error
}

func NewPG(db TxBeginner, opt Options) *PG { return &PG{db: db, opt: opt} }

var _ Store = (*PG)(nil)

const recordCols = `unit_key, channel, source_type, sender_id, sent_at, COALESCE(to_char(occurred_on, 'YYYY-MM-DD'), ''), entity, metric, value_number, value_unit, approx, kind,
	corrects, raw, attachments::text, note, disposition, reason, detail, recipient, duplicate_of, superseded_by, version, decided_by, decided_at, decision, reviewed_pairs,
	pack_version, trace_id, fingerprint, content_sha256`

const (
	sqlInsertRecord = `INSERT INTO report_records (tenant_id, unit_key, channel, source_type, sender_id, sent_at, occurred_on, entity, metric, value_number, value_unit, approx, kind,
			corrects, raw, attachments, note, disposition, reason, detail, recipient, duplicate_of, superseded_by, version, decided_by, decided_at, decision, reviewed_pairs,
			pack_version, trace_id, fingerprint, content_sha256)
		VALUES (current_setting('eais.tenant_id'), $1, $2, $3, $4, $5, NULLIF($6::text, '')::date, $7, $8, $9, $10, $11, $12, $13, $14, $15::jsonb, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25,
			$26, $27, $28, $29, $30, $31)
		ON CONFLICT (tenant_id, unit_key) DO NOTHING`

	sqlUpdateRecord = `UPDATE report_records SET channel = $2, source_type = $3, sender_id = $4, sent_at = $5, occurred_on = NULLIF($6::text, '')::date, entity = $7, metric = $8,
			value_number = $9, value_unit = $10, approx = $11, kind = $12, corrects = $13, raw = $14, attachments = $15::jsonb, note = $16, disposition = $17, reason = $18, detail = $19,
			recipient = $20, duplicate_of = $21, superseded_by = $22, version = $23, decided_by = $24, decided_at = $25, decision = $26, reviewed_pairs = $27, pack_version = $28,
			trace_id = $29, fingerprint = $30, content_sha256 = $31
		WHERE unit_key = $1`

	sqlInsertVersion = `INSERT INTO report_versions (tenant_id, unit_key, version, content_sha256, fingerprint, raw, snapshot)
		VALUES (current_setting('eais.tenant_id'), $1, $2, $3, $4, $5, $6::jsonb)`

	sqlInsertHistory = `INSERT INTO report_history (tenant_id, unit_key, seq, at, actor, event, from_disposition, to_disposition, reason, detail, version, duplicate_of, decision, pack_version)
		VALUES (current_setting('eais.tenant_id'), $1, (SELECT coalesce(max(seq), 0) + 1 FROM report_history WHERE unit_key = $1), $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`

	sqlInsertLedger = `INSERT INTO delivery_ledger (tenant_id, batch_id, ordinal, unit_key, outcome, reason, detail, record_ref, pack_version, trace_id, recorded_at)
		VALUES (current_setting('eais.tenant_id'), $1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
)

func classifyPG(err error) error {
	if err == nil {
		return nil
	}
	var rl *relockError
	if errors.As(err, &rl) || errors.Is(err, errKeyRace) || contracts.FaultOf(err) != "" {
		return err
	}
	var pe *pgconn.PgError
	if !errors.As(err, &pe) {
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, pgx.ErrTxCommitRollback) {
			return contracts.Label(contracts.FaultCode, err)
		}
		return contracts.Label(contracts.Infra("postgres"), err)
	}
	class := pe.Code
	if len(class) >= 2 {
		class = class[:2]
	}
	switch {
	case class == "08" || class == "40" || class == "53" || class == "57" || class == "58" || pe.Code == "55P03" || pe.Code == "25006" || pe.Code == "25P03" || pe.Code == "25P04":
		return contracts.Label(contracts.Infra("postgres"), err)
	case class == "22" || class == "23":
		return contracts.Label(contracts.FaultData, err)
	default:
		return contracts.Label(contracts.FaultCode, err)
	}
}

func (s *PG) run(ctx context.Context, fn func(c *opctx) error) error {
	tenant, err := tenantFrom(ctx)
	if err != nil {
		return err
	}
	return retryOp(func(want []lockRef) error {
		tx, err := s.db.BeginTenantTx(ctx)
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
		c := newOpctx(tenant, s.opt, &pgTx{ctx: ctx, tx: tx, tenant: tenant, s: s})
		c.afterSlotRead = s.afterSlotRead
		err = c.ensureLocks(want)
		if err == nil {
			err = fn(c)
		}
		commit, err := c.close(err)
		if commit {
			if cerr := tx.Commit(ctx); cerr != nil {
				return classifyPG(cerr)
			}
		}
		return classifyPG(err)
	})
}

func (s *PG) read(ctx context.Context, fn func(x *pgTx) error) error {
	tenant, err := tenantFrom(ctx)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTenantTx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	return classifyPG(fn(&pgTx{ctx: ctx, tx: tx, tenant: tenant, s: s}))
}

func (s *PG) Deliver(ctx context.Context, batchID string, ordinal int, it Item) (DeliveryEntry, error) {
	var out DeliveryEntry
	err := s.run(ctx, func(c *opctx) error {
		e, err := c.deliver(batchID, ordinal, it)
		out = e
		return err
	})
	return out, err
}

func (s *PG) DeliverBatch(ctx context.Context, items []Item) (Receipt, error) {
	return deliverBatch(ctx, s, items)
}

func (s *PG) Decide(ctx context.Context, cmd Command) (Record, error) {
	var out Record
	err := s.run(ctx, func(c *opctx) error {
		r, err := c.decide(cmd)
		out = r
		return err
	})
	return out, err
}

func (s *PG) Retract(ctx context.Context, key, actor, why string) error {
	return s.run(ctx, func(c *opctx) error { return c.retract(key, actor, why) })
}

func (s *PG) Amend(ctx context.Context, key string, it Item, actor, why string) error {
	return s.run(ctx, func(c *opctx) error { return c.amend(key, it, actor, why) })
}

func (s *PG) Record(ctx context.Context, key string) (Record, bool, error) {
	var out Record
	var ok bool
	err := s.read(ctx, func(x *pgTx) error {
		r, err := x.getRecord(key)
		if r != nil {
			out, ok = *r, true
		}
		return err
	})
	return out, ok, err
}

func (s *PG) Records(ctx context.Context) ([]Record, error) {
	var out []Record
	err := s.read(ctx, func(x *pgTx) error {
		rows, err := x.tx.Query(x.ctx, `SELECT `+recordCols+` FROM report_records ORDER BY unit_key COLLATE "C"`)
		if err != nil {
			return err
		}
		rs, err := x.scanRecords(rows)
		for _, r := range rs {
			out = append(out, *r)
		}
		return err
	})
	sortRecords(out)
	return out, err
}

func (s *PG) Ledger(ctx context.Context, batchID string) ([]DeliveryEntry, error) {
	var out []DeliveryEntry
	err := s.read(ctx, func(x *pgTx) error {
		rows, err := x.tx.Query(x.ctx, `SELECT batch_id, ordinal, unit_key, outcome, reason, detail, record_ref, pack_version, trace_id, recorded_at
			FROM delivery_ledger WHERE ($1 = '' OR batch_id = $1) ORDER BY batch_id COLLATE "C", ordinal`, batchID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			e := DeliveryEntry{Tenant: x.tenant}
			var outcome, reason string
			var ord int32
			var at time.Time
			if err := rows.Scan(&e.BatchID, &ord, &e.Key, &outcome, &reason, &e.Detail, &e.RecordRef, &e.PackVersion, &e.TraceID, &at); err != nil {
				return err
			}
			e.Ordinal, e.Outcome, e.Reason, e.RecordedAt = int(ord), Outcome(outcome), Reason(reason), at.UTC()
			out = append(out, e)
		}
		return rows.Err()
	})
	sortLedger(out)
	return out, err
}

func (s *PG) History(ctx context.Context, key string) ([]HistoryEntry, error) {
	var out []HistoryEntry
	err := s.read(ctx, func(x *pgTx) error {
		rows, err := x.tx.Query(x.ctx, `SELECT unit_key, seq, at, actor, event, from_disposition, to_disposition, reason, detail, version, duplicate_of, decision, pack_version
			FROM report_history WHERE unit_key = $1 ORDER BY seq`, key)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			h := HistoryEntry{Tenant: x.tenant}
			var seq, ver int32
			var at time.Time
			var from, to, reason, dec string
			if err := rows.Scan(&h.Key, &seq, &at, &h.Actor, &h.Event, &from, &to, &reason, &h.Detail, &ver, &h.DuplicateOf, &dec, &h.PackVersion); err != nil {
				return err
			}
			h.Seq, h.At, h.From, h.To, h.Reason, h.Version, h.Decision = int(seq), at.UTC(), Disposition(from), Disposition(to), Reason(reason), int(ver), Decision(dec)
			out = append(out, h)
		}
		return rows.Err()
	})
	return out, err
}
