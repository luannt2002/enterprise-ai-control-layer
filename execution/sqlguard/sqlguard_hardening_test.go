package sqlguard

import (
	"errors"
	"strings"
	"testing"
)

func TestSQLGuardLexerDollarQuotesCommentsAndLimitWrapping(t *testing.T) {
	t.Run("WrapReadOnlyLimitClampsBounds", func(t *testing.T) {
		qDefault := WrapReadOnlyLimit("SELECT id FROM orders", 0, 0)
		if !strings.Contains(qDefault, "LIMIT 101") {
			t.Fatalf("expected default limit+1 (101), got %q", qDefault)
		}
		qMax := WrapReadOnlyLimit("SELECT id FROM orders", 50000, 200)
		if !strings.Contains(qMax, "LIMIT 201") {
			t.Fatalf("expected capped maxLimit+1 (201), got %q", qMax)
		}
	})

	t.Run("CheckStarAgainstTablesBlocksSensitiveAndAllowsClean", func(t *testing.T) {
		sens := map[string][]string{"users": {"password_hash"}}
		if err := CheckStarAgainstTables([]string{"orders"}, sens); err != nil {
			t.Fatalf("clean table should pass: %v", err)
		}
		if err := CheckStarAgainstTables([]string{"USERS"}, sens); !errors.Is(err, ErrSensitiveColumn) {
			t.Fatalf("sensitive table SELECT * must fail with ErrSensitiveColumn, got %v", err)
		}
	})

	t.Run("StripSensitiveRowNestedSlicesMapsAndNil", func(t *testing.T) {
		if got := StripSensitiveRow(nil); got != nil {
			t.Fatalf("nil row must stay nil")
		}
		row := map[string]any{
			"id":            1,
			"password_hash": "secret",
			"items": []any{
				map[string]any{"name": "ok", "api_key": "leaked-key"},
				"plain-string",
			},
		}
		clean := StripSensitiveRow(row)
		if _, exists := clean["password_hash"]; exists {
			t.Fatalf("top-level sensitive key must be stripped")
		}
		items := clean["items"].([]any)
		nested := items[0].(map[string]any)
		if _, exists := nested["api_key"]; exists || nested["name"] != "ok" {
			t.Fatalf("nested sensitive key must be stripped while preserving safe fields: %+v", nested)
		}
	})

	t.Run("LexerHandlesDollarQuotesBlockCommentsAndEscapedQuotes", func(t *testing.T) {
		opts := Options{}
		res, err := Prepare(`SELECT id, "total_amount", $tag$DROP TABLE orders; -- safe literal$tag$, 'it''s ok' /* block comment */ FROM orders -- line comment`, opts)
		if err != nil {
			t.Fatalf("valid SELECT with dollar-quoted literal and comments should pass: %v", err)
		}
		if len(res.Tables) != 1 || res.Tables[0] != "orders" {
			t.Fatalf("expected orders table extracted, got %v", res.Tables)
		}

		if _, err := Prepare(`SELECT $bad$unterminated FROM orders`, opts); err == nil {
			t.Fatalf("unterminated dollar quote must fail-closed")
		}
		if _, err := Prepare(`SELECT 1 /* unterminated comment FROM orders`, opts); err == nil {
			t.Fatalf("unterminated block comment must fail-closed")
		}
	})
}
