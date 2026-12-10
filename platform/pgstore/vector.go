package pgstore

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

func (s *Store) EmbedKnowledge(ctx context.Context, tenant contracts.TenantID) (added, removed int, err error) {
	if s.Semantic == nil || s.Semantic.Embedder == nil {
		return 0, 0, contracts.Errorf(contracts.FaultCode, "chưa cấu hình embedding (Store.Semantic)")
	}
	space := s.Semantic.Embedder.Name()
	ix, err := s.knowledgeIndex(ctx, tenant)
	if err != nil {
		return 0, 0, err
	}
	have := map[string]bool{}
	if err := s.inTenant(ctx, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, "SELECT text_hash FROM document_vectors WHERE space = $1", space)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var h string
			if err := rows.Scan(&h); err != nil {
				return err
			}
			have[h] = true
		}
		return rows.Err()
	}); err != nil {
		return 0, 0, err
	}
	var todo []string
	for _, t := range ix.EmbedTexts() {
		if !have[rag.EmbedKey(t)] {
			todo = append(todo, t)
		}
	}

	for i := 0; i < len(todo); i += embedPart {
		part := todo[i:min(i+embedPart, len(todo))]
		vecs, err := s.Semantic.Embedder.Embed(ctx, part, false)
		if err != nil {
			return added, 0, err
		}
		if len(vecs) != len(part) {
			return added, 0, contracts.Errorf(contracts.FaultCode, fmt.Sprintf("embedder trả %d vector cho %d chữ", len(vecs), len(part)))
		}
		if err := s.inTenant(ctx, tenant, func(tx pgx.Tx) error {
			recs := make([]VectorRecord, len(part))
			for j, t := range part {
				recs[j] = VectorRecord{TextHash: rag.EmbedKey(t), Vector: vecs[j]}
			}
			return s.vectors().Upsert(ctx, tx, tenant, space, recs)
		}); err != nil {
			return added, 0, err
		}
		added += len(part)
	}
	err = s.inTenant(ctx, tenant, func(tx pgx.Tx) error {

		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", loadLockKey(tenant)); err != nil {
			return err
		}
		docs, err := readDocuments(ctx, tx, tenant, nil)
		if err != nil {
			return err
		}
		keep := []string{}
		for _, t := range rag.NewMemoryIndex(string(tenant), docs).EmbedTexts() {
			keep = append(keep, rag.EmbedKey(t))
		}

		removed, err = s.vectors().PruneUnused(ctx, tx, tenant, space, keep)
		return err
	})
	if err != nil {
		return added, 0, err
	}
	return added, removed, nil
}

var embedPart = 200

func (s *Store) PruneVectorSpaces(ctx context.Context, tenant contracts.TenantID, keep string) (int, error) {
	if keep == "" {
		return 0, contracts.Errorf(contracts.FaultInput, "dọn vector cần không gian giữ lại (Embedder.Name() hiện tại)")
	}
	var n int
	err := s.inTenant(ctx, tenant, func(tx pgx.Tx) error {
		var err error
		n, err = s.vectors().PruneOtherSpaces(ctx, tx, tenant, keep)
		return err
	})
	return n, err
}
