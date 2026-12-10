package pgstore

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

var readyNeeds = []struct {
	table        string
	privs        []string
	selectCols   []string
	noSelectCols []string
}{
	{"entities", []string{"SELECT", "INSERT", "DELETE"}, nil, nil},
	{"entity_aliases", []string{"SELECT", "INSERT", "DELETE"}, nil, nil},
	{"facts", []string{"SELECT", "INSERT", "DELETE"}, nil, nil},
	{"documents", []string{"SELECT", "INSERT", "DELETE"}, nil, nil},
	{"decision_records", []string{"SELECT", "INSERT"}, nil, nil},
	{"quarantine_records", []string{"SELECT", "INSERT"}, nil, nil},
	{"usage_records", []string{"SELECT", "INSERT"}, nil, nil},
	{"discrepancy_tickets", []string{"SELECT", "INSERT"}, nil, nil},
	{"commands", []string{"SELECT", "INSERT"}, nil, nil},
	{"audit_log", []string{"INSERT"}, []string{"tenant_id", "id", "at", "outcome", "reason_code", "caller_id", "caller_roles", "entity_scope",
		"command_id", "action", "subject_key", "metric", "day", "ticket_id", "fingerprint", "pack_version", "code_version", "trace_id"},
		[]string{"reason_detail"}},
	{"load_records", []string{"SELECT", "INSERT"}, nil, nil},
}

var readyColumns = []struct{ table, column, migration string }{
	{"documents", "version", "0007"},
	{"facts", "note", "0011"},
}

func (s *Store) Ping(ctx context.Context) error {
	if err := s.pool.Ping(ctx); err != nil {
		return contracts.Label(contracts.Infra("postgres"), err)
	}
	return nil
}

func (s *Store) Ready(ctx context.Context) error {
	var missing []string
	for _, n := range readyNeeds {
		var exists bool
		if err := s.pool.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", n.table).Scan(&exists); err != nil {
			return contracts.Label(contracts.Infra("postgres"), err)
		}
		if !exists {
			missing = append(missing, "bảng "+n.table+" chưa có")
			continue
		}
		for _, p := range n.privs {
			var ok bool
			if err := s.pool.QueryRow(ctx, "SELECT has_table_privilege(current_user, $1, $2)", n.table, p).Scan(&ok); err != nil {
				return contracts.Label(contracts.Infra("postgres"), err)
			}
			if !ok {
				missing = append(missing, fmt.Sprintf("vai ứng dụng thiếu quyền %s trên %s", p, n.table))
			}
		}

		var rls, force bool
		var tenantPolicies int
		var openPolicies []string
		if err := s.pool.QueryRow(ctx, `SELECT c.relrowsecurity, c.relforcerowsecurity,
			count(p.policyname) FILTER (WHERE p.permissive = 'PERMISSIVE' AND p.cmd = 'ALL' AND strpos(p.qual, 'eais.tenant_id') > 0),
			coalesce(array_agg(p.policyname ORDER BY p.policyname) FILTER (WHERE p.permissive = 'PERMISSIVE' AND
				(strpos(coalesce(p.qual, 'eais.tenant_id'), 'eais.tenant_id') = 0 OR strpos(coalesce(p.with_check, 'eais.tenant_id'), 'eais.tenant_id') = 0)), '{}')
			FROM pg_class c LEFT JOIN pg_policies p ON p.schemaname = current_schema() AND p.tablename = c.relname
			WHERE c.oid = $1::regclass GROUP BY c.relrowsecurity, c.relforcerowsecurity`, n.table).Scan(&rls, &force, &tenantPolicies, &openPolicies); err != nil {
			return contracts.Label(contracts.Infra("postgres"), err)
		}
		if !rls {
			missing = append(missing, fmt.Sprintf("RLS trên %s đang tắt (ALTER TABLE %s ENABLE ROW LEVEL SECURITY)", n.table, n.table))
		}
		if !force {
			missing = append(missing, fmt.Sprintf("RLS trên %s không FORCE (ALTER TABLE %s FORCE ROW LEVEL SECURITY)", n.table, n.table))
		}
		if tenantPolicies == 0 {
			missing = append(missing, fmt.Sprintf("%s không có chính sách tenant (FOR ALL, lọc theo eais.tenant_id)", n.table))
		}
		if len(openPolicies) > 0 {
			missing = append(missing, fmt.Sprintf("%s có chính sách không lọc tenant: %s", n.table, strings.Join(openPolicies, ", ")))
		}
		for _, c := range append(slices.Clone(n.selectCols), n.noSelectCols...) {
			var ok bool
			if err := s.pool.QueryRow(ctx, "SELECT has_column_privilege(current_user, $1, $2, 'SELECT')", n.table, c).Scan(&ok); err != nil {
				return contracts.Label(contracts.Infra("postgres"), err)
			}
			switch want := !slices.Contains(n.noSelectCols, c); {
			case want && !ok:
				missing = append(missing, fmt.Sprintf("vai ứng dụng thiếu quyền SELECT trên %s.%s", n.table, c))
			case !want && ok:
				missing = append(missing, fmt.Sprintf("vai ứng dụng ĐỌC ĐƯỢC %s.%s (cột chỉ được ghi — migration 0005)", n.table, c))
			}
		}
	}
	for _, c := range readyColumns {
		var ok bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.columns
			WHERE table_schema = current_schema() AND table_name = $1 AND column_name = $2)`, c.table, c.column).Scan(&ok); err != nil {
			return contracts.Label(contracts.Infra("postgres"), err)
		}
		if !ok {
			missing = append(missing, fmt.Sprintf("cột %s.%s chưa có (migration %s)", c.table, c.column, c.migration))
		}
	}
	if len(missing) > 0 {
		return contracts.Errorf(contracts.Infra("postgres"), "kho chưa sẵn sàng (chạy `eais migrate` bằng vai quản trị): "+strings.Join(missing, "; "))
	}
	return nil
}
