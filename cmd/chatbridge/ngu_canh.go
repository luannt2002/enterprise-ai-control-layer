package main

// Ngữ cảnh phòng đọc từ DB của ứng dụng chat (CHAT_DB_URL, chỉ đọc): payload webhook chỉ mang chữ của tin gọi bot, không mang tệp / ảnh người hỏi vừa
// gửi hay tin họ trả lời vào. Cầu tra theo message_id: tin được trích (reply) và các tin CỦA CHÍNH người hỏi gửi trước đó trong contextWindow, sau câu
// trả lời gần nhất của bot (tin chữ; tệp / ảnh thì không cần mốc — hỏi tiếp về cùng tệp). Tệp / ảnh ⇒ attachments (relation quoted / recent); chữ ⇒ Context.
// shortcut: đọc thẳng bảng messages của ứng dụng chat — khi bên chat gửi attachments / chữ tin trích trong payload thì bỏ đường này.

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	contextWindow   = 5 * time.Minute // tin của người hỏi gửi trong chừng này trước câu gọi bot mới tính
	maxContextTexts = 5               // trần số tin chữ đi kèm
)

// contextSQL: $1 message_id của tin gọi bot, $2 conversation_id (khớp payload — message_id phòng khác thì 0 dòng), $3 cửa sổ (giây). Tin đã thu hồi
// (status 2) không lấy. Tin của bot (participant CONNECTION) là mốc: chỉ lấy tin sau câu trả lời gần nhất của bot.
const contextSQL = `
WITH q AS (
  SELECT tenant_id, conversation_id, message_seq, message_reply_to_seq, sender_participant_id, message_sent_at
  FROM messages WHERE id = $1 AND conversation_id = $2
), moc AS (
  SELECT coalesce(max(m.message_seq), 0) AS seq FROM q JOIN messages m USING (tenant_id, conversation_id)
  JOIN conversation_participants p ON p.tenant_id = m.tenant_id AND p.id = m.sender_participant_id AND p.participant_kind = 'CONNECTION'
  WHERE m.message_seq < q.message_seq
)
SELECT m.id, m.message_content_type, m.message_content, coalesce(m.message_payload->>'url', ''), coalesce(m.message_payload->>'file_name', ''),
       m.message_sent_at, coalesce(m.message_seq = q.message_reply_to_seq, false) -- tin không trả lời ai: reply_to NULL
FROM q CROSS JOIN moc JOIN messages m ON m.tenant_id = q.tenant_id AND m.conversation_id = q.conversation_id AND m.message_status = 1
WHERE m.message_seq = q.message_reply_to_seq
   OR (m.sender_participant_id = q.sender_participant_id AND m.message_seq < q.message_seq
       AND (m.message_content_type <> 'text' OR m.message_seq > moc.seq)
       AND m.message_sent_at >= q.message_sent_at - make_interval(secs => $3))
ORDER BY m.message_seq DESC LIMIT 12` // mới nhất trước: trần cắt tin cũ

// openChatDB mở pool chỉ đọc (default_transaction_read_only) tới DB ứng dụng chat; dsn rỗng = tắt.
func openChatDB(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	if dsn == "" {
		return nil, nil
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 2
	cfg.ConnConfig.RuntimeParams["default_transaction_read_only"] = "on"
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = "5000"
	return pgxpool.NewWithConfig(ctx, cfg)
}

// enrich bổ sung attachments / Context cho lượt từ DB ứng dụng chat. Payload đã mang attachments thì giữ nguyên (bên chat biết rõ hơn). Lỗi DB: log,
// lượt đi tiếp như trước (không mất câu hỏi).
func (b *bridge) enrich(ctx context.Context, in *inbound) {
	if b.db == nil || len(in.Attachments) > 0 {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rows, err := b.db.Query(ctx, contextSQL, in.MessageID, in.ConversationID, contextWindow.Seconds())
	if err != nil {
		b.log.Warn("ngữ cảnh", "message_id", in.MessageID, "lỗi", err.Error())
		return
	}
	var (
		id, kind, text, u, name string
		at                      time.Time
		quoted                  bool
	)
	_, err = pgx.ForEachRow(rows, []any{&id, &kind, &text, &u, &name, &at, &quoted}, func() error {
		rel := "recent"
		if quoted {
			rel = "quoted"
		}
		switch {
		case (kind == "file" || kind == "image") && u != "" && len(in.Attachments) < maxAttachments:
			a := attachment{MessageID: id, Kind: kind, Relation: rel, URL: u, FileName: name, SentAt: at.UTC().Format(time.RFC3339)}
			if kind == "image" {
				a.FileName = ""
			}
			if a.validate() == nil {
				in.Attachments = append(in.Attachments, a)
			}
		case kind == "text" && text != "" && id != in.MessageID:
			in.Context = append(in.Context, text)
		}
		return nil
	})
	if err != nil {
		b.log.Warn("ngữ cảnh", "message_id", in.MessageID, "lỗi", err.Error())
	}
	slices.Reverse(in.Context) // về thứ tự gửi (cũ → mới); attachments do imageURLs / fileAttachments tự xếp
	if n := len(in.Context); n > maxContextTexts {
		in.Context = in.Context[n-maxContextTexts:]
	}
	if in.SentAt.IsZero() && len(in.Attachments)+len(in.Context) > 0 {
		in.SentAt = time.Now() // attachments recent so theo SentAt (imageURLs, fileAttachments)
	}
	b.log.Info("ngữ cảnh", "message_id", in.MessageID, "tệp/ảnh", len(in.Attachments), "tin chữ", len(in.Context))
}

// Lịch sử phòng (A3) và tệp đề theo phòng (A4) — cũng đọc DB ứng dụng chat, chỉ đọc. Interface để test thay bằng kho giả (khởi động lại cầu = bridge
// mới đọc cùng kho).
type roomStore interface {
	// history: tối đa limit tin gần nhất của phòng trước tin gọi bot, trong 24 giờ, cũ → mới.
	history(ctx context.Context, in inbound, limit int) ([]roomMsg, error)
	// files: tối đa maxAttachments tệp (kind file) CỦA CHÍNH người hỏi gửi trước tin gọi bot trong window, mới → cũ.
	files(ctx context.Context, in inbound, window time.Duration) ([]attachment, error)
}

// roomMsg: một tin của phòng. Bot = tin của tài khoản bot (participant CONNECTION); Sender = mã liên hệ của người gửi (như sender_contact_id của webhook).
type roomMsg struct {
	Bot                          bool
	Sender, Kind, Text, FileName string
}

// historySQL: $1 message_id tin gọi bot, $2 conversation_id (khớp payload), $3 số tin. Tenant lấy từ chính tin gọi bot, không từ payload.
const historySQL = `
WITH q AS (
  SELECT tenant_id, conversation_id, message_seq, message_sent_at FROM messages WHERE id = $1 AND conversation_id = $2
)
SELECT p.participant_kind = 'CONNECTION', coalesce(p.provider_contact_id::text, ''), m.message_content_type, coalesce(m.message_content, ''),
       coalesce(m.message_payload->>'file_name', '')
FROM q JOIN messages m ON m.tenant_id = q.tenant_id AND m.conversation_id = q.conversation_id AND m.message_status = 1
JOIN conversation_participants p ON p.tenant_id = m.tenant_id AND p.id = m.sender_participant_id
WHERE m.message_seq < q.message_seq AND m.message_sent_at >= q.message_sent_at - interval '24 hours'
ORDER BY m.message_seq DESC LIMIT $3`

// roomFilesSQL: $1 message_id, $2 conversation_id, $3 cửa sổ (giây). Tệp của chính người gửi tin gọi bot.
const roomFilesSQL = `
WITH q AS (
  SELECT tenant_id, conversation_id, message_seq, sender_participant_id, message_sent_at FROM messages WHERE id = $1 AND conversation_id = $2
)
SELECT m.id, coalesce(m.message_payload->>'url', ''), coalesce(m.message_payload->>'file_name', ''), m.message_sent_at
FROM q JOIN messages m ON m.tenant_id = q.tenant_id AND m.conversation_id = q.conversation_id AND m.message_status = 1
WHERE m.sender_participant_id = q.sender_participant_id AND m.message_content_type = 'file' AND m.message_seq < q.message_seq
  AND m.message_sent_at >= q.message_sent_at - make_interval(secs => $3)
ORDER BY m.message_seq DESC LIMIT 4`

type pgRoom struct{ db *pgxpool.Pool }

func (p pgRoom) history(ctx context.Context, in inbound, limit int) ([]roomMsg, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rows, err := p.db.Query(ctx, historySQL, in.MessageID, in.ConversationID, limit)
	if err != nil {
		return nil, err
	}
	var out []roomMsg
	var m roomMsg
	_, err = pgx.ForEachRow(rows, []any{&m.Bot, &m.Sender, &m.Kind, &m.Text, &m.FileName}, func() error { out = append(out, m); return nil })
	slices.Reverse(out)
	return out, err
}

func (p pgRoom) files(ctx context.Context, in inbound, window time.Duration) ([]attachment, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rows, err := p.db.Query(ctx, roomFilesSQL, in.MessageID, in.ConversationID, window.Seconds())
	if err != nil {
		return nil, err
	}
	var out []attachment
	var id, u, name string
	var at time.Time
	_, err = pgx.ForEachRow(rows, []any{&id, &u, &name, &at}, func() error {
		a := attachment{MessageID: id, Kind: "file", Relation: "recent", URL: u, FileName: name, SentAt: at.UTC().Format(time.RFC3339)}
		if a.validate() == nil {
			out = append(out, a)
		}
		return nil
	})
	return out, err
}

// historyMessages đổi tin phòng thành lịch sử gửi model: tin bot = assistant, tin người = user có nhãn [người <mã>] (đã vô hiệu nhãn giả), tệp / ảnh thành
// "[tệp «tên»]" / "[ảnh]"; các tin liền nhau cùng vai gộp một. Tin có chuỗi giống bí mật bị bỏ (như lịch sử RAM). Giữ các tin MỚI nhất trong trần
// maxHistoryBytes. Trả lịch sử và số tin phòng đã dùng.
func historyMessages(ms []roomMsg) ([]chatMessage, int) {
	var out []chatMessage
	used, size := 0, 0
	for i := len(ms) - 1; i >= 0; i-- {
		m := ms[i]
		text := strings.TrimSpace(m.Text)
		switch m.Kind {
		case "text":
		case "file":
			text = "[tệp «" + m.FileName + "»]"
		case "image":
			text = "[ảnh]"
		default:
			text = "[" + m.Kind + "]"
		}
		if text == "" || looksSecret(text) {
			continue
		}
		role := "user"
		if m.Bot {
			role, text = "assistant", defuse(text)
		} else {
			text = "[người " + m.Sender + "] " + defuse(text)
		}
		if size += len(text); size > maxHistoryBytes {
			break
		}
		used++
		if len(out) > 0 && out[0].Role == role {
			out[0].Content = text + "\n" + out[0].Content
			continue
		}
		out = append([]chatMessage{{Role: role, Content: text}}, out...)
	}
	return out, used
}
