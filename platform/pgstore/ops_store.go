package pgstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/core/tenant/overlay"
	"github.com/luannt2002/enterprise-ai-control-layer/execution/quota"
)

type IngestJobRecord struct {
	TenantID  contracts.TenantID `json:"tenant_id"`
	JobID     string             `json:"job_id"`
	Filename  string             `json:"filename"`
	Status    string             `json:"status"`
	ErrorMsg  string             `json:"error_msg,omitempty"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
}

func runTenantTx(ctx context.Context, s *Store, tenantID contracts.TenantID, fn func(pgx.Tx) error) error {
	tx, err := s.BeginTenantTx(contracts.WithTenant(ctx, tenantID))
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) SaveIngestJob(ctx context.Context, rec IngestJobRecord) error {
	if s == nil || s.pool == nil {
		return fmt.Errorf("pgstore: store is not initialized")
	}
	if rec.TenantID == "" || strings.TrimSpace(rec.JobID) == "" {
		return fmt.Errorf("pgstore: tenant_id and job_id are required")
	}
	return runTenantTx(ctx, s, rec.TenantID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO eais_ingest_jobs (tenant_id, job_id, filename, status, error_msg, updated_at)
			VALUES ($1, $2, $3, $4, $5, now())
			ON CONFLICT (tenant_id, job_id)
			DO UPDATE SET status = EXCLUDED.status, error_msg = EXCLUDED.error_msg, updated_at = now()`,
			string(rec.TenantID), rec.JobID, rec.Filename, rec.Status, rec.ErrorMsg,
		)
		return err
	})
}

func (s *Store) GetIngestJob(ctx context.Context, tenantID contracts.TenantID, jobID string) (IngestJobRecord, bool, error) {
	if s == nil || s.pool == nil {
		return IngestJobRecord{}, false, fmt.Errorf("pgstore: store is not initialized")
	}
	if tenantID == "" || strings.TrimSpace(jobID) == "" {
		return IngestJobRecord{}, false, fmt.Errorf("pgstore: tenant_id and job_id are required")
	}
	var out IngestJobRecord
	var found bool
	err := runTenantTx(ctx, s, tenantID, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx, `
			SELECT tenant_id, job_id, filename, status, error_msg, created_at, updated_at
			FROM eais_ingest_jobs
			WHERE tenant_id = $1 AND job_id = $2`,
			string(tenantID), jobID,
		)
		var tid string
		if err := row.Scan(&tid, &out.JobID, &out.Filename, &out.Status, &out.ErrorMsg, &out.CreatedAt, &out.UpdatedAt); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}
		out.TenantID = contracts.TenantID(tid)
		found = true
		return nil
	})
	return out, found, err
}

func (s *Store) ConsumeQuota(ctx context.Context, tenantID contracts.TenantID, period string, amount int64, cfg quota.QuotaConfig) (quota.ConsumeDecision, error) {
	if s == nil || s.pool == nil {
		return quota.ConsumeDecision{}, fmt.Errorf("pgstore: store is not initialized")
	}
	if tenantID == "" || strings.TrimSpace(period) == "" {
		return quota.ConsumeDecision{}, fmt.Errorf("pgstore: tenant_id and period are required")
	}
	if amount <= 0 {
		return quota.ConsumeDecision{Allowed: true, Quota: cfg.MonthlyQuota}, nil
	}
	var dec quota.ConsumeDecision
	err := runTenantTx(ctx, s, tenantID, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO eais_quota_usage (tenant_id, period, used, updated_at)
			VALUES ($1, $2, 0, now())
			ON CONFLICT (tenant_id, period) DO NOTHING`,
			string(tenantID), period); err != nil {
			return err
		}
		var prevUsed int64
		err := tx.QueryRow(ctx, `
			SELECT used FROM eais_quota_usage
			WHERE tenant_id = $1 AND period = $2
			FOR UPDATE`, string(tenantID), period).Scan(&prevUsed)
		if err != nil {
			return err
		}
		nextUsed := prevUsed + amount
		if cfg.MonthlyQuota <= 0 || nextUsed <= cfg.MonthlyQuota {
			_, err = tx.Exec(ctx, `
				INSERT INTO eais_quota_usage (tenant_id, period, used, updated_at)
				VALUES ($1, $2, $3, now())
				ON CONFLICT (tenant_id, period)
				DO UPDATE SET used = $3, updated_at = now()`,
				string(tenantID), period, nextUsed)
			if err != nil {
				return err
			}
			dec = quota.ConsumeDecision{Allowed: true, Used: nextUsed, Quota: cfg.MonthlyQuota}
			return nil
		}
		if cfg.OveragePrice <= 0 {
			_, err = tx.Exec(ctx, `
				INSERT INTO eais_quota_usage (tenant_id, period, used, blocked, updated_at)
				VALUES ($1, $2, $3, 1, now())
				ON CONFLICT (tenant_id, period)
				DO UPDATE SET blocked = eais_quota_usage.blocked + 1, updated_at = now()`,
				string(tenantID), period, prevUsed)
			dec = quota.ConsumeDecision{Allowed: false, Used: prevUsed, Quota: cfg.MonthlyQuota}
			return err
		}
		overageUnits := nextUsed - max(prevUsed, cfg.MonthlyQuota)
		cost := overageUnits * cfg.OveragePrice
		var remaining int64
		err = tx.QueryRow(ctx, `
			UPDATE eais_tenant_wallets
			SET balance = balance - $2, updated_at = now()
			WHERE tenant_id = $1 AND balance >= $2
			RETURNING balance`, string(tenantID), cost).Scan(&remaining)
		if errors.Is(err, pgx.ErrNoRows) {
			_, err = tx.Exec(ctx, `
				INSERT INTO eais_quota_usage (tenant_id, period, used, blocked, updated_at)
				VALUES ($1, $2, $3, 1, now())
				ON CONFLICT (tenant_id, period)
				DO UPDATE SET blocked = eais_quota_usage.blocked + 1, updated_at = now()`,
				string(tenantID), period, prevUsed)
			dec = quota.ConsumeDecision{Allowed: false, Used: prevUsed, Quota: cfg.MonthlyQuota}
			return err
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO eais_quota_usage (tenant_id, period, used, updated_at)
			VALUES ($1, $2, $3, now())
			ON CONFLICT (tenant_id, period)
			DO UPDATE SET used = $3, updated_at = now()`,
			string(tenantID), period, nextUsed)
		if err != nil {
			return err
		}
		dec = quota.ConsumeDecision{
			Allowed:        true,
			Used:           nextUsed,
			Quota:          cfg.MonthlyQuota,
			OverageCharged: cost,
			RemainingWall:  remaining,
		}
		return nil
	})
	return dec, err
}

func (s *Store) SaveConfigDraft(ctx context.Context, tenantID contracts.TenantID, baseVersion int, bundle overlay.ConfigBundle) error {
	if s == nil || s.pool == nil {
		return fmt.Errorf("pgstore: store is not initialized")
	}
	if tenantID == "" {
		return fmt.Errorf("pgstore: tenant_id is required")
	}
	raw, err := json.Marshal(bundle)
	if err != nil {
		return err
	}
	return runTenantTx(ctx, s, tenantID, func(tx pgx.Tx) error {
		var cur int
		if err := tx.QueryRow(ctx, `SELECT COALESCE(MAX(version), 0) FROM eais_config_versions WHERE tenant_id = $1`, string(tenantID)).Scan(&cur); err != nil {
			return err
		}
		if baseVersion != cur {
			return overlay.ErrVersionConflict
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO eais_config_drafts (tenant_id, base_version, bundle, updated_at)
			VALUES ($1, $2, $3::jsonb, now())
			ON CONFLICT (tenant_id)
			DO UPDATE SET base_version = EXCLUDED.base_version, bundle = EXCLUDED.bundle, updated_at = now()`,
			string(tenantID), baseVersion, string(raw))
		return err
	})
}

func (s *Store) PublishConfigDraft(ctx context.Context, tenantID contracts.TenantID, expectedBase int) (overlay.VersionSnapshot, error) {
	if s == nil || s.pool == nil {
		return overlay.VersionSnapshot{}, fmt.Errorf("pgstore: store is not initialized")
	}
	if tenantID == "" {
		return overlay.VersionSnapshot{}, fmt.Errorf("pgstore: tenant_id is required")
	}
	var snap overlay.VersionSnapshot
	err := runTenantTx(ctx, s, tenantID, func(tx pgx.Tx) error {
		var draftBase int
		var raw []byte
		err := tx.QueryRow(ctx, `SELECT base_version, bundle FROM eais_config_drafts WHERE tenant_id = $1 FOR UPDATE`, string(tenantID)).Scan(&draftBase, &raw)
		if errors.Is(err, pgx.ErrNoRows) {
			return overlay.ErrNoDraft
		}
		if err != nil {
			return err
		}
		var cur int
		if err := tx.QueryRow(ctx, `SELECT COALESCE(MAX(version), 0) FROM eais_config_versions WHERE tenant_id = $1`, string(tenantID)).Scan(&cur); err != nil {
			return err
		}
		if expectedBase != cur || draftBase != cur {
			return overlay.ErrVersionConflict
		}
		nextVer := cur + 1
		var createdAt time.Time
		if err := tx.QueryRow(ctx, `
			INSERT INTO eais_config_versions (tenant_id, version, source, bundle)
			VALUES ($1, $2, 'publish', $3::jsonb)
			RETURNING created_at`,
			string(tenantID), nextVer, string(raw)).Scan(&createdAt); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM eais_config_drafts WHERE tenant_id = $1`, string(tenantID)); err != nil {
			return err
		}
		var b overlay.ConfigBundle
		if err := json.Unmarshal(raw, &b); err != nil {
			return err
		}
		snap = overlay.VersionSnapshot{Version: nextVer, Bundle: b, Source: "publish", CreatedAt: createdAt}
		return nil
	})
	return snap, err
}

func (s *Store) SearchVectorsTopK(ctx context.Context, tenantID contracts.TenantID, space string, queryVec []float32, k int) ([]VectorHit, error) {
	if s == nil || s.pool == nil {
		return nil, fmt.Errorf("pgstore: store is not initialized")
	}
	if tenantID == "" {
		return nil, fmt.Errorf("pgstore: tenant_id is required")
	}
	backend, ok := s.VectorBackend.(PgVectorBackend)
	if !ok {
		return nil, fmt.Errorf("pgstore: pgvector backend is not active")
	}
	var hits []VectorHit
	err := runTenantTx(ctx, s, tenantID, func(tx pgx.Tx) error {
		var err error
		hits, err = backend.SearchTopK(ctx, tx, space, queryVec, k)
		return err
	})
	return hits, err
}
