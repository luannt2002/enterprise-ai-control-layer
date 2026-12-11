package sqlguard

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	ErrEmptyQuery       = errors.New("sqlguard: empty query")
	ErrQueryTooLong     = errors.New("sqlguard: query exceeds max length")
	ErrMultipleStmt     = errors.New("sqlguard: multiple statements are forbidden")
	ErrNonReadOnly      = errors.New("sqlguard: only SELECT or WITH read-only queries are allowed")
	ErrForbiddenKeyword = errors.New("sqlguard: forbidden SQL keyword or locking clause")
	ErrForbiddenFunc    = errors.New("sqlguard: forbidden database function")
	ErrForbiddenTable   = errors.New("sqlguard: forbidden table or system catalog")
	ErrSensitiveColumn  = errors.New("sqlguard: sensitive column access is forbidden")
	ErrRawPlaceholder   = errors.New("sqlguard: raw positional placeholders are forbidden")
	ErrUnclosedToken    = errors.New("sqlguard: unclosed string, identifier, or comment")
	ErrInvalidParamCtx  = errors.New("sqlguard: template parameter not allowed in this token context")
)

const (
	MaxQueryLength = 20000
	DefaultLimit   = 100
	MaxLimit       = 1000
	maxStripDepth  = 20
)

type Options struct {
	BlockedTables map[string]struct{}
	DefaultLimit  int
	MaxLimit      int
}

type PreparedQuery struct {
	SQL         string
	Expressions []string
	HasStar     bool
	Tables      []string
}

var (
	exprRe            = regexp.MustCompile(`\$\{([^{}]+)\}`)
	rawPlaceholderRe  = regexp.MustCompile(`\$\d+\b`)
	lockingRe         = regexp.MustCompile(`(?i)\bfor\s+(?:no\s+key\s+)?(?:update|share)\b`)
	unicodeIdentRe    = regexp.MustCompile(`(?i)\bU&"`)
	tableRefRe        = regexp.MustCompile(`(?i)\b(?:from|join)\s+((?:"?[a-z_][a-z0-9_."]*"?)(?:\s*(?:as\s+)?[a-z_][a-z0-9_]*)?(?:\s*,\s*(?:"?[a-z_][a-z0-9_."]*"?)(?:\s*(?:as\s+)?[a-z_][a-z0-9_]*)?)*)`)
	sensitiveColRe    = regexp.MustCompile(`(?i)(?:^|_)(?:password|passwd|pwd|secret|api_key|apikey|access_token|refresh_token|auth_token|private_key|salt|hash|cookie|session_id|credit_card|cvv|ssn|cccd|key_enc)(?:$|_)`)
	safeColAllowlist  = map[string]struct{}{"status_cookie": {}, "total_tokens": {}, "used_tokens": {}}
	forbiddenKeywords = map[string]struct{}{
		"insert": {}, "update": {}, "delete": {}, "drop": {}, "alter": {}, "create": {},
		"truncate": {}, "grant": {}, "revoke": {}, "copy": {}, "call": {}, "do": {},
		"execute": {}, "prepare": {}, "deallocate": {}, "lock": {}, "vacuum": {},
		"analyze": {}, "set": {}, "reset": {}, "listen": {}, "notify": {}, "unlisten": {},
		"merge": {}, "refresh": {}, "cluster": {}, "reindex": {}, "comment": {},
		"security": {}, "discard": {}, "load": {}, "checkpoint": {}, "into": {}, "returning": {},
	}
	forbiddenFuncs = map[string]struct{}{
		"pg_sleep": {}, "pg_read_file": {}, "pg_read_binary_file": {}, "pg_ls_dir": {},
		"pg_stat_file": {}, "set_config": {}, "query_to_xml": {}, "query_to_json": {},
		"pg_terminate_backend": {}, "pg_cancel_backend": {}, "dblink": {}, "dblink_exec": {},
		"dblink_connect": {}, "lo_import": {}, "lo_export": {}, "lo_get": {}, "lo_put": {},
		"row_to_json": {}, "to_json": {}, "to_jsonb": {},
	}
	forbiddenCatalogs = map[string]struct{}{
		"pg_authid": {}, "pg_shadow": {}, "pg_roles": {}, "pg_user": {}, "pg_stat_activity": {}, "pg_hba_file_rules": {},
	}
)

type tokenKind uint8

const (
	tokCode tokenKind = iota
	tokString
	tokEscapeString
	tokIdent
	tokDollar
)

type token struct {
	kind tokenKind
	raw  string
}

func Prepare(rawSQL string, opts Options) (PreparedQuery, error) {
	trimmed := strings.TrimSpace(rawSQL)
	if trimmed == "" {
		return PreparedQuery{}, ErrEmptyQuery
	}
	if len(trimmed) > MaxQueryLength {
		return PreparedQuery{}, ErrQueryTooLong
	}
	if unicodeIdentRe.MatchString(trimmed) {
		return PreparedQuery{}, ErrSensitiveColumn
	}
	if strings.ContainsAny(trimmed, "\uE000\uE001") {
		return PreparedQuery{}, ErrInvalidParamCtx
	}

	var exprs []string
	marked := exprRe.ReplaceAllStringFunc(trimmed, func(m string) string {
		sub := exprRe.FindStringSubmatch(m)
		idx := len(exprs)
		exprs = append(exprs, strings.TrimSpace(sub[1]))
		return "\uE000" + strconv.Itoa(idx) + "\uE001"
	})

	tokens, err := tokenize(marked)
	if err != nil {
		return PreparedQuery{}, err
	}

	var codeOnly strings.Builder
	var rebuilt strings.Builder
	paramIndex := 0
	var orderedExprs []string

	for _, tok := range tokens {
		switch tok.kind {
		case tokCode:
			if rawPlaceholderRe.MatchString(tok.raw) {
				return PreparedQuery{}, ErrRawPlaceholder
			}
			out, nextIdx, used := replaceSentinelsInCode(tok.raw, paramIndex, exprs)
			paramIndex = nextIdx
			orderedExprs = append(orderedExprs, used...)
			codeOnly.WriteString(out)
			codeOnly.WriteByte(' ')
			rebuilt.WriteString(out)
		case tokString:
			out, nextIdx, used := replaceSentinelsInString(tok.raw, paramIndex, exprs)
			paramIndex = nextIdx
			orderedExprs = append(orderedExprs, used...)
			rebuilt.WriteString(out)
		case tokEscapeString, tokIdent, tokDollar:
			if strings.ContainsRune(tok.raw, '\uE000') {
				return PreparedQuery{}, ErrInvalidParamCtx
			}
			if tok.kind == tokIdent {
				codeOnly.WriteString(tok.raw)
				codeOnly.WriteByte(' ')
			}
			rebuilt.WriteString(tok.raw)
		}
	}

	code := strings.TrimSpace(codeOnly.String())
	if strings.Contains(strings.TrimRight(code, "; \t\r\n"), ";") {
		return PreparedQuery{}, ErrMultipleStmt
	}
	firstWord := firstIdentifier(code)
	if firstWord != "select" && firstWord != "with" {
		return PreparedQuery{}, ErrNonReadOnly
	}
	if lockingRe.MatchString(code) {
		return PreparedQuery{}, ErrForbiddenKeyword
	}
	if err := inspectCodeIdentifiers(code, opts.BlockedTables); err != nil {
		return PreparedQuery{}, err
	}

	cleanSQL := strings.TrimRight(strings.TrimSpace(rebuilt.String()), "; \t\r\n")
	tables := extractTables(code)
	hasStar := strings.Contains(code, "*")
	return PreparedQuery{
		SQL:         cleanSQL,
		Expressions: orderedExprs,
		HasStar:     hasStar,
		Tables:      tables,
	}, nil
}

func WrapReadOnlyLimit(cleanSQL string, limit, maxLimit int) string {
	if maxLimit <= 0 {
		maxLimit = MaxLimit
	}
	if limit <= 0 {
		limit = DefaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	return fmt.Sprintf("SELECT * FROM (%s) AS _eais_ro_query LIMIT %d", cleanSQL, limit+1)
}

func CheckStarAgainstTables(tables []string, sensitiveByTable map[string][]string) error {
	for _, t := range tables {
		if cols := sensitiveByTable[strings.ToLower(t)]; len(cols) > 0 {
			return fmt.Errorf("%w: SELECT * blocked on table %s", ErrSensitiveColumn, t)
		}
	}
	return nil
}

func IsSensitiveColumn(name string) bool {
	low := strings.ToLower(strings.Trim(strings.TrimSpace(name), `"`))
	if _, ok := safeColAllowlist[low]; ok {
		return false
	}
	return sensitiveColRe.MatchString(low)
}

func StripSensitiveRow(row map[string]any) map[string]any {
	return stripMap(row, 0)
}

func stripMap(m map[string]any, depth int) map[string]any {
	if m == nil || depth >= maxStripDepth {
		return m
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		if IsSensitiveColumn(k) {
			continue
		}
		out[k] = stripAny(v, depth+1)
	}
	return out
}

func stripAny(v any, depth int) any {
	if depth >= maxStripDepth {
		return v
	}
	switch x := v.(type) {
	case map[string]any:
		return stripMap(x, depth)
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = stripAny(item, depth+1)
		}
		return out
	default:
		return v
	}
}
