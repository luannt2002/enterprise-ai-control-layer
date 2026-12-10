package pgstore

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func (s *Store) BeginTenantTx(ctx context.Context) (pgx.Tx, error) {
	tenant, err := tenantOf(ctx)
	if err != nil {
		return nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, contracts.Label(contracts.Infra("postgres"), err)
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('eais.tenant_id', $1, true)", string(tenant)); err != nil {
		_ = tx.Rollback(ctx)
		return nil, contracts.Label(contracts.Infra("postgres"), err)
	}
	return tx, nil
}
