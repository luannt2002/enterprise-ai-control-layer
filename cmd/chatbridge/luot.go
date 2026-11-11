package main

// Nhật ký lượt (TURN_LOG_DIR): MỘT dòng JSON mỗi lượt, đủ để tái hiện — nhận gì, tra gì, đưa model gì, model trả gì, mất bao lâu ở từng chặng. Log
// stderr giữ quy ước cũ (không nội dung); nội dung (câu hỏi, câu trả lời, câu tra) chỉ vào tệp này, quyền 600, đã qua bộ che bí mật của vết. Không
// bao giờ ghi khoá, request_id, callback_url hay URL tệp.

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

type turnLog struct {
	mu         sync.Mutex
	ID         string           `json:"id"`
	MessageID  string           `json:"message_id"`
	Room       string           `json:"phong"`
	Sender     string           `json:"nguoi"`
	At         time.Time        `json:"gio"`
	Question   string           `json:"cau_hoi"`
	Path       string           `json:"duong"`
	Why        string           `json:"ly_do,omitempty"`
	Files      []turnFile       `json:"tep,omitempty"`
	Images     int              `json:"so_anh,omitempty"`
	ImageCodes []string         `json:"ma_tu_anh,omitempty"`
	Kho        []khoLog         `json:"kho,omitempty"`
	Given      []givenLog       `json:"doan_dua,omitempty"` // đoạn kho THỰC SỰ vào lời gọi model (sau trần ký tự, khử trùng) — để truy ý hụt ở tầng tra hay tầng model
	History    *histLog         `json:"lich_su,omitempty"`
	Models     []modelLog       `json:"model,omitempty"`
	Stages     map[string]int64 `json:"ms_chang,omitempty"`
	Answer     string           `json:"tra_loi"`
	Label      string           `json:"nhan,omitempty"`
	Unverified []string         `json:"so_chua_doi_chieu,omitempty"`
	Trimmed    []int            `json:"cau_rut_gon,omitempty"`
	Cut        int              `json:"tin_bi_cat"` // số tin trần callback cắt / bỏ (như tin_bị_cắt ở dòng "việc xong")
	TraceID    string           `json:"trace_id,omitempty"`
	Outcome    string           `json:"ket_cuc"`
	Err        string           `json:"loi,omitempty"`
	Callback   int              `json:"callback_status,omitempty"`
	MS         int64            `json:"ms"`
}

type turnFile struct {
	Name   string `json:"ten"`
	Bytes  int    `json:"byte"`
	Runes  int    `json:"ky_tu"`
	Images int    `json:"so_anh"`
	Source string `json:"nguon"` // payload / ngữ cảnh 5 phút / cửa sổ phòng (A4)
	Err    string `json:"loi,omitempty"`
}

// givenLog: id đoạn kho đã đưa model cho một câu của đề (Q = số câu) hoặc cho cả lượt (Q rỗng), đúng thứ tự trong khối.
type givenLog struct {
	Q   string   `json:"cau,omitempty"`
	IDs []string `json:"doan"`
}

type khoLog struct {
	Query string   `json:"cau_tra"`
	Hits  []string `json:"doan"` // "id:điểm"
	Err   string   `json:"loi,omitempty"`
	Tries int      `json:"lan_thu"` // số lần gọi /v1/evidence (> 1: EAIS bận — thường hạn mức dịch vụ phía sau — đã thử lại)
	MS    int64    `json:"ms"`
}

type histLog struct {
	Source   string `json:"nguon"` // db | ram | db-lỗi→ram
	Messages int    `json:"so_tin"`
	Bytes    int    `json:"byte"`
	Err      string `json:"loi,omitempty"`
}

type modelLog struct {
	Purpose   string `json:"muc_dich"`
	Model     string `json:"model"`
	Effort    string `json:"effort,omitempty"`
	System    int    `json:"ky_tu_loi_dan"`
	History   int    `json:"so_tin_lich_su"`
	Images    int    `json:"so_anh"`
	BodyBytes int    `json:"byte_than"`
	Attempts  int    `json:"so_lan"`
	MS        int64  `json:"ms"`
	Answer    int    `json:"ky_tu_tra_loi"`
	Err       string `json:"loi,omitempty"`
}

type turnKey struct{}

func newTurn(in inbound, at time.Time) *turnLog {
	return &turnLog{ID: in.MessageID + "-" + strconv.FormatInt(at.UnixMilli(), 36), MessageID: in.MessageID, Room: in.ConversationID,
		Sender: in.SenderContactID, At: at, Question: in.Question, Stages: map[string]int64{}}
}

func withTurn(ctx context.Context, t *turnLog) context.Context {
	return context.WithValue(ctx, turnKey{}, t)
}

// turnOf: nhật ký lượt của ctx; nil khi không có (test gọi thẳng hàm con) — mọi ghi đi qua do, nil thì bỏ.
func turnOf(ctx context.Context) *turnLog { t, _ := ctx.Value(turnKey{}).(*turnLog); return t }

// do ghi vào nhật ký dưới khoá (lượt từng câu gọi model song song).
func (t *turnLog) do(f func(*turnLog)) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	f(t)
}

// stage cộng thời gian một chặng (ms) vào nhật ký.
func (t *turnLog) stage(name string, since time.Time) {
	t.do(func(t *turnLog) { t.Stages[name] += time.Since(since).Milliseconds() })
}

// writeTurn chốt nhật ký lượt: một dòng tóm tắt ra stderr (không nội dung) và, khi có TURN_LOG_DIR, một dòng JSON vào luot-YYYY-MM-DD.jsonl.
func (b *bridge) writeTurn(t *turnLog, outcome string, start time.Time) {
	t.mu.Lock()
	t.Outcome, t.MS = outcome, time.Since(start).Milliseconds()
	t.Question, t.Answer = traces.Sanitize(t.Question), traces.Sanitize(t.Answer)
	for i := range t.Kho {
		t.Kho[i].Query = traces.Sanitize(t.Kho[i].Query)
	}
	line, err := json.Marshal(t)
	nKho, nDoan := len(t.Kho), 0
	for _, k := range t.Kho {
		nDoan += len(k.Hits)
	}
	b.log.Info("lượt", "id", t.ID, "message_id", t.MessageID, "đường", t.Path, "lý do", t.Why, "số tệp", len(t.Files), "mã từ ảnh", len(t.ImageCodes),
		"số câu tra", nKho, "số đoạn", nDoan, "số lời gọi model", len(t.Models), "số chưa đối chiếu", len(t.Unverified), "câu rút gọn", len(t.Trimmed),
		"ms", t.MS) // không lặp kết cục: đếm kết cục bằng grep dòng "việc xong" (một dòng mỗi việc)
	t.mu.Unlock()
	if b.cfg.TurnLogDir == "" {
		return
	}
	if err == nil {
		b.turnMu.Lock()
		defer b.turnMu.Unlock()
		var f *os.File
		f, err = os.OpenFile(filepath.Join(b.cfg.TurnLogDir, "luot-"+start.Format("2006-01-02")+".jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err == nil {
			_, err = f.Write(append(line, '\n'))
			if cerr := f.Close(); err == nil {
				err = cerr
			}
		}
	}
	if err != nil {
		b.log.Warn("nhật ký lượt", "id", t.ID, "lỗi", err.Error())
	}
}

// messageID: message_id của lượt (log stderr của hàm con); rỗng khi không có nhật ký. Trường không đổi sau newTurn nên đọc không cần khoá.
func (t *turnLog) messageID() string {
	if t == nil {
		return ""
	}
	return t.MessageID
}
