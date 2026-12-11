package pgstore

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type VectorRecord struct {
	TextHash string
	Vector   []float32
}

type VectorBackend interface {
	ExistingHashes(ctx context.Context, tx pgx.Tx, space string) (map[string]bool, error)
	Load(ctx context.Context, tx pgx.Tx, space string) (map[string][]float32, []string, error)
	Upsert(ctx context.Context, tx pgx.Tx, tenant contracts.TenantID, space string, records []VectorRecord) error
	PruneUnused(ctx context.Context, tx pgx.Tx, tenant contracts.TenantID, space string, keepHashes []string) (int, error)
	PruneOtherSpaces(ctx context.Context, tx pgx.Tx, tenant contracts.TenantID, keepSpace string) (int, error)
}

type ArrayVectorBackend struct{}

func (ArrayVectorBackend) ExistingHashes(ctx context.Context, tx pgx.Tx, space string) (map[string]bool, error) {
	rows, err := tx.Query(ctx, "SELECT text_hash FROM document_vectors WHERE space = $1", space)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	have := map[string]bool{}
	for rows.Next() {
		var h string
		if err := rows.Scan(&h); err != nil {
			return nil, err
		}
		have[h] = true
	}
	return have, rows.Err()
}

func (ArrayVectorBackend) Load(ctx context.Context, tx pgx.Tx, space string) (map[string][]float32, []string, error) {
	rows, err := tx.Query(ctx, "SELECT text_hash, vec, xmin::text FROM document_vectors WHERE space = $1", space)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	out := map[string][]float32{}
	var xmins []string
	for rows.Next() {
		var h, x string
		var v []float32
		if err := rows.Scan(&h, &v, &x); err != nil {
			return nil, nil, err
		}
		out[h] = v
		xmins = append(xmins, x)
	}
	return out, xmins, rows.Err()
}

func (ArrayVectorBackend) Upsert(ctx context.Context, tx pgx.Tx, tenant contracts.TenantID, space string, records []VectorRecord) error {
	b := &pgx.Batch{}
	for _, r := range records {
		b.Queue(`INSERT INTO document_vectors (tenant_id, space, text_hash, vec) VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
			string(tenant), space, r.TextHash, r.Vector)
	}
	return tx.SendBatch(ctx, b).Close()
}

func (ArrayVectorBackend) PruneUnused(ctx context.Context, tx pgx.Tx, tenant contracts.TenantID, space string, keepHashes []string) (int, error) {
	tag, err := tx.Exec(ctx, "DELETE FROM document_vectors WHERE space = $1 AND NOT (text_hash = ANY($2)) AND tenant_id = $3", space, keepHashes, string(tenant))
	return int(tag.RowsAffected()), err
}

func (ArrayVectorBackend) PruneOtherSpaces(ctx context.Context, tx pgx.Tx, tenant contracts.TenantID, keepSpace string) (int, error) {
	tag, err := tx.Exec(ctx, "DELETE FROM document_vectors WHERE tenant_id = $1 AND space <> $2", string(tenant), keepSpace)
	return int(tag.RowsAffected()), err
}

func (s *Store) vectors() VectorBackend {
	if s.VectorBackend != nil {
		return s.VectorBackend
	}
	return ArrayVectorBackend{}
}
