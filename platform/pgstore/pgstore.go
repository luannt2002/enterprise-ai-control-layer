package pgstore

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

type Store struct {
	pool *pgxpool.Pool
	mu   sync.Mutex

	know map[contracts.TenantID]knowledgeEntry

	Semantic      *rag.Semantic
	LexicalScorer rag.LexicalScorer
	Booster       *rag.BoostEngine
	Cache         *rag.RetrievalCache
	VectorBackend VectorBackend
	tablePrefix   string
}

type knowledgeEntry struct {
	mark string
	ix   *rag.MemoryIndex
}

func Open(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, contracts.Label(contracts.Infra("postgres"), err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, contracts.Label(contracts.Infra("postgres"), err)
	}
	var role string
	var super, bypass bool
	if err := pool.QueryRow(ctx, "SELECT rolname, rolsuper, rolbypassrls FROM pg_catalog.pg_roles WHERE rolname = current_user").Scan(&role, &super, &bypass); err != nil {
		pool.Close()
		return nil, contracts.Label(contracts.Infra("postgres"), err)
	}
	if super || bypass {
		pool.Close()
		return nil, contracts.Errorf(contracts.FaultPolicy, "vai "+role+" vượt RLS (superuser hoặc BYPASSRLS): Store chỉ chạy bằng vai mà RLS chặn được (vd eais_app)")
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() { s.pool.Close() }

func tenantOf(ctx context.Context) (contracts.TenantID, error) {
	t, ok := contracts.TenantFrom(ctx)
	if !ok {
		return "", contracts.Errorf(contracts.FaultPolicy, "truy vấn không mang tenant trong ngữ cảnh")
	}
	return t, nil
}

func (s *Store) inTenant(ctx context.Context, tenant contracts.TenantID, fn func(pgx.Tx) error) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT set_config('eais.tenant_id', $1, true)", string(tenant)); err != nil {
			return err
		}
		return fn(tx)
	})
	return classifyPGError(err)
}

func (s *Store) Setting(ctx context.Context) (string, error) {
	tenant, err := tenantOf(ctx)
	if err != nil {
		return "", err
	}
	var v string
	err = s.inTenant(ctx, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, "SELECT current_setting('eais.tenant_id', true)").Scan(&v)
	})
	return v, err
}

func (s *Store) Facts(ctx context.Context, metric string, entityIDs []string, from, to time.Time) ([]sourceoftruth.Fact, error) {
	tenant, err := tenantOf(ctx)
	if err != nil {
		return nil, err
	}
	var out []sourceoftruth.Fact
	err = s.inTenant(ctx, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id, entity_id, occurred_on, value::text, unit, approx, source_type, source_ref, raw, observed_at, reported_by, coalesce(note, '')
			FROM facts
			WHERE metric = $1 AND (coalesce(cardinality($2::text[]), 0) = 0 OR entity_id = ANY($2))
			  AND occurred_on BETWEEN $3::date AND $4::date
			ORDER BY ord`, metric, entityIDs, from.Format(time.DateOnly), to.Format(time.DateOnly))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			f := sourceoftruth.Fact{Metric: metric, Value: contracts.Value{Kind: contracts.ValueQuantity}}
			var on time.Time
			var observed *time.Time
			if err := rows.Scan(&f.ID, &f.EntityID, &on, &f.Value.Number, &f.Value.Unit, &f.Value.Approx,
				&f.Source.SourceType, &f.Source.SourceRef, &f.Source.Raw, &observed, &f.Source.ReportedBy, &f.Source.Note); err != nil {
				return err
			}

			f.OccurredOn = time.Date(on.Year(), on.Month(), on.Day(), 0, 0, 0, 0, from.Location())
			f.Source.ID = f.ID
			if observed != nil {
				f.Source.ObservedAt = *observed
			}
			out = append(out, f)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Store) Entities(ctx context.Context, types ...string) ([]entityresolution.Entity, error) {
	tenant, err := tenantOf(ctx)
	if err != nil {
		return nil, err
	}
	var out []entityresolution.Entity
	err = s.inTenant(ctx, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT e.id, e.type, e.key, e.name, coalesce(e.parent_id, ''),
			       coalesce(array_agg(a.alias ORDER BY a.ord) FILTER (WHERE a.alias IS NOT NULL), '{}'),
			       coalesce(array_agg(a.source ORDER BY a.ord) FILTER (WHERE a.alias IS NOT NULL), '{}')
			FROM entities e
			LEFT JOIN entity_aliases a ON a.tenant_id = e.tenant_id AND a.entity_id = e.id
			WHERE coalesce(cardinality($1::text[]), 0) = 0 OR e.type = ANY($1) -- slice nil tới DB là NULL
			GROUP BY e.tenant_id, e.id
			ORDER BY min(e.ord)`, types)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var e entityresolution.Entity
			var aliases, sources []string
			if err := rows.Scan(&e.ID, &e.Type, &e.Key, &e.Name, &e.Parent, &aliases, &sources); err != nil {
				return err
			}
			for i, a := range aliases {
				e.Aliases = append(e.Aliases, entityresolution.Alias{Text: a, Source: sources[i]})
			}
			out = append(out, e)
		}
		return rows.Err()
	})
	return out, err
}

func (s *Store) Retrieve(ctx context.Context, pr contracts.Principal, query string, k int) ([]contracts.Evidence, error) {
	if t, ok := contracts.TenantFrom(ctx); ok && t != pr.TenantID {
		return nil, contracts.Errorf(contracts.FaultPolicy, "principal không khớp tenant của ngữ cảnh")
	}
	if pr.TenantID == "" {
		return nil, contracts.Errorf(contracts.FaultPolicy, "principal không mang tenant")
	}
	ix, err := s.knowledgeIndex(ctx, pr.TenantID)
	if err != nil {
		return nil, err
	}
	return ix.Retrieve(ctx, pr, query, k)
}

func (s *Store) knowledgeIndex(ctx context.Context, tenant contracts.TenantID) (*rag.MemoryIndex, error) {
	var mark string
	if err := s.inTenant(ctx, tenant, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT coalesce(string_agg(DISTINCT xmin::text COLLATE "C", ',' ORDER BY xmin::text COLLATE "C"), '') || '/' || count(*)
			FROM documents`).Scan(&mark); err != nil || s.Semantic == nil {
			return err
		}

		var vm string
		err := tx.QueryRow(ctx, `SELECT $1 || ':' || coalesce(string_agg(DISTINCT xmin::text COLLATE "C", ',' ORDER BY xmin::text COLLATE "C"), '') || '/' || count(*)
			FROM document_vectors WHERE space = $1`, s.Semantic.Embedder.Name()).Scan(&vm)
		mark += "|" + vm
		return err
	}); err != nil {
		return nil, err
	}
	s.mu.Lock()
	e, ok := s.know[tenant]
	s.mu.Unlock()
	if ok && e.mark == mark {
		return e.ix, nil
	}
	var docs []rag.Document
	var vecs map[string][]float32
	var vxmins []string
	xmins := map[string]bool{}
	err := s.inTenant(ctx, tenant, func(tx pgx.Tx) error {
		var err error
		if docs, err = readDocuments(ctx, tx, tenant, xmins); err != nil || s.Semantic == nil {
			return err
		}
		vecs, vxmins, err = s.vectors().Load(ctx, tx, s.Semantic.Embedder.Name())
		return err
	})
	if err != nil {
		return nil, err
	}

	mark = strings.Join(slices.Sorted(maps.Keys(xmins)), ",") + "/" + strconv.Itoa(len(docs))
	ix := rag.NewMemoryIndex(string(tenant), docs)
	ix.LexicalScorer = s.LexicalScorer
	ix.Booster = s.Booster
	ix.Cache = s.Cache
	if s.Cache != nil {
		s.Cache.InvalidateTenant(tenant)
	}
	if s.Semantic != nil {
		slices.Sort(vxmins)
		mark += "|" + s.Semantic.Embedder.Name() + ":" + strings.Join(slices.Compact(vxmins), ",") + "/" + strconv.Itoa(len(vecs))
		sem := *s.Semantic
		sem.Vectors = vecs
		ix.Semantic = &sem
	}
	s.mu.Lock()
	if s.know == nil {
		s.know = map[contracts.TenantID]knowledgeEntry{}
	}
	s.know[tenant] = knowledgeEntry{mark: mark, ix: ix}
	s.mu.Unlock()
	return ix, nil
}

func readDocuments(ctx context.Context, tx pgx.Tx, tenant contracts.TenantID, xmins map[string]bool) ([]rag.Document, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, title, body, acl, version, status, effective_from, effective_to, scope, hold, xmin::text FROM documents
		ORDER BY id COLLATE "C", version`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var docs []rag.Document
	for rows.Next() {
		d := rag.Document{Tenant: string(tenant)}
		var xmin string
		if err := rows.Scan(&d.ID, &d.Title, &d.Body, &d.ACL, &d.Version, &d.Status, &d.EffectiveFrom, &d.EffectiveTo, &d.Scope, &d.Hold, &xmin); err != nil {
			return nil, err
		}
		if xmins != nil {
			xmins[xmin] = true
		}
		docs = append(docs, d)
	}
	return docs, rows.Err()
}
