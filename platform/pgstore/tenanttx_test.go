package pgstore

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func openForTx(t *testing.T, maxConns int) *Store {
	t.Helper()
	admin, app := EnvDSN()
	if admin == "" || app == "" {
		t.Skip("chưa có EAIS_PG_ADMIN_DSN / EAIS_PG_DSN — xem deploy/docker-compose.yml")
	}
	u, err := url.Parse(app)
	if err != nil || u.User == nil {
		t.Skipf("DSN ứng dụng không ở dạng URL (docs/ops/README.md) — không đặt được cỡ pool: %v", err)
	}
	q := u.Query()
	q.Set("pool_max_conns", strconv.Itoa(maxConns))
	u.RawQuery = q.Encode()
	ctx := context.Background()
	if err := Migrate(ctx, admin); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	s, err := Open(ctx, u.String())
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(s.Close)
	return s
}

func gucOf(t *testing.T, s *Store) string {
	t.Helper()
	var v *string
	if err := s.pool.QueryRow(context.Background(), "SELECT current_setting('eais.tenant_id', true)").Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v == nil {
		return ""
	}
	return *v
}

func TestBeginTenantTxDatGUCAndNoRoSangGiaoDichAfter(t *testing.T) {
	s := openForTx(t, 1)
	a, b := contracts.TenantID("k2-guc-a"), contracts.TenantID("k2-guc-b")
	for i, c := range []struct {
		tenant   contracts.TenantID
		commit   bool
		wantNext string
	}{{a, true, ""}, {b, false, ""}, {a, false, ""}} {
		ctx := contracts.WithTenant(context.Background(), c.tenant)
		tx, err := s.BeginTenantTx(ctx)
		if err != nil {
			t.Fatalf("lượt %d: %v", i, err)
		}
		defer tx.Rollback(ctx)
		var got string
		if err := tx.QueryRow(ctx, "SELECT current_setting('eais.tenant_id', true)").Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != string(c.tenant) {
			t.Errorf("lượt %d: GUC trong giao dịch = %q, muốn %q", i, got, c.tenant)
		}
		if c.commit {
			err = tx.Commit(ctx)
		} else {
			err = tx.Rollback(ctx)
		}
		if err != nil {
			t.Fatalf("lượt %d kết thúc giao dịch: %v", i, err)
		}
		if g := gucOf(t, s); g != c.wantNext {
			t.Errorf("lượt %d: sau khi giao dịch kết thúc, GUC rò sang kết nối = %q, muốn %q", i, g, c.wantNext)
		}
	}
}

func TestBeginTenantTxRejectWhenMissingTenant(t *testing.T) {
	s := openForTx(t, 1)
	for name, ctx := range map[string]context.Context{
		"không tenant":         context.Background(),
		"tenant rỗng":          contracts.WithTenant(context.Background(), ""),
		"đã huỷ, không tenant": func() context.Context { c, cancel := context.WithCancel(context.Background()); cancel(); return c }(),
	} {
		tx, err := s.BeginTenantTx(ctx)
		if tx != nil {
			_ = tx.Rollback(ctx)
		}
		if tx != nil || err == nil || contracts.FaultOf(err) != contracts.FaultPolicy {
			t.Errorf("%s: muốn (nil, lỗi %s), được (%v, %v)", name, contracts.FaultPolicy, tx, err)
		}
	}

	ctx, cancel := context.WithTimeout(contracts.WithTenant(context.Background(), "k2-guc-a"), 3*time.Second)
	defer cancel()
	tx, err := s.BeginTenantTx(ctx)
	if err != nil {
		t.Fatalf("sau các lần từ chối, pool phải còn dùng được: %v", err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestBeginTenantTxErrorCommitNoIsGroupVaoInfra(t *testing.T) {
	s := openForTx(t, 1)
	ctx := contracts.WithTenant(context.Background(), "k2-guc-a")
	tx, err := s.BeginTenantTx(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	for _, q := range []string{
		"CREATE TEMP TABLE k2_hoan (a int UNIQUE DEFERRABLE INITIALLY DEFERRED) ON COMMIT DROP",
		"INSERT INTO k2_hoan VALUES (1), (1)",
	} {
		if _, err := tx.Exec(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	err = tx.Commit(ctx)
	var pe *pgconn.PgError
	if !errors.As(err, &pe) || pe.Code != "23505" {
		t.Fatalf("COMMIT phải trả *PgError 23505, được %T %v", err, err)
	}
	if label := contracts.FaultOf(err); label != "" {
		t.Errorf("lỗi COMMIT mang nhãn %q: BeginTenantTx không được gom lỗi COMMIT vào infra", label)
	}
}

func TestBeginTenantTxErrorOpenGiaoDichWithLabelInfra(t *testing.T) {
	s := openForTx(t, 1)
	s.Close()
	ctx := contracts.WithTenant(context.Background(), "k2-guc-a")
	tx, err := s.BeginTenantTx(ctx)
	if tx != nil || err == nil {
		t.Fatalf("pool đã đóng: muốn (nil, lỗi), được (%v, %v)", tx, err)
	}
	if got := contracts.FaultOf(err); got != contracts.Infra("postgres") {
		t.Errorf("nhãn lỗi = %q, muốn %q", got, contracts.Infra("postgres"))
	}
	if errors.Unwrap(err) == nil {
		t.Errorf("nhãn phải bọc lỗi gốc để bên gọi phân loại tiếp: %v", err)
	}
}
