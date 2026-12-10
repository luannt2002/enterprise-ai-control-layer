package commands

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func reclassified(outs []Outcome) int {
	n := 0
	for _, o := range outs {
		if len(o.Steps) > stWrite && slices.ContainsFunc(o.Steps[stWrite].Output, func(s string) bool { return strings.HasPrefix(s, "phân loại lại") }) {
			n++
		}
	}
	return n
}

func TestPGA01SendChangeSequential(t *testing.T) {
	w := newPGWorld(t)
	p, r := w.user("p-1", "director", ""), req(1, "EX-03", day1)

	o1 := w.run(p, r)
	tk := wantDone(t, o1, false)
	assertSteps(t, o1, "")
	if tk.Diff != "68" || tk.Left.Value != "3850" || tk.Right.Value != "3782" || tk.Left.Unit != "L" || tk.Right.Unit != "L" {
		t.Fatalf("giá trị phiếu sai: %+v", tk)
	}
	o2 := w.run(p, r)
	tk2 := wantDone(t, o2, true)
	if tk2.ID != tk.ID || tk2.Diff != "68" {
		t.Fatalf("phát lại phải trả cùng phiếu: %+v và %+v", tk, tk2)
	}
	assertSteps(t, o2, "")
	w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1, replayed: 1})
	w.counters(1, 1)
}

func TestPGA02SendChangeLineThoiF7(t *testing.T) {
	w := newPGWorld(t)
	const n = 6
	var prs []contracts.Principal
	var reqs []Request
	for range n {
		prs, reqs = append(prs, w.user("p-1", "director", "")), append(reqs, req(2, "EX-03", day1))
	}
	outs := w.race(prs, reqs)
	ids, fresh := map[string]bool{}, 0
	for _, o := range outs {
		tk := wantDone(t, o, o.Result.Replayed)
		ids[tk.ID] = true
		if !o.Result.Replayed {
			fresh++
		}
	}
	if len(ids) != 1 || fresh != 1 {
		t.Fatalf("muốn đúng 1 mã phiếu và đúng 1 lần replayed=false, được %d mã, %d lần mới", len(ids), fresh)
	}
	if got := reclassified(outs); got != n-1 {
		t.Fatalf("muốn %d lượt thua đi qua đường phân loại lại sau 23505 của PG, được %d (ca đua không chạm chốt chống trùng)", n-1, got)
	}
	w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1, replayed: n - 1})
	w.counters(n, n-1)
}

func TestPGA02bDuaDifferentNoiValidF7(t *testing.T) {
	w := newPGWorld(t)
	prs := []contracts.Principal{w.user("p-1", "director", ""), w.user("p-1", "director", ""), w.user("p-1", "director", "")}
	reqs := []Request{req(3, "EX-03", day1), req(3, "EX-04", day1), req(3, "EX-05", day1)}
	outs := w.race(prs, reqs)
	done, reused := 0, 0
	for _, o := range outs {
		switch o.Result.ReasonCode {
		case "":
			wantDone(t, o, false)
			done++
		case ReasonIdempotencyKeyReused:
			wantFail(t, o, StatusFailed, ReasonIdempotencyKeyReused)
			reused++
		default:
			t.Fatalf("kết quả ngoài {DONE, IDEMPOTENCY_KEY_REUSED}: %+v (cause=%v)", o.Result, o.Cause)
		}
	}
	if done != 1 || reused != 2 {
		t.Fatalf("muốn DONE=1 IDEMPOTENCY_KEY_REUSED=2, được %d và %d", done, reused)
	}
	if got := reclassified(outs); got != 2 {
		t.Fatalf("muốn 2 lượt thua đi qua đường phân loại lại sau 23505 của khoá chính sổ lệnh, được %d", got)
	}
	w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1, refused: 2})
}

func TestPGA03SameKeyDifferentNoiValid(t *testing.T) {
	for name, second := range map[string]Request{"khác máy": req(4, "EX-04", day1), "khác ngày": req(4, "EX-03", day2)} {
		t.Run(name, func(t *testing.T) {
			w := newPGWorld(t)
			p := w.user("p-1", "director", "")
			first := wantDone(t, w.run(p, req(4, "EX-03", day1)), false)
			o := w.run(p, second)
			wantFail(t, o, StatusFailed, ReasonIdempotencyKeyReused)
			assertSteps(t, o, "C4b")
			if ids := w.env.ticketIDs(w.tenant); len(ids) != 1 || ids[0] != first.ID {
				t.Fatalf("phiếu cũ phải nguyên vẹn: %v", ids)
			}
			w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1, refused: 1})
		})
	}
}

func TestPGA04DifferentKeySameViecSequential(t *testing.T) {
	w := newPGWorld(t)
	p := w.user("p-1", "director", "")
	first := wantDone(t, w.run(p, req(5, "EX-03", day1)), false)
	o := w.run(p, req(6, "EX-03", day1))
	wantFail(t, o, StatusFailed, ReasonDuplicateOpenTicket)
	if tk := o.Result.Ticket; tk == nil || tk.ID != first.ID || tk.Status != TicketOpen {
		t.Fatalf("phải trả mã và trạng thái phiếu cũ: %+v", tk)
	}
	assertSteps(t, o, "C5")
	w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1, refused: 1})
	w.counters(1, 1)
	if n := w.env.auditRows(w.tenant, AuditRefused, ReasonDuplicateOpenTicket, "p-1"); n != 1 {
		t.Fatalf("audit REFUSED DUPLICATE_OPEN_TICKET = %d, muốn 1", n)
	}
}

func TestPGA04bDuaDifferentKeyF7(t *testing.T) {
	w := newPGWorld(t)
	const n = 6
	var prs []contracts.Principal
	var reqs []Request
	for i := range n {
		prs, reqs = append(prs, w.user("p-1", "director", "")), append(reqs, req(10+i, "EX-03", day1))
	}
	outs := w.race(prs, reqs)
	var winner string
	done, dup := 0, 0
	for _, o := range outs {
		if o.Result.Status == StatusDone {
			winner = wantDone(t, o, false).ID
			done++
		}
	}
	for _, o := range outs {
		if o.Result.Status == StatusDone {
			continue
		}
		wantFail(t, o, StatusFailed, ReasonDuplicateOpenTicket)
		if o.Result.Ticket == nil || o.Result.Ticket.ID != winner {
			t.Fatalf("bên thua phải nhận mã phiếu của lần thắng %s: %+v (cause=%v)", winner, o.Result.Ticket, o.Cause)
		}
		dup++
	}
	if done != 1 || dup != n-1 {
		t.Fatalf("muốn DONE=1 DUPLICATE_OPEN_TICKET=%d, được %d và %d", n-1, done, dup)
	}
	if got := reclassified(outs); got != n-1 {
		t.Fatalf("muốn %d lượt thua đi qua đường phân loại lại sau 23505 của chỉ mục duy nhất từng phần, được %d", n-1, got)
	}
	w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1, refused: n - 1})
}

func TestPGA05NguoiGoiDifferentSameKey(t *testing.T) {
	w := newPGWorld(t)
	first := wantDone(t, w.run(w.user("p-1", "director", ""), req(7, "EX-03", day1)), false)
	o := w.run(w.user("p-2", "accountant", ""), req(7, "EX-03", day1))
	wantFail(t, o, StatusFailed, ReasonDuplicateOpenTicket)
	if o.Result.Replayed || o.Result.Ticket == nil || o.Result.Ticket.ID != first.ID {
		t.Fatalf("không được phát lại kết quả của người kia: %+v", o.Result)
	}
	if n := w.env.auditRows(w.tenant, AuditExecuted, "", "p-1"); n != 1 {
		t.Fatalf("EXECUTED của p-1 = %d, muốn 1", n)
	}
	if n := w.env.auditRows(w.tenant, AuditRefused, ReasonDuplicateOpenTicket, "p-2"); n != 1 {
		t.Fatalf("REFUSED của p-2 = %d, muốn 1", n)
	}
	w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1, refused: 1})
}

func TestPGA06TwoTenantSameKey(t *testing.T) {
	w := newPGWorld(t)
	tb, pb := w.other()
	pa := w.user("p-1", "director", "")
	pbUser := contracts.Principal{ID: "p-1", TenantID: tb, Kind: contracts.PrincipalUser, Roles: []string{"director"}}
	r := req(8, "EX-03", day1)
	ta := wantDone(t, w.run(pa, r), false)
	tbk := wantDone(t, pb.Run(ctxOf(tb), pbUser, r), false)
	if ta.ID == tbk.ID {
		t.Fatalf("hai tenant phải có hai phiếu khác nhau")
	}
	w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1})
	w.check(tb, want{tickets: 1, ledger: 1, executed: 1})
	st, err := w.env.pg.ReadBack(ctxOf(tb), "p-1", r.CommandID, ta.ID)
	if err != nil || len(st.Tickets) != 0 {
		t.Fatalf("tenant B không được thấy phiếu của tenant A: %+v, %v", st.Tickets, err)
	}
}

func TestPGA19F1BeforeWhenOpenGiaoDich(t *testing.T) {
	w := newPGWorld(t)
	w.probe.f1 = 1
	p, r := w.user("p-1", "director", ""), req(70, "EX-03", day1)
	o := w.run(p, r)
	wantFail(t, o, StatusFailed, ReasonStoreUnavailable)
	assertSteps(t, o, "C6")
	w.check(w.tenant, want{})
	w.counters(1, 0)
	wantDone(t, w.run(p, r), false)
	w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1})
}

func TestPGA20F2ErrorInsertAuditCancelCaseThreeLine(t *testing.T) {
	w := newPGWorld(t)
	w.env.pg.failAuditInsertTimes(1)
	p, r := w.user("p-1", "director", ""), req(71, "EX-03", day1)
	o := w.run(p, r)
	wantFail(t, o, StatusFailed, ReasonStoreUnavailable)
	assertSteps(t, o, "C6")
	w.check(w.tenant, want{})
	if n := w.env.countWhere("discrepancy_tickets", w.tenant, ""); n != 0 {
		t.Fatalf("phiếu mồ côi sau rollback: %d", n)
	}
	wantDone(t, w.run(p, r), false)
	w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1})
}

func TestPGA21TimeoutAfterWhenWrite(t *testing.T) {
	t.Run("F3 mất ack", func(t *testing.T) {
		w := newPGWorld(t)
		w.probe.f3 = 1
		p, r := w.user("p-1", "director", ""), req(72, "EX-03", day1)
		o := w.run(p, r)
		wantFail(t, o, StatusUnknown, ReasonCommitUnknown)
		assertSteps(t, o, "C6")
		w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1})
		stored := w.onlyTicketID()
		again := wantDone(t, w.run(p, r), true)
		if again.ID != stored {
			t.Fatalf("gửi lại phải phát lại đúng phiếu đã commit: %s và %s", again.ID, stored)
		}
		w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1, replayed: 1})
	})
	t.Run("F4 mất phản hồi, dựng pipeline mới", func(t *testing.T) {
		w := newPGWorld(t)
		p, r := w.user("p-1", "director", ""), req(73, "EX-03", day1)
		_ = w.run(p, r)
		w.restart()
		first := w.onlyTicketID()
		again := wantDone(t, w.run(p, r), true)
		if again.ID != first {
			t.Fatalf("sau khởi động lại vẫn phải phát lại đúng phiếu: %s và %s", again.ID, first)
		}
		w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1, replayed: 1})
	})
}

func TestPGA22CommitDenMuon(t *testing.T) {
	t.Run("commit đến trước lần gửi lại", func(t *testing.T) {
		w := newPGWorld(t)
		w.probe.f5 = 1
		p, r := w.user("p-1", "director", ""), req(74, "EX-03", day1)
		wantFail(t, w.run(p, r), StatusUnknown, ReasonCommitUnknown)
		w.check(w.tenant, want{})
		w.probe.releaseDelayed()
		w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1})
		wantDone(t, w.run(p, r), true)
		w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1, replayed: 1})
	})
	t.Run("commit đến sau lần gửi lại", func(t *testing.T) {
		w := newPGWorld(t)
		w.probe.f5 = 1
		p, r := w.user("p-1", "director", ""), req(75, "EX-03", day1)
		wantFail(t, w.run(p, r), StatusUnknown, ReasonCommitUnknown)
		wantDone(t, w.run(p, r), false)
		w.probe.releaseDelayed()
		w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1})
	})
}

func TestPGA23ReplayHong(t *testing.T) {
	t.Run("F6 lỗi khi đọc lại", func(t *testing.T) {
		w := newPGWorld(t)
		p := w.user("p-1", "director", "")
		w.probe.f6fail = 1
		r := req(76, "EX-03", day1)
		o := w.run(p, r)
		wantFail(t, o, StatusUnknown, ReasonReadbackUnavailable)
		assertSteps(t, o, "C7")
		w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1})
		wantDone(t, w.run(p, r), true)
	})
	for _, mode := range []string{"missing", "diff"} {
		t.Run("F6 đọc lại lệch: "+mode, func(t *testing.T) {
			w := newPGWorld(t)
			w.probe.f6stale, w.probe.staleMode = 1, mode
			o := w.run(w.user("p-1", "director", ""), req(77, "EX-03", day1))
			wantFail(t, o, StatusUnknown, ReasonVerifyMismatch)
			assertSteps(t, o, "C7")
			w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1, verifyFailed: 1})
		})
	}

	for _, mode := range []string{"audit-fp", "audit-trace", "audit-roles", "audit-reason", "audit-scope", "audit-pack", "audit-code", "audit-cmd",
		"audit-subject", "audit-metric"} {
		t.Run("F6 audit EXECUTED lệch: "+mode, func(t *testing.T) {
			w := newPGWorld(t)
			w.probe.f6stale, w.probe.staleMode = 1, mode
			o := w.run(w.user("p-1", "director", ""), req(79, "EX-03", day1))
			wantFail(t, o, StatusUnknown, ReasonVerifyMismatch)
			w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1, verifyFailed: 1})
		})
	}
	for _, mode := range []string{"missing", "subject"} {
		t.Run("phát lại cũng đọc lại: "+mode, func(t *testing.T) {
			w := newPGWorld(t)
			p, r := w.user("p-1", "director", ""), req(78, "EX-03", day1)
			wantDone(t, w.run(p, r), false)
			w.probe.f6stale, w.probe.staleMode = 1, mode
			wantFail(t, w.run(p, r), StatusUnknown, ReasonVerifyMismatch)
			w.check(w.tenant, want{tickets: 1, ledger: 1, executed: 1, verifyFailed: 1})
		})
	}
}

func TestPGBaoDuaKeepsInvariant(t *testing.T) {
	const rounds = 4
	for round := range rounds {
		w := newPGWorld(t)
		key, day := []string{"EX-03", "EX-04", "EX-05", "EX-08"}[round], day1

		reqs := []Request{
			req(100, key, day), req(100, key, day), req(100, key, day),
			req(100, "EX-10", day), req(100, "EX-09", day),
			req(101, key, day), req(102, key, day), req(103, key, day),
		}
		var prs []contracts.Principal
		for range reqs {
			prs = append(prs, w.user("p-1", "director", ""))
		}
		outs := w.race(prs, reqs)
		doneIDs := map[string]bool{}
		for i, o := range outs {
			switch o.Result.ReasonCode {
			case "":
				doneIDs[o.Result.Ticket.ID] = true
			case ReasonIdempotencyKeyReused, ReasonDuplicateOpenTicket:
			default:
				t.Fatalf("vòng %d lời gọi %d: kết cục ngoài dự kiến %s/%s (cause=%v)", round, i, o.Result.Status, o.Result.ReasonCode, o.Cause)
			}
		}
		ids := w.env.ticketIDs(w.tenant)
		if n := w.env.openTickets(w.tenant); n != len(ids) || n > 3 {
			t.Fatalf("vòng %d: %d phiếu OPEN, %d dòng phiếu", round, n, len(ids))
		}

		var dupTickets, dupLedger int
		if err := w.env.admin.QueryRow(t.Context(), `
			SELECT (SELECT count(*) FROM (SELECT 1 FROM discrepancy_tickets WHERE tenant_id = $1 AND status = 'OPEN'
			          GROUP BY subject_key, metric, day HAVING count(*) > 1) x),
			       (SELECT count(*) FROM (SELECT 1 FROM commands WHERE tenant_id = $1 GROUP BY caller_id, command_id HAVING count(*) > 1) y)`,
			string(w.tenant)).Scan(&dupTickets, &dupLedger); err != nil {
			t.Fatal(err)
		}
		if dupTickets != 0 || dupLedger != 0 {
			t.Fatalf("vòng %d: phiếu OPEN trùng khoá nghiệp vụ = %d, dòng sổ lệnh trùng khoá = %d", round, dupTickets, dupLedger)
		}
		for id := range doneIDs {
			if n := w.env.countWhere("discrepancy_tickets", w.tenant, "id = $2", id); n != 1 {
				t.Fatalf("vòng %d: DONE trỏ tới phiếu %s không có ở PG", round, id)
			}
		}
		orphan := w.env.countWhere("commands", w.tenant, "ticket_id NOT IN (SELECT id FROM discrepancy_tickets WHERE tenant_id = $1)")
		if orphan != 0 {
			t.Fatalf("vòng %d: %d dòng sổ lệnh không có phiếu", round, orphan)
		}
		if w.env.ledgerRows(w.tenant) != len(ids) {
			t.Fatalf("vòng %d: %d dòng sổ lệnh cho %d phiếu: mỗi lệnh đã ghi phải có đúng một phiếu", round, w.env.ledgerRows(w.tenant), len(ids))
		}
	}
}

func TestPGMultipleTenantWriteParallel(t *testing.T) {
	env := newPGEnv(t)
	const tenants = 4
	ws := make([]*pgWorld, tenants)
	for i := range ws {
		ws[i] = env.newWorld()
	}
	var wg sync.WaitGroup
	results := make([]Outcome, tenants)
	for i := range ws {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = ws[i].run(ws[i].user("p-1", "director", ""), req(200, "EX-03", day1))
		}()
	}
	wg.Wait()
	for i, o := range results {
		if o.Result.Status != StatusDone {
			t.Fatalf("tenant %d: %+v (cause=%v)", i, o.Result, o.Cause)
		}
		ws[i].check(ws[i].tenant, want{tickets: 1, ledger: 1, executed: 1})
	}
}

func TestPGA07MissingTicketsCreate(t *testing.T) {
	w := newPGWorld(t)
	for i, role := range []string{"site_engineer", "driver"} {
		o := w.run(w.user("p-"+role, role, "PRJ-A"), req(20+i, "EX-03", day1))
		wantFail(t, o, StatusFailed, ReasonPermissionDenied)
		if o.Result.Fault != "policy" || o.Result.Retry != RetryNone {
			t.Fatalf("PERMISSION_DENIED: fault policy, retry none: %+v", o.Result)
		}
		assertSteps(t, o, "C4")
	}
	w.check(w.tenant, want{refused: 2})
	w.counters(0, 2)
	if n := w.env.auditRows(w.tenant, AuditRefused, ReasonPermissionDenied, ""); n != 2 {
		t.Fatalf("audit REFUSED PERMISSION_DENIED = %d, muốn 2", n)
	}
}

func TestPGA08NoBalanceLoadOutOfScopePeriodFromIs(t *testing.T) {
	w := newPGWorld(t)
	pm := w.user("p-pm", "project_manager", "PRJ-A")
	keys := []string{"EX-09", "EX-99", "EX-03'; DROP TABLE discrepancy_tickets; --", `EX-03"`}
	var outs []Outcome
	for _, k := range keys {
		o := w.run(pm, req(30, k, day1))
		wantFail(t, o, StatusFailed, ReasonPermissionDenied)
		assertSteps(t, o, "C4")
		outs = append(outs, o)
	}
	details := map[string]bool{}
	for _, o := range outs {
		details[o.Result.Detail] = true
	}
	if len(details) != 1 {
		t.Fatalf("bốn lý do khác nhau phải cùng MỘT thông báo, được %d: %v", len(details), details)
	}
	w.check(w.tenant, want{refused: 4})
	w.counters(0, 4)

	real := map[string]string{}
	rows, err := w.env.admin.Query(context.Background(), `SELECT subject_key, reason_detail FROM audit_log
		WHERE tenant_id = $1 AND outcome = 'REFUSED' AND caller_id = 'p-pm'`, string(w.tenant))
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var k, d string
		if err := rows.Scan(&k, &d); err != nil {
			t.Fatal(err)
		}
		real[k] = d
	}
	rows.Close()
	if real["EX-09"] == "" || real["EX-99"] == "" || real["EX-09"] == real["EX-99"] {
		t.Fatalf("audit trên PG phải ghi lý do thật và tách hai trường hợp: %q và %q", real["EX-09"], real["EX-99"])
	}
	if !reflect.DeepEqual(scrub(outs[0], "EX-09"), scrub(outs[1], "EX-99")) {
		t.Fatalf("vết của máy ngoài phạm vi và máy không tồn tại phải y hệt:\n%+v\n%+v", scrub(outs[0], "EX-09"), scrub(outs[1], "EX-99"))
	}
	if n := w.env.openTickets(w.tenant); n != 0 {
		t.Fatalf("khoá có ký tự SQL không được để lại phiếu: %d", n)
	}
}

func TestPGA09MissingMetricsRead(t *testing.T) {
	w := newPGWorld(t, func(d *Deps) {
		d.Policy.Roles["writer"] = routerRole("tickets.create")
	})
	o := w.run(w.user("p-w", "writer", ""), req(40, "EX-03", day1))
	wantFail(t, o, StatusFailed, ReasonPermissionDenied)
	assertSteps(t, o, "C4")
	w.check(w.tenant, want{refused: 1})
	w.counters(0, 1)
}

func TestPGA10TenantDifferentWithRuntime(t *testing.T) {
	w := newPGWorld(t)
	otherTenant := w.env.tenant("khac")
	other := contracts.Principal{ID: "p-x", TenantID: otherTenant, Kind: contracts.PrincipalUser, Roles: []string{"director"}}
	noID := contracts.Principal{TenantID: w.tenant, Kind: contracts.PrincipalUser, Roles: []string{"director"}}
	for name, pr := range map[string]contracts.Principal{"tenant khác": other, "không có mã người gọi": noID} {
		o := w.run(pr, req(41, "EX-03", day1))
		wantFail(t, o, StatusFailed, ReasonPermissionDenied)
		if o.Result.Fault != "policy" {
			t.Fatalf("%s: fault phải là policy, được %q", name, o.Result.Fault)
		}
		assertSteps(t, o, "C1")
	}
	w.check(w.tenant, want{})
	w.check(otherTenant, want{})
	w.counters(0, 0)
}

func TestPGAuditRejectNoLostWhenBenGoiCancel(t *testing.T) {
	w := newPGWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	o := w.pipe.Run(ctx, w.user("p-tx", "driver", "EX-03"), req(43, "EX-03", day1))
	wantFail(t, o, StatusFailed, ReasonPermissionDenied)
	if n := w.env.auditRows(w.tenant, AuditRefused, ReasonPermissionDenied, ""); n != 1 {
		t.Fatalf("bên gọi huỷ ngữ cảnh: %d dòng audit REFUSED, muốn 1 (bước C7: %+v)", n, o.Steps[stVerify])
	}
}
