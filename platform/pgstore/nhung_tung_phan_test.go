package pgstore

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/intelligence/rag"
)

// nhungHong: như nhungDem nhưng lời gọi thứ hongTu trở đi lỗi (hongTu = 0: không lỗi) — hạn mức theo phút cạn giữa chừng.
type nhungHong struct {
	*nhungDem
	goi, hongTu int
}

func (e *nhungHong) Embed(ctx context.Context, texts []string, q bool) ([][]float32, error) {
	e.goi++
	if e.hongTu > 0 && e.goi >= e.hongTu {
		return nil, errors.New("hết hạn mức")
	}
	return e.nhungDem.Embed(ctx, texts, q)
}

// Nhúng đứt giữa chừng (D-RAG-09): phần đã nhúng được GHI ngay, lần chạy lại chỉ gửi phần còn thiếu — không trả tiền nhúng lại cả kho.
func TestNhungGhiTungPhanPG(t *testing.T) {
	admin, app := EnvDSN()
	if admin == "" || app == "" {
		t.Skip("chưa có EAIS_PG_ADMIN_DSN / EAIS_PG_DSN — xem deploy/docker-compose.yml")
	}
	ctx := context.Background()
	if err := Migrate(ctx, admin); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	s, err := Open(ctx, app)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(s.Close)
	cu := embedPart
	embedPart = 1
	t.Cleanup(func() { embedPart = cu })
	e := &nhungHong{nhungDem: &nhungDem{ten: "gia/3"}, hongTu: 2}
	s.Semantic = &rag.Semantic{Embedder: e}
	tenant := contracts.TenantID(fmt.Sprintf("nhung-phan-%d", time.Now().UnixNano()))
	tctx := contracts.WithTenant(ctx, tenant)
	t.Cleanup(func() {
		e.hongTu = 0
		_ = s.Load(tctx, nil, nil, nil)
		_, _, _ = s.EmbedKnowledge(ctx, tenant)
	})
	docs := []rag.Document{
		{ID: "NT", Title: "Quy trình nghiệm thu", ACL: []string{"ks"}, Body: "1. Biên bản nghiệm thu do tư vấn giám sát lập.\n2. Lưu hồ sơ."},
		{ID: "GG", Title: "Quy trình giàn giáo", ACL: []string{"ks"}, Body: "1. Kiểm tra giàn giáo trước mỗi ca."},
	}
	if err := s.Load(tctx, nil, nil, docs); err != nil {
		t.Fatal(err)
	}
	if added, _, err := s.EmbedKnowledge(ctx, tenant); err == nil || added != 1 {
		t.Fatalf("lời gọi thứ hai lỗi: muốn lỗi và 1 chữ đã ghi, được %d, %v", added, err)
	}
	e.hongTu, e.dem = 0, 0
	if added, _, err := s.EmbedKnowledge(ctx, tenant); err != nil || added != 2 || e.dem != 2 {
		t.Errorf("chạy lại: muốn chỉ nhúng 2 chữ còn thiếu, được thêm %d, gửi %d chữ, %v", added, e.dem, err)
	}
}
