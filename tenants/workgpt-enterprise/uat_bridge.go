package workgpt

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/data/entityresolution"
	"github.com/luannt2002/enterprise-ai-control-layer/data/sourceoftruth"
)

const TenantID contracts.TenantID = "workgpt-corp"

type UATSnapshot struct {
	Entities         []entityresolution.Entity
	Facts            []sourceoftruth.Fact
	CallSampleDay    time.Time
	CallCustomerKey  string
	CallExpectedSec  int
	MsgSampleDay     time.Time
	MsgBotKey        string
	MsgExpectedCount int
	OtherCustomerKey string
}

func makeAliases(texts ...string) []entityresolution.Alias {
	out := make([]entityresolution.Alias, 0, len(texts))
	for _, t := range texts {
		out = append(out, entityresolution.Alias{Text: t, Source: "workgpt_uat"})
	}
	return out
}

func ExtractFromUAT(ctx context.Context, uatDSN string) (UATSnapshot, error) {
	connCfg, err := pgx.ParseConfig(uatDSN)
	if err != nil {
		return UATSnapshot{}, fmt.Errorf("parse uat dsn: %w", err)
	}
	connCfg.RuntimeParams["default_transaction_read_only"] = "on"

	conn, err := pgx.ConnectConfig(ctx, connCfg)
	if err != nil {
		return UATSnapshot{}, fmt.Errorf("connect uat (read-only): %w", err)
	}
	defer conn.Close(ctx)

	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	var snap UATSnapshot
	seenEntity := map[string]bool{}
	addEntity := func(e entityresolution.Entity) {
		if seenEntity[e.ID] {
			return
		}
		seenEntity[e.ID] = true
		snap.Entities = append(snap.Entities, e)
	}

	// 1. Trích toàn bộ khách hàng từ zalo_workgpt_customer (ẩn danh PII).
	rows, err := conn.Query(ctx, `
		SELECT id, COALESCE(NULLIF(trim(user_name), ''), 'Customer-' || id::text)
		FROM zalo_workgpt_customer
		ORDER BY id ASC
	`)
	if err != nil {
		return UATSnapshot{}, fmt.Errorf("query zalo_workgpt_customer: %w", err)
	}
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return UATSnapshot{}, err
		}
		key := fmt.Sprintf("CID-%04d", id)
		addEntity(entityresolution.Entity{
			ID:      key,
			Type:    "customer",
			Key:     key,
			Name:    fmt.Sprintf("Khách hàng %s (%s)", key, strings.TrimSpace(name)),
			Aliases: makeAliases(key, fmt.Sprintf("CID-%d", id), fmt.Sprintf("khách %d", id)),
		})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return UATSnapshot{}, err
	}

	// 2. Trích toàn bộ bot từ zalo_workgpt_bot.
	rows, err = conn.Query(ctx, `
		SELECT id, COALESCE(NULLIF(trim(name), ''), 'Bot-' || id::text)
		FROM zalo_workgpt_bot
		ORDER BY id ASC
	`)
	if err != nil {
		return UATSnapshot{}, fmt.Errorf("query zalo_workgpt_bot: %w", err)
	}
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return UATSnapshot{}, err
		}
		key := fmt.Sprintf("BOT-%03d", id)
		addEntity(entityresolution.Entity{
			ID:      key,
			Type:    "bot",
			Key:     key,
			Name:    fmt.Sprintf("Bot %s (%s)", key, strings.TrimSpace(name)),
			Aliases: makeAliases(key, fmt.Sprintf("BOT-%d", id), fmt.Sprintf("bot %d", id)),
		})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return UATSnapshot{}, err
	}

	// 3. Trích toàn bộ tổng thời lượng gọi theo ngày từ callcenter_cdrs.
	rows, err = conn.Query(ctx, `
		SELECT customer_id, (started_at AT TIME ZONE 'Asia/Ho_Chi_Minh')::date AS day, SUM(duration_sec)::int AS total_sec
		FROM callcenter_cdrs
		WHERE customer_id IS NOT NULL AND duration_sec > 0 AND started_at IS NOT NULL
		GROUP BY customer_id, (started_at AT TIME ZONE 'Asia/Ho_Chi_Minh')::date
		ORDER BY day DESC, total_sec DESC
	`)
	if err != nil {
		return UATSnapshot{}, fmt.Errorf("query callcenter_cdrs: %w", err)
	}
	for rows.Next() {
		var cid, totalSec int
		var day time.Time
		if err := rows.Scan(&cid, &day, &totalSec); err != nil {
			rows.Close()
			return UATSnapshot{}, err
		}
		key := fmt.Sprintf("CID-%04d", cid)
		addEntity(entityresolution.Entity{
			ID:      key,
			Type:    "customer",
			Key:     key,
			Name:    fmt.Sprintf("Khách hàng %s", key),
			Aliases: makeAliases(key, fmt.Sprintf("CID-%d", cid), fmt.Sprintf("khách %d", cid)),
		})
		occurred := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
		dayStr := occurred.Format("2006-01-02")
		factID := fmt.Sprintf("cdr-%d-%s", cid, dayStr)
		snap.Facts = append(snap.Facts, sourceoftruth.Fact{
			ID:         factID,
			Metric:     "callcenter_duration_sec",
			EntityID:   key,
			OccurredOn: occurred,
			Value:      contracts.Value{Kind: contracts.ValueQuantity, Number: strconv.Itoa(totalSec), Unit: "sec"},
			Source: sourceoftruth.Observation{
				ID:         "obs-" + factID,
				SourceType: "callcenter_cdrs",
				SourceRef:  fmt.Sprintf("uat:callcenter_cdrs:%d:%s", cid, dayStr),
				Raw:        fmt.Sprintf("callcenter_cdrs %s %s = %d sec", key, dayStr, totalSec),
				ObservedAt: occurred,
			},
		})
		if snap.CallCustomerKey == "" {
			snap.CallCustomerKey = key
			snap.CallSampleDay = occurred
			snap.CallExpectedSec = totalSec
		} else if snap.OtherCustomerKey == "" && key != snap.CallCustomerKey {
			snap.OtherCustomerKey = key
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return UATSnapshot{}, err
	}

	// 4. Trích toàn bộ sản lượng tin nhắn Zalo theo bot + ngày từ zalo_workgpt_messages (92,841 tin nhắn).
	rows, err = conn.Query(ctx, `
		SELECT row_bot_id, time::date AS day, COUNT(*)::int AS msg_count
		FROM zalo_workgpt_messages
		WHERE row_bot_id IS NOT NULL AND time IS NOT NULL
		GROUP BY row_bot_id, time::date
		ORDER BY day DESC, msg_count DESC
	`)
	if err != nil {
		return UATSnapshot{}, fmt.Errorf("query zalo_workgpt_messages: %w", err)
	}
	for rows.Next() {
		var botID, msgCount int
		var day time.Time
		if err := rows.Scan(&botID, &day, &msgCount); err != nil {
			rows.Close()
			return UATSnapshot{}, err
		}
		key := fmt.Sprintf("BOT-%03d", botID)
		addEntity(entityresolution.Entity{
			ID:      key,
			Type:    "bot",
			Key:     key,
			Name:    fmt.Sprintf("Bot %s", key),
			Aliases: makeAliases(key, fmt.Sprintf("BOT-%d", botID), fmt.Sprintf("bot %d", botID)),
		})
		occurred := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
		dayStr := occurred.Format("2006-01-02")
		factID := fmt.Sprintf("zalo-msg-%d-%s", botID, dayStr)
		snap.Facts = append(snap.Facts, sourceoftruth.Fact{
			ID:         factID,
			Metric:     "zalo_messages_count",
			EntityID:   key,
			OccurredOn: occurred,
			Value:      contracts.Value{Kind: contracts.ValueQuantity, Number: strconv.Itoa(msgCount), Unit: "msg"},
			Source: sourceoftruth.Observation{
				ID:         "obs-" + factID,
				SourceType: "zalo_messages",
				SourceRef:  fmt.Sprintf("uat:zalo_workgpt_messages:%d:%s", botID, dayStr),
				Raw:        fmt.Sprintf("zalo_workgpt_messages %s %s = %d msg", key, dayStr, msgCount),
				ObservedAt: occurred,
			},
		})
		if snap.MsgBotKey == "" {
			snap.MsgBotKey = key
			snap.MsgSampleDay = occurred
			snap.MsgExpectedCount = msgCount
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return UATSnapshot{}, err
	}

	if snap.OtherCustomerKey == "" {
		for _, e := range snap.Entities {
			if e.Type == "customer" && e.ID != snap.CallCustomerKey {
				snap.OtherCustomerKey = e.ID
				break
			}
		}
	}

	return snap, nil
}
