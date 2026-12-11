package sqlguard

import (
	"errors"
	"sync"
	"testing"
)

func TestSQLGuardHardeningQuotedFuncsTablesSentinelAndConcurrency(t *testing.T) {
	opts := Options{
		BlockedTables: map[string]struct{}{"users": {}},
	}

	forbiddenFuncCases := []string{
		`SELECT "set_config"('app.tenant_id', 'evil', true)`,
		`SELECT "pg_read_file"('/etc/passwd')`,
		`SELECT "pg_sleep"(5)`,
		`SELECT pg_catalog."set_config"('app.tenant_id', 'evil', true)`,
	}
	for _, q := range forbiddenFuncCases {
		if _, err := Prepare(q, opts); !errors.Is(err, ErrForbiddenFunc) {
			t.Errorf("query %q: expected ErrForbiddenFunc, got %v", q, err)
		}
	}

	forbiddenTableCases := []string{
		`SELECT id FROM "users"`,
		`SELECT id FROM "public"."users"`,
		`SELECT a.id FROM orders a, items b, "users" c`,
	}
	for _, q := range forbiddenTableCases {
		if _, err := Prepare(q, opts); !errors.Is(err, ErrForbiddenTable) {
			t.Errorf("query %q: expected ErrForbiddenTable, got %v", q, err)
		}
	}

	for _, q := range []string{
		"SELECT \uE0000\uE001 FROM orders",
		"SELECT \uE000999\uE001 FROM orders",
	} {
		if _, err := Prepare(q, opts); !errors.Is(err, ErrInvalidParamCtx) {
			t.Errorf("sentinel query %q: expected ErrInvalidParamCtx, got %v", q, err)
		}
	}

	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := Prepare(`SELECT id, amount FROM orders WHERE id = ${id}`, opts)
			if err != nil || len(got.Expressions) != 1 {
				t.Errorf("concurrent PrepareReadOnly failed: %v %+v", err, got)
			}
		}()
	}
	wg.Wait()
}
