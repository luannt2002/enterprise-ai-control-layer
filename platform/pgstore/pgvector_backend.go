package pgstore

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type VectorHit struct {
	TextHash string
	Score    float64
}

type PgVectorBackend struct {
	Table string
}

func (b PgVectorBackend) tableName() string {
	if strings.TrimSpace(b.Table) != "" {
		return b.Table
	}
	return "document_vectors_pgv"
}

func FormatVectorLiteral(vec []float32) string {
	if len(vec) == 0 {
		return "[]"
	}
	var sb strings.Builder
	sb.Grow(len(vec) * 10)
	sb.WriteByte('[')
	for i, v := range vec {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(strconv.FormatFloat(float64(v), 'g', -1, 32))
	}
	sb.WriteByte(']')
	return sb.String()
}

func ParseVectorLiteral(raw string) ([]float32, error) {
	s := strings.TrimSpace(raw)
	if len(s) < 2 || s[0] != '[' || s[len(s)-1] != ']' {
		return nil, fmt.Errorf("pgvector: invalid literal %q", raw)
	}
	inner := strings.TrimSpace(s[1 : len(s)-1])
	if inner == "" {
		return nil, nil
	}
	parts := strings.Split(inner, ",")
	out := make([]float32, len(parts))
	for i, p := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 32)
		if err != nil {
			return nil, fmt.Errorf("pgvector: element %d: %w", i, err)
		}
		out[i] = float32(v)
	}
	return out, nil
}

func (b PgVectorBackend) Load(ctx context.Context, tx pgx.Tx, space string) (map[string][]float32, []string, error) {
	q := fmt.Sprintf("SELECT text_hash, vec::text, xmin::text FROM %s WHERE space = $1", b.tableName())
	rows, err := tx.Query(ctx, q, space)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	out := map[string][]float32{}
	var xmins []string
	for rows.Next() {
		var h, rawVec, x string
		if err := rows.Scan(&h, &rawVec, &x); err != nil {
			return nil, nil, err
		}
		v, err := ParseVectorLiteral(rawVec)
		if err != nil {
			return nil, nil, err
		}
		out[h] = v
		xmins = append(xmins, x)
	}
	return out, xmins, rows.Err()
}

func (b PgVectorBackend) Upsert(ctx context.Context, tx pgx.Tx, tenant contracts.TenantID, space string, records []VectorRecord) error {
	q := fmt.Sprintf("INSERT INTO %s (tenant_id, space, text_hash, vec) VALUES ($1, $2, $3, $4::vector) ON CONFLICT DO NOTHING", b.tableName())
	batch := &pgx.Batch{}
	for _, r := range records {
		batch.Queue(q, string(tenant), space, r.TextHash, FormatVectorLiteral(r.Vector))
	}
	return tx.SendBatch(ctx, batch).Close()
}

func (b PgVectorBackend) PruneUnused(ctx context.Context, tx pgx.Tx, tenant contracts.TenantID, space string, keepHashes []string) (int, error) {
	q := fmt.Sprintf("DELETE FROM %s WHERE space = $1 AND NOT (text_hash = ANY($2)) AND tenant_id = $3", b.tableName())
	tag, err := tx.Exec(ctx, q, space, keepHashes, string(tenant))
	return int(tag.RowsAffected()), err
}

func (b PgVectorBackend) PruneOtherSpaces(ctx context.Context, tx pgx.Tx, tenant contracts.TenantID, keepSpace string) (int, error) {
	q := fmt.Sprintf("DELETE FROM %s WHERE tenant_id = $1 AND space <> $2", b.tableName())
	tag, err := tx.Exec(ctx, q, string(tenant), keepSpace)
	return int(tag.RowsAffected()), err
}

func (b PgVectorBackend) SearchTopK(ctx context.Context, tx pgx.Tx, space string, queryVec []float32, limit int) ([]VectorHit, error) {
	if limit <= 0 {
		limit = 10
	}
	q := fmt.Sprintf("SELECT text_hash, 1 - (vec <=> $2::vector) AS score FROM %s WHERE space = $1 ORDER BY vec <=> $2::vector LIMIT $3", b.tableName())
	rows, err := tx.Query(ctx, q, space, FormatVectorLiteral(queryVec), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var hits []VectorHit
	for rows.Next() {
		var h VectorHit
		if err := rows.Scan(&h.TextHash, &h.Score); err != nil {
			return nil, err
		}
		hits = append(hits, h)
	}
	return hits, rows.Err()
}
