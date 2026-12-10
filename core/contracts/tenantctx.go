package contracts

import (
	"context"
	"time"
)

type tenantKey struct{}

type workspaceKey struct{}

type knowledgeKey struct{}

// WithTenant gắn tenant của Principal ĐÃ XÁC THỰC vào ngữ cảnh. Chỉ S1 của luồng gọi hàm này;
// tầng lưu trữ đọc lại bằng TenantFrom để đặt GUC eais.tenant_id cho RLS — tenant không bao
// giờ đến từ thân yêu cầu.
func WithTenant(ctx context.Context, id TenantID) context.Context {
	return context.WithValue(ctx, tenantKey{}, id)
}

// TenantFrom trả tenant đã gắn vào ngữ cảnh; không có (hoặc rỗng) thì ok = false — nơi gọi
// phải từ chối, không truy vấn.
func TenantFrom(ctx context.Context) (TenantID, bool) {
	id, ok := ctx.Value(tenantKey{}).(TenantID)
	return id, ok && id != ""
}

// WithWorkspace gắn workspace của Principal ĐÃ XÁC THỰC vào ngữ cảnh.
func WithWorkspace(ctx context.Context, id WorkspaceID) context.Context {
	return context.WithValue(ctx, workspaceKey{}, id)
}

// WorkspaceFrom trả workspace đã gắn vào ngữ cảnh; rỗng hoặc thiếu trả ok = false.
func WorkspaceFrom(ctx context.Context) (WorkspaceID, bool) {
	id, ok := ctx.Value(workspaceKey{}).(WorkspaceID)
	return id, ok && id != ""
}

// KnowledgeQuery là điều kiện của LƯỢT hỏi mà chỉ mục tri thức cần ngoài principal: ngày hỏi theo giờ tenant (xét hiệu lực
// tài liệu) và luật phạm vi của policy tenant (tài liệu có phạm vi). Pipeline đặt trước khi truy xuất, nên chỉ mục trong bộ nhớ
// và chỉ mục trên PG xét cùng một ngày với phần còn lại của lượt — kể cả khi phát lại một lượt cũ.
type KnowledgeQuery struct {
	AsOf    time.Time
	InScope func(pr Principal, keys []string) bool // nil = luật của chỉ mục; chỉ mục cũng không có thì tài liệu có phạm vi đóng
	// Topic là phần câu hỏi nói về chủ đề (câu gốc bỏ con số / ngày / mã đã chuẩn hoá ở S2): chỉ mục dùng nó để biết kho có nói
	// tới điều được hỏi không. Rỗng = không xét.
	Topic string
	// Report, nếu khác nil, được chỉ mục điền vết của chặng truy xuất (ROADMAP-RAG §6.7).
	Report *RetrievalReport
	// WholeTables: lượt lấy ngữ cảnh TRẢ LỜI — hàng bảng trong kết quả được thay bằng cả bảng của nó (trong trần của chỉ mục). Bước dò
	// (dự phòng S4, tách câu nhiều ý) không đặt: độ phủ và đoạn dẫn đầu của chúng xét trên đoạn đã chấm.
	WholeTables bool
	// TableSlots (khi WholeTables, theo pack table_slots): ngữ cảnh trả lời thêm tối đa n bảng (cả bảng) mà hàng của nó khớp ĐÚNG chỉ tiêu câu hỏi
	// nêu (≥ 2 từ của ô đầu hàng có trong câu) — câu hỏi kết quả đo / so mẫu mà xếp hạng đưa đoạn văn lên trước bảng. 0 = tắt.
	TableSlots int
	// AdjacentChunks (theo pack adjacent_chunks): đoạn văn trúng thì thêm tối đa n đoạn liền trước / liền sau CÙNG mục của cùng tài liệu — quy
	// trình, kiến nghị viết thành nhiều dòng văn xuôi bị cắt theo ranh giới đoạn. 0 = tắt.
	AdjacentChunks int
	// Answer: lượt lấy ngữ cảnh TRẢ LỜI (S6 của route tri thức, /v1/evidence) — chỉ mục áp sàn từng đoạn của nó (pack rerank_thresholds.chunk_floor)
	// nếu có. Bước dò (dự phòng S4, tách câu nhiều ý, cổng câu viết lại) không đặt: chúng xét đoạn đã chấm như cũ.
	Answer bool
}

// RetrievalReport là vết của một lần truy xuất tri thức. Chỉ đếm trong tài liệu người hỏi ĐƯỢC thấy: người hỏi đọc được vết của chính
// mình, nên tài liệu ngoài vai / phạm vi không được đếm ở đâu ("không có" = "không được xem", ROADMAP-RAG §6.2).
type RetrievalReport struct {
	Path         string // đường truy xuất: "từ khoá" / "lai, xếp lại" / "lai, cosine"
	Docs, Chunks int    // số bản tài liệu / số đoạn người hỏi thấy
	NotServable  int    // bản thấy được mà không làm căn cứ được ở ngày hỏi (chưa duyệt, hết hiệu lực, bị thay, đang giữ lại)
	Beyond       int    // đoạn khớp, làm căn cứ được, nhưng xếp sau hạng k — không đưa vào ngữ cảnh
	Silence      string // rỗng = có trả đoạn; còn lại = luật đã chặn và vì sao ("im")
	Restored     string // câu không dấu: các từ đã khôi phục dấu theo cặp từ của tài liệu người hỏi thấy ("bien → biên, …"; rỗng = không đổi)

	// Tables (khi KnowledgeQuery.WholeTables): một dòng mỗi bảng có hàng trong kết quả — đã mở rộng thành cả bảng, hay quá trần nên giữ từng
	// hàng. Chuỗi, không phải slice: vết phải so sánh được bằng ==.
	Tables string
	// Added (TableSlots / AdjacentChunks): một dòng mỗi đoạn được thêm ngoài top-k và vì sao. Chuỗi, như Tables.
	Added string
	// Floored (KnowledgeQuery.Answer + sàn từng đoạn): số đoạn lẽ ra vào top-k mà sàn loại, kèm mã và điểm từng đoạn; rỗng = không đoạn nào bị loại.
	Floored string
	// Query: câu THẬT đưa vào chỉ mục sau viết lại mã + mở viết tắt ("mt024" → "MT-024") — bên gọi ghi log để biết vì sao trúng / trượt. Chỉ
	// pipeline.Evidence đặt; chỉ mục không đọc.
	Query string
}

// WithKnowledgeQuery gắn điều kiện truy xuất tri thức của lượt vào ngữ cảnh.
func WithKnowledgeQuery(ctx context.Context, q KnowledgeQuery) context.Context {
	return context.WithValue(ctx, knowledgeKey{}, q)
}

// KnowledgeQueryFrom trả điều kiện đã gắn; không có thì ok = false.
func KnowledgeQueryFrom(ctx context.Context) (KnowledgeQuery, bool) {
	q, ok := ctx.Value(knowledgeKey{}).(KnowledgeQuery)
	return q, ok
}
