package main

import (
	"context"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
	"github.com/luannt2002/enterprise-ai-control-layer/platform/pgstore"
)

var gapOutcomes = []string{string(contracts.OutcomeInsufficientEvidence), string(contracts.OutcomeOutOfScope), string(contracts.OutcomeSourceConflict)}

const heldMarker = " giữ lại: "

const heldColumn = "giữ lại"

type gapRow struct {
	day, outcome, intent, question string
	held                           bool
}

func cmdGaps(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	st, tctx, _, tenantID, ok := traceOpen(ctx, "gaps", args, stderr, 0)
	if !ok {
		return 2
	}
	defer st.Close()
	total, rows, err := readGaps(tctx, st)
	if err != nil {
		fmt.Fprintln(stderr, "đọc vết lỗi:", traces.Sanitize(err.Error()))
		return 1
	}
	if total == 0 {
		fmt.Fprintf(stderr, "tenant %s chưa có lượt hỏi nào trong kho vết\n", tenantID)
		return 1
	}
	fmt.Fprint(stdout, gapReport(tenantID, total, rows))
	return 0
}

func readGaps(ctx context.Context, st *pgstore.Store) (int, []gapRow, error) {
	tx, err := st.BeginTenantTx(ctx)
	if err != nil {
		return 0, nil, err
	}
	defer tx.Rollback(ctx)
	tool := string(contracts.RouteTool)
	var total int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM decision_records WHERE route <> $1`, tool).Scan(&total); err != nil {
		return 0, nil, err
	}
	rows, err := tx.Query(ctx, `
		SELECT day, outcome, intent, question, held
		FROM (
			SELECT left(decision->>'now', 10) AS day, outcome, intent, question,
				EXISTS (
					SELECT 1 FROM jsonb_array_elements(steps) s
					WHERE s->>'stage' = $4 AND s->>'reason' LIKE '%' || $2 || '%'
				) AS held
			FROM decision_records
			WHERE route <> $3
		) r
		WHERE outcome = ANY($1) OR held
		ORDER BY day, question`,
		gapOutcomes, heldMarker, tool, traces.StageContext)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	var out []gapRow
	for rows.Next() {
		var g gapRow
		if err := rows.Scan(&g.day, &g.outcome, &g.intent, &g.question, &g.held); err != nil {
			return 0, nil, err
		}
		out = append(out, g)
	}
	return total, out, rows.Err()
}

func gapReport(tenantID string, total int, rows []gapRow) string {
	var s strings.Builder
	gaps, held := 0, 0
	for _, r := range rows {
		if slices.Contains(gapOutcomes, r.outcome) {
			gaps++
		}
		if r.held {
			held++
		}
	}
	fmt.Fprintf(&s, "LỖ HỔNG KHO · tenant %s · %d / %d lượt hỏi chưa trả lời được từ kho (%s) · %d lượt có bản tài liệu bị cổng nạp giữ\n",
		tenantID, gaps, total, strings.Join(gapOutcomes, " / "), held)
	s.WriteString("Ngày theo đồng hồ của lượt (giờ tenant ghi trong vết). Cột \"" + heldColumn + "\" đếm chồng lên cột kết cục.\n")
	cols := append(append([]string(nil), gapOutcomes...), heldColumn)
	table := func(title, head string, key func(gapRow) string) {
		count := map[string]map[string]int{}
		for _, r := range rows {
			k := key(r)
			if count[k] == nil {
				count[k] = map[string]int{}
			}
			count[k][r.outcome]++
			if r.held {
				count[k][heldColumn]++
			}
		}
		keys := make([]string, 0, len(count))
		for k := range count {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		fmt.Fprintf(&s, "\n%s\n%s\t%s\n", title, head, strings.Join(cols, "\t"))
		for _, k := range keys {
			s.WriteString(k)
			for _, c := range cols {
				fmt.Fprintf(&s, "\t%d", count[k][c])
			}
			s.WriteString("\n")
		}
	}
	table("THEO NGÀY", "ngày", func(r gapRow) string { return r.day })
	table("THEO CHỦ ĐỀ (ý định S4 của lượt; \"-\" = luật không nhận ra ý định)", "chủ đề", func(r gapRow) string { return orDash(r.intent) })

	type q struct{ outcome, topic, text string }
	seen := map[q]int{}
	for _, r := range rows {
		o := r.outcome
		if r.held {
			o += " · " + heldColumn
		}
		seen[q{o, orDash(r.intent), r.question}]++
	}
	list := make([]q, 0, len(seen))
	for k := range seen {
		list = append(list, k)
	}
	sort.Slice(list, func(i, j int) bool {
		if seen[list[i]] != seen[list[j]] {
			return seen[list[i]] > seen[list[j]]
		}
		return list[i].text+list[i].outcome < list[j].text+list[j].outcome
	})
	s.WriteString("\nCÂU HỎI (đã qua bộ che của vết)\nsố lượt\tkết cục\tchủ đề\tcâu hỏi\n")
	for _, k := range list {
		fmt.Fprintf(&s, "%d\t%s\t%s\t%s\n", seen[k], k.outcome, k.topic, k.text)
	}
	return s.String()
}
