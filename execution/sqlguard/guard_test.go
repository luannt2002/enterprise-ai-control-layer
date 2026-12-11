package sqlguard

import (
	"errors"
	"strings"
	"testing"
)

func TestPrepareAllowsReadOnlyAndBindsTemplates(t *testing.T) {
	q, err := Prepare(`SELECT id, name FROM orders WHERE status = ${status} AND code ILIKE '%${prefix}%'`, Options{})
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	if !strings.Contains(q.SQL, "$1") || !strings.Contains(q.SQL, "('%' || $2::text || '%')") {
		t.Fatalf("unexpected bound SQL: %s", q.SQL)
	}
	if len(q.Expressions) != 2 || q.Expressions[0] != "status" || q.Expressions[1] != "prefix" {
		t.Fatalf("unexpected expressions: %+v", q.Expressions)
	}
	wrapped := WrapReadOnlyLimit(q.SQL, 50, 1000)
	if !strings.HasSuffix(wrapped, "LIMIT 51") {
		t.Fatalf("unexpected wrapped limit: %s", wrapped)
	}
}

func TestPrepareBlocksAttacksAndEscapeBypass(t *testing.T) {
	cases := []struct {
		name string
		sql  string
		want error
	}{
		{"drop_table", "DROP TABLE users", ErrNonReadOnly},
		{"stacked_query", "SELECT 1; DELETE FROM users", ErrMultipleStmt},
		{"cte_delete", "WITH d AS (DELETE FROM orders RETURNING id) SELECT * FROM d", ErrForbiddenKeyword},
		{"for_update", "SELECT id FROM orders FOR UPDATE", ErrForbiddenKeyword},
		{"pg_sleep", "SELECT pg_sleep(10)", ErrForbiddenFunc},
		{"row_to_json", "SELECT row_to_json(u) FROM users u", ErrForbiddenFunc},
		{"pg_authid", "SELECT * FROM pg_authid", ErrForbiddenTable},
		{"sensitive_col", "SELECT id, password_hash FROM users", ErrSensitiveColumn},
		{"unicode_ident", `SELECT U&"\0070assword" FROM users`, ErrSensitiveColumn},
		{"raw_placeholder", "SELECT id FROM orders WHERE id = $1", ErrRawPlaceholder},
		{"escape_string_smuggle", `SELECT E'hello\\'; DROP TABLE x`, ErrMultipleStmt},
		{"escape_string_unclosed", `SELECT E'hello\'`, ErrUnclosedToken},
		{"param_in_ident", `SELECT "${col}" FROM orders`, ErrInvalidParamCtx},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Prepare(tc.sql, Options{BlockedTables: map[string]struct{}{"audit_secrets": {}}})
			if err == nil {
				t.Fatalf("expected error %v for %q", tc.want, tc.sql)
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("got error %v, want %v", err, tc.want)
			}
		})
	}
}

func TestCheckStarAndStripSensitiveRow(t *testing.T) {
	q, err := Prepare("WITH cte AS (SELECT * FROM users) SELECT * FROM cte, orders", Options{})
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	err = CheckStarAgainstTables(q.Tables, map[string][]string{"users": {"password_hash"}})
	if !errors.Is(err, ErrSensitiveColumn) {
		t.Fatalf("expected ErrSensitiveColumn on CTE SELECT * with sensitive table, got %v", err)
	}
	cleaned := StripSensitiveRow(map[string]any{
		"id":            1,
		"status_cookie": "ok",
		"total_tokens":  500,
		"api_key":       "secret",
		"nested":        map[string]any{"password": "hidden", "title": "safe"},
	})
	if _, leaked := cleaned["api_key"]; leaked {
		t.Fatal("expected api_key to be stripped")
	}
	if cleaned["status_cookie"] != "ok" || cleaned["total_tokens"] != 500 {
		t.Fatal("expected allowlisted columns to be preserved")
	}
	nested := cleaned["nested"].(map[string]any)
	if _, leaked := nested["password"]; leaked {
		t.Fatal("expected nested password to be stripped")
	}
}
