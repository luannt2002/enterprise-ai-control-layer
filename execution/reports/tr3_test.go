package reports

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func str(s string) *string { return &s }

func screen(t *testing.T, ctx context.Context, st Store, key string) *string {
	t.Helper()
	return str(mustRecord(t, ctx, st, key).DuplicateOf)
}

func mustDecide(t *testing.T, ctx context.Context, st Store, cmd Command) Record {
	t.Helper()
	r, err := st.Decide(ctx, cmd)
	if err != nil {
		t.Fatalf("Decide(%s %s): %v", cmd.Decision, cmd.Key, err)
	}
	return r
}

func keepBoth(t *testing.T, ctx context.Context, st Store, key string) Record {
	t.Helper()
	return mustDecide(t, ctx, st, Command{Key: key, Decision: DecKeepBoth, Actor: "pm-1", Why: "hai lần cấp thật", SeenDuplicateOf: screen(t, ctx, st, key)})
}

func markDup(t *testing.T, ctx context.Context, st Store, key string) Record {
	t.Helper()
	return mustDecide(t, ctx, st, Command{Key: key, Decision: DecMarkDuplicate, Actor: "pm-1", Why: "gửi lại", SeenDuplicateOf: screen(t, ctx, st, key)})
}

func mustRetract(t *testing.T, ctx context.Context, st Store, key string) {
	t.Helper()
	if err := st.Retract(ctx, key, "ingest", "thu hồi tin"); err != nil {
		t.Fatalf("Retract(%s): %v", key, err)
	}
}

func mustAmend(t *testing.T, ctx context.Context, st Store, key string, it Item) {
	t.Helper()
	if err := st.Amend(ctx, key, it, "ingest", "sửa tin"); err != nil {
		t.Fatalf("Amend(%s): %v", key, err)
	}
}

func wantHeldPD(t *testing.T, ctx context.Context, st Store, key, dupOf string) Record {
	t.Helper()
	r := wantRec(t, ctx, st, key, DispHeld, ReasonPossibleDuplicate)
	if r.DuplicateOf != dupOf {
		t.Fatalf("bản %s: duplicate_of = %q, muốn %q (detail %q)", key, r.DuplicateOf, dupOf, r.Detail)
	}
	if r.Recipient == "" || r.Detail == "" {
		t.Fatalf("bản %s HELD thiếu người nhận %q hoặc chi tiết %q (BB2, CL2)", key, r.Recipient, r.Detail)
	}
	return r
}

func events(t *testing.T, ctx context.Context, st Store, key string) []string {
	t.Helper()
	hs, err := st.History(ctx, key)
	if err != nil {
		t.Fatalf("History(%s): %v", key, err)
	}
	out := make([]string, len(hs))
	for i, h := range hs {
		out[i] = h.Event
	}
	return out
}

func hasEvent(evs []string, want string) bool {
	for _, e := range evs {
		if e == want {
			return true
		}
	}
	return false
}

func wantTotal(t *testing.T, ctx context.Context, st Store, want string) {
	t.Helper()
	if got := totalOf(t, ctx, st, "E1"); got != want {
		t.Errorf("tổng (E1, 2026-10-19, L) = %s, muốn %s", got, want)
	}
}

func TestLC24_SendAgainAfterRoleMinute_SameNguoiSameText_VersionAfterHeldPossibleDuplicate(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("lc24")
		same := func(it *Item) { it.SenderID, it.Raw = "S1", "máy 03 cấp 1k" }
		first := mustDeliver(t, ctx, env.st, "b1", 1, mk("M-1", 0, same))
		again := mustDeliver(t, ctx, env.st, "b1", 2, mk("M-2", 5, same))
		if first.Outcome != OutcomeAccepted {
			t.Fatalf("bản đầu: %+v", first)
		}
		if again.Outcome != OutcomeHeld || again.Reason != ReasonPossibleDuplicate || again.RecordRef != "M-2" || again.Detail == "" {
			t.Fatalf("bản gửi sau: dòng sổ %+v, muốn HELD possible_duplicate có chi tiết", again)
		}
		rec := wantHeldPD(t, ctx, env.st, "M-2", "M-1")
		if !strings.Contains(rec.Detail, "M-1") {
			t.Errorf("chi tiết %q phải nêu bản đứng trước M-1", rec.Detail)
		}
		wantRec(t, ctx, env.st, "M-1", DispAccepted, "")
		wantTotal(t, ctx, env.st, "1000")
	})
}

func TestLC25_NguoiDifferentBaoSameInW_VersionSendAfterHeld_BoundaryW(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		for _, c := range []struct {
			gap    int
			held   bool
			wantTt string
		}{{30, true, "1000"}, {60, true, "1000"}, {61, false, "2000"}} {
			ctx, _ := newCtx("lc25")
			mustDeliver(t, ctx, env.st, "b1", 1, mk("A", 0, withSender("S1"), withRaw("a")))
			e := mustDeliver(t, ctx, env.st, "b1", 2, mk("B", c.gap, withSender("S2"), withRaw("b")))
			if c.held {
				if e.Outcome != OutcomeHeld || e.Reason != ReasonPossibleDuplicate {
					t.Errorf("cách %d phút: dòng sổ %+v, muốn HELD possible_duplicate", c.gap, e)
				}
				wantHeldPD(t, ctx, env.st, "B", "A")
			} else {
				if e.Outcome != OutcomeAccepted {
					t.Errorf("cách %d phút (> W): dòng sổ %+v, muốn ACCEPTED", c.gap, e)
				}
				wantRec(t, ctx, env.st, "B", DispAccepted, "")
			}
			wantTotal(t, ctx, env.st, c.wantTt)
		}
	})
}

func TestLC26_NoMergeOan_TwoMsgDifferentGroupHoacXaThanW_CaseTwoAccepted(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("lc26")
		items := []Item{
			mk("far-1", 0), mk("far-2", 90, withRaw("khác chữ")),
			mk("val-1", 300), mk("val-2", 301, withValue("1001")),
			mk("ent-1", 400), mk("ent-2", 401, withEntity("E2")),
			mk("day-1", 500), mk("day-2", 501, withDay("2026-10-20")),
			mk("uni-1", 600), mk("uni-2", 601, func(it *Item) { it.Value.Unit = "m3" }),
			mk("knd-1", 700), mk("knd-2", 701, withKind(KindPlan)),
		}
		rc := mustBatch(t, ctx, env.st, items...)
		if rc.ByOutcome[OutcomeAccepted] != len(items) {
			t.Fatalf("biên nhận %v, muốn %d ACCEPTED (không bản nào bị gộp oan)", rc.ByOutcome, len(items))
		}
		for _, it := range items {
			wantRec(t, ctx, env.st, it.Key, DispAccepted, "")
		}
	})
}

func TestLC27_TwoLaneLevelThat_KeepBothAndMarkDuplicate(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("lc27a")
		mustBatch(t, ctx, env.st, mk("M-1", 0), mk("M-2", 20))
		wantHeldPD(t, ctx, env.st, "M-2", "M-1")
		wantTotal(t, ctx, env.st, "1000")
		got := keepBoth(t, ctx, env.st, "M-2")
		if got.Disposition != DispAccepted || got.Reason != "" || got.Decision != DecKeepBoth || got.DecidedBy != "pm-1" || got.DecidedAt.IsZero() {
			t.Fatalf("sau KEEP_BOTH: %+v", got)
		}
		if len(got.ReviewedPairs) != 1 || got.ReviewedPairs[0] != "M-1" {
			t.Errorf("cặp đã xét = %v, muốn [M-1]", got.ReviewedPairs)
		}
		wantTotal(t, ctx, env.st, "2000")
		wantRec(t, ctx, env.st, "M-1", DispAccepted, "")
		if evs := events(t, ctx, env.st, "M-2"); !hasEvent(evs, EventDecision) {
			t.Errorf("lịch sử %v thiếu %s (ai, khi nào, vì sao)", evs, EventDecision)
		}

		mustDeliver(t, ctx, env.st, "b2", 1, mk("far", 500))
		wantRec(t, ctx, env.st, "M-2", DispAccepted, "")

		ctx2, _ := newCtx("lc27b")
		mustBatch(t, ctx2, env.st, mk("M-1", 0), mk("M-2", 20))
		rej := markDup(t, ctx2, env.st, "M-2")
		if rej.Disposition != DispRejected || rej.DuplicateOf != "M-1" || rej.Decision != DecMarkDuplicate {
			t.Fatalf("sau MARK_DUPLICATE: %+v", rej)
		}
		wantTotal(t, ctx2, env.st, "1000")
	})
}

func permutations(n int) [][]int {
	var out [][]int
	var rec func(cur []int, used []bool)
	rec = func(cur []int, used []bool) {
		if len(cur) == n {
			out = append(out, append([]int(nil), cur...))
			return
		}
		for i := 0; i < n; i++ {
			if !used[i] {
				used[i] = true
				rec(append(cur, i), used)
				used[i] = false
			}
		}
	}
	rec(nil, make([]bool, n))
	return out
}

func TestLC63_DaoOrderDen_SameTotalSameSetHeld(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		units := []Item{mk("p1", 0), mk("p2", 50), mk("p3", 100), mk("p4", 110, withEntity("E2")), mk("p5", 300, withValue("2000")), mk("p6", 330, withValue("2000"))}
		want := map[string]string{
			"p1": "ACCEPTED//", "p2": "HELD/possible_duplicate/p1", "p3": "HELD/possible_duplicate/p2",
			"p4": "ACCEPTED//", "p5": "ACCEPTED//", "p6": "HELD/possible_duplicate/p5",
		}
		step := 1
		if env.name != "bonho" {
			step = 17
		}
		for i, perm := range permutations(len(units)) {
			if i%step != 0 {
				continue
			}
			ctx, _ := newCtx("lc63")
			var order []Item
			for _, k := range perm {
				order = append(order, units[k])
			}
			if i%2 == 0 {
				for j, it := range order {
					mustDeliver(t, ctx, env.st, "b-"+fmt.Sprint(j/2), j%2+1, it)
				}
			} else {
				mustBatch(t, ctx, env.st, order...)
			}
			got := dispOf(mustRecords(t, ctx, env.st))
			for k, w := range want {
				if got[k] != w {
					t.Fatalf("thứ tự đến %v: bản %s = %s, muốn %s", perm, k, got[k], w)
				}
			}
			if tt := totalOf(t, ctx, env.st, "E1"); tt != "3000" {
				t.Fatalf("thứ tự đến %v: tổng E1 = %s, muốn 3000 (p1 + p5)", perm, tt)
			}
		}
	})
}

func TestLC75_VersionSendSomDenMuon_VersionAlreadyAcceptedConvertHeldWithHistory(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("lc75a")
		first := mustDeliver(t, ctx, env.st, "b1", 1, mk("b", 30))
		wantRec(t, ctx, env.st, "b", DispAccepted, "")
		wantTotal(t, ctx, env.st, "1000")
		late := mustDeliver(t, ctx, env.st, "b2", 1, mk("a", 0))
		if late.Outcome != OutcomeAccepted {
			t.Fatalf("bản gửi sớm đến muộn: dòng sổ %+v, muốn ACCEPTED", late)
		}
		wantRec(t, ctx, env.st, "a", DispAccepted, "")
		rb := wantHeldPD(t, ctx, env.st, "b", "a")
		if !hasEvent(events(t, ctx, env.st, "b"), EventTR3Hold) {
			t.Errorf("lịch sử của b %v thiếu %s", events(t, ctx, env.st, "b"), EventTR3Hold)
		}
		if rb.Detail == "" {
			t.Error("bản chuyển HELD phải có chi tiết (CL2)")
		}
		wantTotal(t, ctx, env.st, "1000")
		led, _ := env.st.Ledger(ctx, first.BatchID)
		if len(led) != 1 || led[0].Outcome != OutcomeAccepted {
			t.Errorf("dòng sổ cũ của b = %+v: sổ chỉ thêm, kết cục lúc xử lý là ACCEPTED", led)
		}
	})
}

func TestLC75_ChainThreeVersion_EachOrderDen_SameKetCuc(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		units := []Item{mk("a", 0), mk("b", 50), mk("c", 100)}
		for _, perm := range permutations(3) {
			ctx, _ := newCtx("lc75b")
			for j, k := range perm {
				mustDeliver(t, ctx, env.st, fmt.Sprintf("lo-%d", j), 1, units[k])
			}
			wantRec(t, ctx, env.st, "a", DispAccepted, "")
			wantHeldPD(t, ctx, env.st, "b", "a")
			wantHeldPD(t, ctx, env.st, "c", "b")
			wantTotal(t, ctx, env.st, "1000")
		}
	})
}

func TestLC75_LevelAlreadyKeepBoth_NoHeldAgain_LevelEachThenKeeps(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("lc75c")
		mustBatch(t, ctx, env.st, mk("a", 0), mk("b", 30))
		keepBoth(t, ctx, env.st, "b")
		wantTotal(t, ctx, env.st, "2000")
		mustDeliver(t, ctx, env.st, "b2", 1, mk("z", 500))
		wantRec(t, ctx, env.st, "b", DispAccepted, "")
		wantTotal(t, ctx, env.st, "3000")

		mustDeliver(t, ctx, env.st, "b3", 1, mk("d", 10))
		wantHeldPD(t, ctx, env.st, "d", "a")
		wantHeldPD(t, ctx, env.st, "b", "d")
		wantTotal(t, ctx, env.st, "2000")
	})
}

func TestLC77_DecisionOfNguoiNoMienTR3(t *testing.T) {
	type variant struct {
		name string
		held Item
		cmd  Command
	}
	variants := []variant{
		{"CHOOSE sau ambiguous_entity", mk("B", 30, heldFor(ReasonAmbiguousEntity), withEntity("")), Command{Key: "B", Decision: DecChoose, Actor: "pm-1", Why: "máy này", Entity: "E1"}},
		{"AUTHORIZE sau sender_not_authorized", mk("B", 30, heldFor(ReasonSenderNotAuthorized)), Command{Key: "B", Decision: DecAuthorize, Actor: "pm-1", Why: "người gửi thay"}},
		{"CORRECT sau number_reading_uncertain", mk("B", 30, heldFor(ReasonNumberReadingUncertain), withValue("")), Command{Key: "B", Decision: DecCorrect, Actor: "pm-1", Why: "đọc lại", Value: &Quantity{Number: "1000", Unit: "L"}}},
	}
	forEachStore(t, func(t *testing.T, env storeEnv) {
		for _, v := range variants {
			for _, bFirst := range []bool{false, true} {
				for _, finish := range []string{"hold", "keep", "mark"} {
					ctx, _ := newCtx("lc77")
					a := mk("A", 0)
					if bFirst {
						mustDeliver(t, ctx, env.st, "b1", 1, v.held)
						mustDeliver(t, ctx, env.st, "b2", 1, a)
					} else {
						mustDeliver(t, ctx, env.st, "b1", 1, a)
						mustDeliver(t, ctx, env.st, "b2", 1, v.held)
					}
					name := fmt.Sprintf("%s/B-đến-trước=%v/%s", v.name, bFirst, finish)
					got := mustDecide(t, ctx, env.st, v.cmd)
					if got.Disposition != DispHeld || got.Reason != ReasonPossibleDuplicate || got.DuplicateOf != "A" {
						t.Fatalf("%s: sau quyết định B = %s/%s dup=%q, muốn HELD possible_duplicate trỏ A (cộng đôi im lặng)", name, got.Disposition, got.Reason, got.DuplicateOf)
					}
					if got.Recipient == "" || got.DecidedBy != "pm-1" || got.Decision != v.cmd.Decision {
						t.Errorf("%s: người nhận %q, quyết định %q/%q: quyết định của người phải còn ở bản ghi", name, got.Recipient, got.DecidedBy, got.Decision)
					}
					if evs := events(t, ctx, env.st, "B"); !hasEvent(evs, EventDecision) || !hasEvent(evs, EventTR3Hold) {
						t.Errorf("%s: lịch sử %v phải có cả quyết định và việc TR3 giữ lại", name, evs)
					}
					wantTotal(t, ctx, env.st, "1000")
					switch finish {
					case "keep":
						keepBoth(t, ctx, env.st, "B")
						wantRec(t, ctx, env.st, "B", DispAccepted, "")
						wantTotal(t, ctx, env.st, "2000")
					case "mark":
						markDup(t, ctx, env.st, "B")
						wantRec(t, ctx, env.st, "B", DispRejected, ReasonPossibleDuplicate)
						wantTotal(t, ctx, env.st, "1000")
					}
				}
			}
		}
	})
}

func TestLC77_DecisionWithoutVersionValidBefore_Accepted(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("lc77x")
		mustBatch(t, ctx, env.st, mk("A", 0), mk("B", 200, heldFor(ReasonAmbiguousEntity), withEntity("")))
		got := mustDecide(t, ctx, env.st, Command{Key: "B", Decision: DecChoose, Actor: "pm-1", Why: "máy này", Entity: "E1"})
		if got.Disposition != DispAccepted || got.Entity != "E1" || got.Version != 2 {
			t.Fatalf("sau CHOOSE: %+v, muốn ACCEPTED ở E1, version 2 (bản máy đọc giữ ở lịch sử phiên bản)", got)
		}
		wantTotal(t, ctx, env.st, "2000")
	})
}

func TestLC78_VersionAlreadyQuyetIsDanhPriceAgain_VersionSendSomDenMuon(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("lc78")
		mustDeliver(t, ctx, env.st, "b1", 1, mk("B", 20, heldFor(ReasonAmbiguousEntity), withEntity("")))
		mustDecide(t, ctx, env.st, Command{Key: "B", Decision: DecChoose, Actor: "pm-1", Why: "máy này", Entity: "E1"})
		wantRec(t, ctx, env.st, "B", DispAccepted, "")
		wantTotal(t, ctx, env.st, "1000")
		mustDeliver(t, ctx, env.st, "b2", 1, mk("A", 0))
		rb := wantHeldPD(t, ctx, env.st, "B", "A")
		if rb.Decision != DecChoose || rb.DecidedBy != "pm-1" {
			t.Errorf("quyết định cũ phải còn ở bản ghi: %q/%q", rb.Decision, rb.DecidedBy)
		}
		if !hasEvent(events(t, ctx, env.st, "B"), EventTR3Hold) {
			t.Errorf("lịch sử %v thiếu %s", events(t, ctx, env.st, "B"), EventTR3Hold)
		}
		wantTotal(t, ctx, env.st, "1000")
		keepBoth(t, ctx, env.st, "B")
		wantTotal(t, ctx, env.st, "2000")
	})
}

type leaveWay struct {
	name string
	do   func(t *testing.T, ctx context.Context, st Store, key string)

	stays string
}

func leaveWays() []leaveWay {
	return []leaveWay{
		{"thu hồi", func(t *testing.T, ctx context.Context, st Store, key string) { mustRetract(t, ctx, st, key) }, "0"},
		{"sửa sang giá trị khác", func(t *testing.T, ctx context.Context, st Store, key string) {
			mustAmend(t, ctx, st, key, mk(key, 0, withValue("2000"), withRaw("sửa "+key)))
		}, "2000"},
		{"sửa thành HELD vì lý do khác", func(t *testing.T, ctx context.Context, st Store, key string) {
			mustAmend(t, ctx, st, key, mk(key, 0, heldFor(ReasonAmbiguousEntity), withRaw("sửa "+key)))
		}, "0"},
	}
}

func TestLC81_i_VersionRoiGroupAfterWhenLevelAlreadyDen_VersionAfterStillHeld(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		for _, w := range leaveWays() {
			ctx, _ := newCtx("lc81i")
			mustBatch(t, ctx, env.st, mk("a", 0), mk("b", 30))
			wantHeldPD(t, ctx, env.st, "b", "a")
			w.do(t, ctx, env.st, "a")
			rb := wantHeldPD(t, ctx, env.st, "b", "")
			if !strings.Contains(rb.Detail, "rời nhóm") {
				t.Errorf("%s: chi tiết %q phải nói bản đứng trước đã rời nhóm", w.name, rb.Detail)
			}
			if got := totalOf(t, ctx, env.st, "E1"); got != w.stays {
				t.Errorf("%s: tổng = %s, muốn %s (không gồm a ở nhóm cũ, b chưa vào)", w.name, got, w.stays)
			}
			keepBoth(t, ctx, env.st, "b")
			wantRec(t, ctx, env.st, "b", DispAccepted, "")
			if got, want := totalOf(t, ctx, env.st, "E1"), map[string]string{"0": "1000", "2000": "3000"}[w.stays]; got != want {
				t.Errorf("%s: sau KEEP_BOTH tổng = %s, muốn %s", w.name, got, want)
			}
		}
	})
}

func TestLC81_i_NguoiBacVersionValidBefore_VersionAfterNoiAgainDuplicateOf(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("lc81b")
		mustBatch(t, ctx, env.st, mk("z", 0), mk("a", 30), mk("b", 60))
		wantHeldPD(t, ctx, env.st, "a", "z")
		wantHeldPD(t, ctx, env.st, "b", "a")
		markDup(t, ctx, env.st, "a")
		wantRec(t, ctx, env.st, "a", DispRejected, ReasonPossibleDuplicate)
		wantHeldPD(t, ctx, env.st, "b", "z")
		wantTotal(t, ctx, env.st, "1000")
	})
}

func TestLC81_ii_iii_VersionRoiGroupBeforeWhenVersionAfterDen_VersionAfterAccepted(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("lc81ii")
		mustDeliver(t, ctx, env.st, "b1", 1, mk("a", 0))
		mustRetract(t, ctx, env.st, "a")
		e := mustDeliver(t, ctx, env.st, "b2", 1, mk("b", 30))
		if e.Outcome != OutcomeAccepted {
			t.Fatalf("b đến sau khi a đã thu hồi: %+v, muốn ACCEPTED", e)
		}
		wantRec(t, ctx, env.st, "a", DispRetracted, "")
		wantTotal(t, ctx, env.st, "1000")
	})
}

func TestLC81_iv_ThreeVersionNoiContinue_KeepBothRoiMRoiGroup(t *testing.T) {
	ways := append(leaveWays(), leaveWay{"MARK_DUPLICATE", func(t *testing.T, ctx context.Context, st Store, key string) { markDup(t, ctx, st, key) }, "0"})
	forEachStore(t, func(t *testing.T, env storeEnv) {
		for _, w := range ways {
			for _, near := range []bool{true, false} {
				cMin := 60
				if !near {
					cMin = 70
				}
				ctx, _ := newCtx("lc81iv")
				mustBatch(t, ctx, env.st, mk("a", 0), mk("m", 30), mk("c", cMin))
				wantHeldPD(t, ctx, env.st, "m", "a")
				wantHeldPD(t, ctx, env.st, "c", "m")
				keepBoth(t, ctx, env.st, "c")
				wantRec(t, ctx, env.st, "c", DispAccepted, "")
				w.do(t, ctx, env.st, "m")
				name := fmt.Sprintf("%s/c cách a ≤ W: %v", w.name, near)
				if near {
					rc := wantHeldPD(t, ctx, env.st, "c", "a")
					if rc.Decision != DecKeepBoth {
						t.Errorf("%s: quyết định KEEP_BOTH cũ phải còn ở bản ghi", name)
					}

					if got, want := totalOf(t, ctx, env.st, "E1"), map[string]string{"0": "1000", "2000": "3000"}[w.stays]; got != want {
						t.Errorf("%s: tổng = %s, muốn %s (không gồm cả a và c)", name, got, want)
					}
					keepBoth(t, ctx, env.st, "c")
					wantRec(t, ctx, env.st, "c", DispAccepted, "")
				} else {
					wantRec(t, ctx, env.st, "c", DispAccepted, "")
				}
			}
		}
	})
}

func TestLC81_iv_TotalNoGroupCaseAAndC(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		for _, near := range []bool{true, false} {
			cMin := 70
			if near {
				cMin = 60
			}
			ctx, _ := newCtx("lc81tt")
			mustBatch(t, ctx, env.st, mk("a", 0), mk("m", 30), mk("c", cMin))
			keepBoth(t, ctx, env.st, "c")
			mustRetract(t, ctx, env.st, "m")
			want := "2000"
			if near {
				want = "1000"
			}
			wantTotal(t, ctx, env.st, want)
		}
	})
}

func wantStale(t *testing.T, name string, err error, seen, current string) {
	t.Helper()
	var se *StaleDecisionError
	if !errors.Is(err, ErrStaleDecision) || !errors.As(err, &se) || se.Seen != seen || se.Current != current {
		t.Fatalf("%s: muốn StaleDecisionError (thấy %q, hiện tại %q), được %v", name, seen, current, err)
	}
	if contracts.FaultOf(err) != contracts.FaultInput {
		t.Errorf("%s: lỗi quyết định trên màn hình cũ phải mang nhãn %s, được %q", name, contracts.FaultInput, contracts.FaultOf(err))
	}
}

func TestLC83_i_VersionKiaAlreadyIsManualHoi_CommandTrenManHinhLegacyIsReject(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		for _, d := range []Decision{DecMarkDuplicate, DecKeepBoth} {
			ctx, _ := newCtx("lc83i")
			mustBatch(t, ctx, env.st, mk("a", 0), mk("b", 30))
			seen := screen(t, ctx, env.st, "b")
			mustRetract(t, ctx, env.st, "a")
			before := mustRecord(t, ctx, env.st, "b")
			_, err := env.st.Decide(ctx, Command{Key: "b", Decision: d, Actor: "pm-1", Why: "trùng", SeenDuplicateOf: seen})
			wantStale(t, string(d), err, "a", "")
			after := wantHeldPD(t, ctx, env.st, "b", "")
			if len(after.ReviewedPairs) != len(before.ReviewedPairs) || after.Decision != before.Decision {
				t.Errorf("%s: bản ghi đổi sau lệnh bị từ chối: %+v → %+v", d, before, after)
			}
			hs, _ := env.st.History(ctx, "b")
			last := hs[len(hs)-1]
			if last.Event != EventRefused || !strings.Contains(last.Detail, `"a"`) {
				t.Errorf("%s: dòng audit cuối %+v, muốn %s nêu giá trị đã thấy", d, last, EventRefused)
			}
			wantTotal(t, ctx, env.st, "0")

			_, err = env.st.Decide(ctx, Command{Key: "b", Decision: DecMarkDuplicate, Actor: "pm-1", SeenDuplicateOf: str("")})
			if !errors.Is(err, ErrNoCounterpart) {
				t.Errorf("MARK_DUPLICATE khi duplicate_of rỗng: muốn ErrNoCounterpart, được %v", err)
			}
			wantHeldPD(t, ctx, env.st, "b", "")
			got := mustDecide(t, ctx, env.st, Command{Key: "b", Decision: DecKeepBoth, Actor: "pm-1", Why: "bản kia đã thu hồi", SeenDuplicateOf: str("")})
			if got.Disposition != DispAccepted || len(got.ReviewedPairs) != 0 {
				t.Errorf("KEEP_BOTH khi duplicate_of rỗng đã khớp màn hình: %+v, muốn ACCEPTED, không thêm cặp", got)
			}
			wantTotal(t, ctx, env.st, "1000")
		}
	})
}

func TestLC83_ii_VersionDifferentChenVaoMid_CommandTrenManHinhLegacyIsReject(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		for _, d := range []Decision{DecMarkDuplicate, DecKeepBoth} {
			ctx, _ := newCtx("lc83ii")
			mustBatch(t, ctx, env.st, mk("a", 0), mk("b", 50))
			seen := screen(t, ctx, env.st, "b")
			mustDeliver(t, ctx, env.st, "b2", 1, mk("d", 20))
			wantHeldPD(t, ctx, env.st, "b", "d")
			_, err := env.st.Decide(ctx, Command{Key: "b", Decision: d, Actor: "pm-1", SeenDuplicateOf: seen})
			wantStale(t, string(d), err, "a", "d")
			wantHeldPD(t, ctx, env.st, "b", "d")
			if len(mustRecord(t, ctx, env.st, "b").ReviewedPairs) != 0 {
				t.Errorf("%s: lệnh bị từ chối không được ghi cặp đã xét", d)
			}
		}
		ctx, _ := newCtx("lc83ii2")
		mustBatch(t, ctx, env.st, mk("a", 0), mk("b", 50), mk("d", 20))
		got := markDup(t, ctx, env.st, "b")
		if got.Disposition != DispRejected || got.DuplicateOf != "d" {
			t.Errorf("lệnh mang duplicate_of hiện tại phải được nhận: %+v", got)
		}
	})
}

func TestLC83_CommandMissingSeenDuplicateOf_IsReject(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		for _, d := range []Decision{DecMarkDuplicate, DecKeepBoth} {
			ctx, _ := newCtx("lc83m")
			mustBatch(t, ctx, env.st, mk("a", 0), mk("b", 30))
			_, err := env.st.Decide(ctx, Command{Key: "b", Decision: d, Actor: "pm-1"})
			if !errors.Is(err, ErrMissingSeen) || contracts.FaultOf(err) != contracts.FaultInput {
				t.Errorf("%s thiếu seen_duplicate_of: muốn ErrMissingSeen nhãn input, được %v", d, err)
			}
			wantHeldPD(t, ctx, env.st, "b", "a")
		}
	})
}

func markedPair(t *testing.T, ctx context.Context, st Store) {
	t.Helper()
	mustBatch(t, ctx, st, mk("a", 0), mk("b", 30))
	rej := markDup(t, ctx, st, "b")
	if rej.Disposition != DispRejected {
		t.Fatalf("b sau MARK_DUPLICATE: %+v", rej)
	}
	wantTotal(t, ctx, st, "1000")
}

func wantReturned(t *testing.T, ctx context.Context, st Store, key, dupOf string) {
	t.Helper()
	rb := wantHeldPD(t, ctx, st, key, dupOf)
	if rb.Decision != DecMarkDuplicate || rb.DecidedBy == "" {
		t.Errorf("bản %s: quyết định MARK_DUPLICATE cũ phải còn ở bản ghi, được %q/%q", key, rb.Decision, rb.DecidedBy)
	}
	if !hasEvent(events(t, ctx, st, key), EventReturnedToHeld) {
		t.Errorf("lịch sử của %s %v thiếu %s", key, events(t, ctx, st, key), EventReturnedToHeld)
	}
	if dupOf == "" && !strings.Contains(rb.Detail, "đã rời nhóm") {
		t.Errorf("bản %s: duplicate_of rỗng phải kèm chi tiết nói bản được giữ đã rời nhóm, được %q", key, rb.Detail)
	}
}

func TestLC84_i_ii_iii_VersionAllowedKeepsRoiGroupAfterDecision_VersionIsBacQuayAgainHeld(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		for _, w := range leaveWays() {
			ctx, _ := newCtx("lc84a")
			markedPair(t, ctx, env.st)
			w.do(t, ctx, env.st, "a")
			wantReturned(t, ctx, env.st, "b", "")
			if got := totalOf(t, ctx, env.st, "E1"); got != w.stays {
				t.Errorf("%s: tổng = %s, muốn %s", w.name, got, w.stays)
			}
			keepBoth(t, ctx, env.st, "b")
			wantRec(t, ctx, env.st, "b", DispAccepted, "")
		}
	})
}

func TestLC84_iv_BanDuocGiuRoiBangChinhMarkDuplicate_BanBiBacDiTheo(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("lc84iv")
		mustBatch(t, ctx, env.st, mk("z", 0), mk("a", 30), mk("b", 60))
		wantHeldPD(t, ctx, env.st, "a", "z")
		wantHeldPD(t, ctx, env.st, "b", "a")
		markDup(t, ctx, env.st, "b")
		markDup(t, ctx, env.st, "a")
		wantRec(t, ctx, env.st, "a", DispRejected, ReasonPossibleDuplicate)
		rb := wantRec(t, ctx, env.st, "b", DispRejected, ReasonPossibleDuplicate)
		if rb.DuplicateOf != "a" {
			t.Errorf("b phải vẫn trỏ a (đi theo bản được giữ mới), được %q", rb.DuplicateOf)
		}
		if hasEvent(events(t, ctx, env.st, "b"), EventReturnedToHeld) {
			t.Error("b không được quay lại HELD khi bản được giữ rời nhóm bằng chính MARK_DUPLICATE")
		}
		wantTotal(t, ctx, env.st, "1000")
		mustRetract(t, ctx, env.st, "z")
		wantReturned(t, ctx, env.st, "a", "")
		wantRec(t, ctx, env.st, "b", DispRejected, ReasonPossibleDuplicate)
		wantTotal(t, ctx, env.st, "0")
	})
}

func TestLC84_v_TwoVersionIsBacSameBySingleVersion_SameQuayAgain(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("lc84v")
		mustBatch(t, ctx, env.st, mk("a", 0), mk("b", 30), mk("c", 60))
		markDup(t, ctx, env.st, "b")
		wantHeldPD(t, ctx, env.st, "c", "a")
		markDup(t, ctx, env.st, "c")
		mustRetract(t, ctx, env.st, "a")
		wantReturned(t, ctx, env.st, "b", "")
		wantReturned(t, ctx, env.st, "c", "b")
		wantTotal(t, ctx, env.st, "0")
		keepBoth(t, ctx, env.st, "b")
		keepBoth(t, ctx, env.st, "c")
		wantTotal(t, ctx, env.st, "2000")
	})
}

func TestLC84_vi_VersionAllowedKeepsAlreadyWithDecisionOfNguoi_ManualHoiThenVersionIsBacQuayAgain(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("lc84vi")
		mustDeliver(t, ctx, env.st, "b1", 1, mk("a", 0, heldFor(ReasonAmbiguousEntity), withEntity("")))
		mustDecide(t, ctx, env.st, Command{Key: "a", Decision: DecChoose, Actor: "pm-1", Why: "máy này", Entity: "E1"})
		mustDeliver(t, ctx, env.st, "b2", 1, mk("b", 30))
		wantHeldPD(t, ctx, env.st, "b", "a")
		markDup(t, ctx, env.st, "b")
		wantTotal(t, ctx, env.st, "1000")
		mustRetract(t, ctx, env.st, "a")
		wantRec(t, ctx, env.st, "a", DispRetracted, "")
		wantReturned(t, ctx, env.st, "b", "")
		wantTotal(t, ctx, env.st, "0")
	})
}

func TestLC84_vii_VersionAllowedKeepsInProgressRejectedRoiGroup_VersionDuplicateQuayAgain(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		for _, w := range leaveWays() {
			ctx, _ := newCtx("lc84vii")
			mustBatch(t, ctx, env.st, mk("a", 0), mk("b", 30), mk("c", 60))
			markDup(t, ctx, env.st, "c")
			markDup(t, ctx, env.st, "b")
			wantRec(t, ctx, env.st, "c", DispRejected, ReasonPossibleDuplicate)
			wantTotal(t, ctx, env.st, "1000")
			w.do(t, ctx, env.st, "b")
			wantReturned(t, ctx, env.st, "c", "a")
			mustRetract(t, ctx, env.st, "a")
			wantReturned(t, ctx, env.st, "c", "")
			if got := totalOf(t, ctx, env.st, "E1"); got != w.stays {
				t.Errorf("%s: tổng = %s, muốn %s", w.name, got, w.stays)
			}
			keepBoth(t, ctx, env.st, "c")
			wantRec(t, ctx, env.st, "c", DispAccepted, "")
		}
	})
}

func TestR601_ApplyDinhChinhLamBanDuocGiuSuperseded_BanBiBacQuayLaiHeld(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("r601")
		markedPair(t, ctx, env.st)
		mustDeliver(t, ctx, env.st, "b2", 1, mk("q", 200, heldFor(ReasonCorrectionUnconfirmed), withKind(KindCorrection), withValue("800")))
		wantRec(t, ctx, env.st, "q", DispHeld, ReasonCorrectionUnconfirmed)
		wantTotal(t, ctx, env.st, "1000")
		got := mustDecide(t, ctx, env.st, Command{Key: "q", Decision: DecApply, Actor: "pm-1", Why: "báo nhầm", Target: "a"})
		if got.Disposition != DispAccepted || got.Kind != KindOccurred || got.Corrects != "a" {
			t.Fatalf("đính chính sau APPLY: %+v, muốn ACCEPTED OCCURRED sửa a", got)
		}
		ra := mustRecord(t, ctx, env.st, "a")
		if ra.Disposition != DispSuperseded || ra.SupersededBy != "q" {
			t.Fatalf("bản gốc sau APPLY: %s/%q, muốn SUPERSEDED bởi q", ra.Disposition, ra.SupersededBy)
		}
		wantReturned(t, ctx, env.st, "b", "")
		wantTotal(t, ctx, env.st, "800")
	})
}

func TestLC15_ApplyTopMain_VersionRootSupersededTotalChangeValid(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("lc15")
		mustDeliver(t, ctx, env.st, "b1", 1, mk("o", 0, withValue("3000")))
		mustDeliver(t, ctx, env.st, "b2", 1, mk("q", 400, heldFor(ReasonCorrectionUnconfirmed), withKind(KindCorrection), withValue("2000")))
		wantTotal(t, ctx, env.st, "3000")
		got := mustDecide(t, ctx, env.st, Command{Key: "q", Decision: DecApply, Actor: "pm-1", Why: "báo nhầm 3k", Target: "o"})
		if got.Disposition != DispAccepted || got.Kind != KindOccurred || got.DecidedBy != "pm-1" || got.Decision != DecApply || got.Version != 2 {
			t.Fatalf("đính chính sau APPLY: %+v", got)
		}
		ro := mustRecord(t, ctx, env.st, "o")
		if ro.Disposition != DispSuperseded || ro.SupersededBy != "q" {
			t.Fatalf("bản gốc: %s/%q, muốn SUPERSEDED bởi q", ro.Disposition, ro.SupersededBy)
		}
		wantTotal(t, ctx, env.st, "2000")
		for _, k := range []string{"o", "q"} {
			if evs := events(t, ctx, env.st, k); len(evs) < 2 {
				t.Errorf("lịch sử của %s %v: phải có dòng audit của quyết định", k, evs)
			}
		}
		led, _ := env.st.Ledger(ctx, "")
		if len(led) != 2 {
			t.Errorf("sổ có %d dòng: quyết định của người không phải lần giao nên không thêm dòng sổ (§3.8)", len(led))
		}
	})
}

func TestLC16_RejectTopMain_TotalNoChange(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("lc16")
		mustDeliver(t, ctx, env.st, "b1", 1, mk("o", 0, withValue("3000")))
		mustDeliver(t, ctx, env.st, "b2", 1, mk("q", 400, heldFor(ReasonCorrectionUnconfirmed), withKind(KindCorrection), withValue("2000")))
		got := mustDecide(t, ctx, env.st, Command{Key: "q", Decision: DecReject, Actor: "pm-1", Why: "nhầm máy"})
		if got.Disposition != DispRejected || got.Decision != DecReject {
			t.Fatalf("đính chính sau REJECT: %+v", got)
		}
		wantRec(t, ctx, env.st, "o", DispAccepted, "")
		wantTotal(t, ctx, env.st, "3000")
	})
}

func TestApply_RunTR3_TopMainNghiDuplicateVersionAlreadyWith(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("applytr3")
		mustDeliver(t, ctx, env.st, "b1", 1, mk("o", 0, withValue("3000")))
		mustDeliver(t, ctx, env.st, "b2", 1, mk("x", 20, withValue("2000"), withRaw("khác")))
		mustDeliver(t, ctx, env.st, "b3", 1, mk("q", 30, heldFor(ReasonCorrectionUnconfirmed), withKind(KindCorrection), withValue("2000")))
		got := mustDecide(t, ctx, env.st, Command{Key: "q", Decision: DecApply, Actor: "pm-1", Why: "báo nhầm", Target: "o"})
		if got.Disposition != DispHeld || got.Reason != ReasonPossibleDuplicate || got.DuplicateOf != "x" || got.Kind != KindOccurred {
			t.Fatalf("đính chính sau APPLY: %s/%s dup=%q kind=%s, muốn HELD possible_duplicate trỏ x", got.Disposition, got.Reason, got.DuplicateOf, got.Kind)
		}
		wantRec(t, ctx, env.st, "o", DispSuperseded, "")
		wantTotal(t, ctx, env.st, "2000")
	})
}

func TestDecision_TableSuThat_InvalidDecisionIsRejectRecordNoChange(t *testing.T) {
	allowed := map[Reason][]Decision{
		ReasonAmbiguousEntity:        {DecChoose, DecReject},
		ReasonNumberReadingUncertain: {DecCorrect, DecReject},
		ReasonCorrectionUnconfirmed:  {DecApply, DecReject},
		ReasonPossibleDuplicate:      {DecKeepBoth, DecMarkDuplicate},
		ReasonSenderNotAuthorized:    {DecAuthorize, DecReject},
		ReasonDateConflict:           {DecCorrect, DecReject},
		ReasonAmbiguousKind:          {DecCorrect, DecReject},
		ReasonIDConflict:             {DecCorrect, DecReject},
	}
	all := []Decision{DecKeepBoth, DecMarkDuplicate, DecReject, DecChoose, DecCorrect, DecAuthorize, DecApply}
	forEachStore(t, func(t *testing.T, env storeEnv) {
		for reason, ok := range allowed {
			for _, d := range all {
				permitted := false
				for _, a := range ok {
					permitted = permitted || a == d
				}
				if permitted {
					continue
				}
				ctx, _ := newCtx("bang")
				items := []Item{mk("o", 0, withValue("500")), mk("h", 300, heldFor(reason), withEntity("E1"))}
				if reason == ReasonPossibleDuplicate {
					items = []Item{mk("o", 0), mk("h", 20)}
				}
				mustBatch(t, ctx, env.st, items...)
				before := mustRecord(t, ctx, env.st, "h")
				_, err := env.st.Decide(ctx, Command{Key: "h", Decision: d, Actor: "pm-1", Why: "thử", Entity: "E1", Value: &Quantity{Number: "7", Unit: "L"}, Target: "o", SeenDuplicateOf: str(before.DuplicateOf)})
				if !errors.Is(err, ErrDecisionNotAllowed) || contracts.FaultOf(err) != contracts.FaultInput {
					t.Errorf("%s cho bản HELD %s: muốn ErrDecisionNotAllowed nhãn input, được %v", d, reason, err)
				}
				after := mustRecord(t, ctx, env.st, "h")
				after2, before2 := after, before
				if after2.Disposition != before2.Disposition || after2.Reason != before2.Reason || after2.Entity != before2.Entity || after2.Value != before2.Value || after2.Decision != before2.Decision {
					t.Errorf("%s cho bản HELD %s làm bản ghi đổi: %+v → %+v", d, reason, before, after)
				}
			}
		}

		ctx, _ := newCtx("bang2")
		if _, err := env.st.Decide(ctx, Command{Key: "khong-co", Decision: DecReject, Actor: "pm-1"}); !errors.Is(err, ErrNotFound) {
			t.Errorf("quyết định cho bản không có: muốn ErrNotFound, được %v", err)
		}
		mustDeliver(t, ctx, env.st, "b", 1, mk("h", 0, heldFor(ReasonAmbiguousEntity)))
		if _, err := env.st.Decide(ctx, Command{Key: "h", Decision: DecReject}); !errors.Is(err, ErrDecisionNotAllowed) {
			t.Errorf("quyết định không nêu người quyết: muốn bị từ chối (audit cần ai), được %v", err)
		}

		mustDeliver(t, ctx, env.st, "b", 2, mk("ok", 600))
		mustDeliver(t, ctx, env.st, "b", 3, mk("q", 700, quarantinedFor(ReasonUnreadableFile), withEntity(""), withDay(""), withValue("")))
		if _, err := env.st.Decide(ctx, Command{Key: "ok", Decision: DecReject, Actor: "pm-1"}); !errors.Is(err, ErrDecisionNotAllowed) {
			t.Errorf("REJECT bản ACCEPTED: muốn bị từ chối, được %v", err)
		}
		if _, err := env.st.Decide(ctx, Command{Key: "q", Decision: DecReject, Actor: "pm-1"}); !errors.Is(err, ErrDecisionNotAllowed) {
			t.Errorf("REJECT bản QUARANTINED: muốn bị từ chối (chỉ CORRECT; DISMISS chưa có), được %v", err)
		}
		got := mustDecide(t, ctx, env.st, Command{Key: "q", Decision: DecCorrect, Actor: "pm-1", Why: "nhập tay", Entity: "E1", OccurredOn: "2026-10-19", Value: &Quantity{Number: "900", Unit: "L"}})
		if got.Disposition != DispAccepted || got.Version != 2 || got.Value.Number != "900" {
			t.Errorf("CORRECT bản QUARANTINED: %+v, muốn ACCEPTED, version 2, 900 L", got)
		}
	})
}

func TestCorrect_MissingFieldOnStepForAccepted_IsReject(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("corr")
		mustDeliver(t, ctx, env.st, "b", 1, mk("q", 0, quarantinedFor(ReasonUnparseable), withEntity(""), withDay(""), withValue("")))
		_, err := env.st.Decide(ctx, Command{Key: "q", Decision: DecCorrect, Actor: "pm-1", Entity: "E1"})
		if !errors.Is(err, ErrInvalidItem) {
			t.Fatalf("muốn ErrInvalidItem, được %v", err)
		}
		wantRec(t, ctx, env.st, "q", DispQuarantined, ReasonUnparseable)
	})
}

func TestRetract_RecordThanhRetractedRoiKhoiTotalAndGroup(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("rtr")
		mustDeliver(t, ctx, env.st, "b", 1, mk("a", 0))
		mustRetract(t, ctx, env.st, "a")
		wantRec(t, ctx, env.st, "a", DispRetracted, "")
		wantTotal(t, ctx, env.st, "0")
		if !hasEvent(events(t, ctx, env.st, "a"), EventRetracted) {
			t.Error("lịch sử thiếu dòng thu hồi (ai, khi nào, vì sao)")
		}
		if err := env.st.Retract(ctx, "a", "ingest", "lần hai"); !errors.Is(err, ErrDecisionNotAllowed) {
			t.Errorf("thu hồi bản đã RETRACTED: muốn bị từ chối, được %v", err)
		}
		if err := env.st.Retract(ctx, "khong-co", "ingest", "x"); !errors.Is(err, ErrNotFound) {
			t.Errorf("thu hồi bản không có: muốn ErrNotFound, được %v", err)
		}
	})
}

func TestAmend_VersionEachVersionIncreaseHistoryKeeps(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("amd")
		mustDeliver(t, ctx, env.st, "b", 1, mk("a", 0, withValue("1000")))
		mustAmend(t, ctx, env.st, "a", mk("ignored", 0, withValue("1500"), withRaw("sửa a")))
		ra := wantRec(t, ctx, env.st, "a", DispAccepted, "")
		if ra.Version != 2 || ra.Value.Number != "1500" || ra.Raw != "sửa a" {
			t.Fatalf("sau sửa tin: %+v, muốn version 2, 1500, raw mới", ra)
		}
		wantTotal(t, ctx, env.st, "1500")
		if !hasEvent(events(t, ctx, env.st, "a"), EventAmended) {
			t.Error("lịch sử thiếu dòng sửa tin")
		}
		if err := env.st.Amend(ctx, "a", mk("a", 0, withValue("1500"), withRaw("sửa a")), "ingest", "y nguyên"); !errors.Is(err, ErrDecisionNotAllowed) {
			t.Errorf("sửa với nội dung không đổi: muốn bị từ chối (nguyên thủy không im lặng bỏ qua), được %v", err)
		}
		if err := env.st.Amend(ctx, "a", mk("a", 0, withKind("LA")), "ingest", "x"); !errors.Is(err, ErrInvalidItem) {
			t.Errorf("sửa với nội dung sai: muốn ErrInvalidItem, được %v", err)
		}
		mustRetract(t, ctx, env.st, "a")
		if err := env.st.Amend(ctx, "a", mk("a", 0, withRaw("sau thu hồi")), "ingest", "x"); !errors.Is(err, ErrDecisionNotAllowed) {
			t.Errorf("sửa bản đã RETRACTED: muốn bị từ chối, được %v", err)
		}
	})
}

func TestAmend_ChangeGroup_DeleteLevelAlreadyXet(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("amdp")
		mustBatch(t, ctx, env.st, mk("a", 0), mk("c", 30))
		keepBoth(t, ctx, env.st, "c")

		mustAmend(t, ctx, env.st, "a", mk("a", 0, withValue("2000"), withRaw("a 2000")))
		mustAmend(t, ctx, env.st, "c", mk("c", 30, withValue("2000"), withRaw("c 2000")))
		rc := wantHeldPD(t, ctx, env.st, "c", "a")
		if len(rc.ReviewedPairs) != 0 {
			t.Errorf("cặp đã xét còn sót sau khi nội dung đổi: %v", rc.ReviewedPairs)
		}
		wantTotal(t, ctx, env.st, "2000")
	})
}

func TestAmend_VersionKiaChangeNoiValidRoiTroAgain_LevelAlreadyXetNoSubLaneTroAgain(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("amdq")
		mustBatch(t, ctx, env.st, mk("a", 0), mk("c", 30))
		keepBoth(t, ctx, env.st, "c")
		wantTotal(t, ctx, env.st, "2000")
		mustAmend(t, ctx, env.st, "a", mk("a", 0, withValue("2000"), withRaw("a sang 2000")))
		if len(mustRecord(t, ctx, env.st, "c").ReviewedPairs) != 0 {
			t.Errorf("cặp đã xét với a còn sót sau khi a đổi nhóm: %v", mustRecord(t, ctx, env.st, "c").ReviewedPairs)
		}
		mustAmend(t, ctx, env.st, "a", mk("a", 0, withRaw("a trở lại 1000")))
		wantHeldPD(t, ctx, env.st, "c", "a")
		wantTotal(t, ctx, env.st, "1000")
	})
}

func TestLC65_TwoMoneyTrinhIngestLineThoi_SameCodeMsg(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		for round := 0; round < 60; round++ {
			ctx, _ := newCtx("lc65")
			same := mk("X-1", 0, withRaw("cùng tệp"))
			raceDeliver(t, ctx, env.st, same, same)
			recs := mustRecords(t, ctx, env.st)
			led, _ := env.st.Ledger(ctx, "")
			if len(recs) != 1 || len(led) != 2 {
				t.Fatalf("(i) vòng %d: %d bản ghi, %d dòng sổ; muốn 1 và 2", round, len(recs), len(led))
			}
			outs := map[Outcome]int{led[0].Outcome: 1}
			outs[led[1].Outcome]++
			if outs[OutcomeAccepted] != 1 || outs[OutcomeDuplicate] != 1 {
				t.Fatalf("(i) vòng %d: kết cục %v, muốn một ACCEPTED và một DUPLICATE", round, outs)
			}

			ctx2, _ := newCtx("lc65b")
			a, b := mk("X-1", 0, withRaw("nội dung một")), mk("X-1", 10, withRaw("nội dung hai"), withEntity("E2"))
			if round%2 == 1 {
				a, b = b, a
			}
			raceDeliver(t, ctx2, env.st, a, b)
			recs = mustRecords(t, ctx2, env.st)
			if len(recs) != 2 {
				t.Fatalf("(ii) vòng %d: %d bản ghi, muốn 2 (một giữ khoá X-1, một mang khoá có hậu tố băm): không mất đơn vị", round, len(recs))
			}
			held, accepted := 0, 0
			for _, r := range recs {
				switch {
				case r.Key == "X-1" && r.Disposition == DispAccepted:
					accepted++
				case strings.HasPrefix(r.Key, "X-1~") && r.Disposition == DispHeld && r.Reason == ReasonIDConflict:
					held++
				}
			}
			if accepted != 1 || held != 1 {
				t.Fatalf("(ii) vòng %d: %v, muốn một bản ACCEPTED giữ khoá X-1 và một HELD id_conflict khoá có hậu tố", round, dispOf(recs))
			}
		}
	})
}

func TestAmend_VersionJustChangeGroupRoiTroAgain_LevelAlreadyXetOfMainNoNoSubLaneTroAgain(t *testing.T) {
	forEachStore(t, func(t *testing.T, env storeEnv) {
		ctx, _ := newCtx("amdr")
		mustBatch(t, ctx, env.st, mk("a", 0), mk("c", 30))
		keepBoth(t, ctx, env.st, "c")
		mustAmend(t, ctx, env.st, "c", mk("c", 30, withValue("2000"), withRaw("c sang 2000")))
		if got := mustRecord(t, ctx, env.st, "c").ReviewedPairs; len(got) != 0 {
			t.Errorf("cặp đã xét của c còn sót sau khi c đổi nhóm: %v", got)
		}
		mustAmend(t, ctx, env.st, "c", mk("c", 30, withRaw("c trở lại 1000")))
		wantHeldPD(t, ctx, env.st, "c", "a")
		wantTotal(t, ctx, env.st, "1000")
	})
}
