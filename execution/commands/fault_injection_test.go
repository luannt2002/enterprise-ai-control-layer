package commands

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

const (
	fpBeforeBegin     = "before_begin"
	fpInTxAuditInsert = "in_tx_audit_insert"
	fpCommitAckLost   = "commit_ack_lost"
	fpReplyLost       = "reply_lost"
	fpCommitDelayed   = "commit_delayed"
	fpReadbackFail    = "readback_fail"
	fpReadbackStale   = "readback_stale"
	fpRaceBarrier     = "race_barrier"
	fpTraceSaveFail   = "trace_save_fail"
)

var faultPoints = []string{fpBeforeBegin, fpInTxAuditInsert, fpCommitAckLost, fpReplyLost, fpCommitDelayed,
	fpReadbackFail, fpReadbackStale, fpRaceBarrier, fpTraceSaveFail}

func validFaultPoint(p string) bool {
	for _, x := range faultPoints {
		if x == p {
			return true
		}
	}
	return false
}

const raoWait = 5 * time.Second

type rao struct {
	n        int
	wait     time.Duration
	mu       sync.Mutex
	arrived  int
	released bool
	release  chan struct{}
	timedOut atomic.Bool
}

func newRao(n int, wait time.Duration) *rao {
	return &rao{n: n, wait: wait, release: make(chan struct{})}
}

func (b *rao) await() error {
	b.mu.Lock()
	b.arrived++
	if b.arrived == b.n {
		b.released = true
		close(b.release)
	}
	b.mu.Unlock()
	select {
	case <-b.release:
		return nil
	case <-time.After(b.wait):
		b.timedOut.Store(true)
		return fmt.Errorf("rào F7: chỉ %d trong %d lần tới rào trong hạn %s", b.arrivedCount(), b.n, b.wait)
	}
}

func (b *rao) arrivedCount() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.arrived
}

func (b *rao) isReleased() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.released
}

type faultCtl struct {
	point string
	rao   *rao

	mu                sync.Mutex
	fired             bool
	reached           map[string]int
	held              []func()
	traceSaveFailures int
	restarts          int
}

func newFaultCtl(point string, parallel int, wait time.Duration) (*faultCtl, error) {
	if point != "" && !validFaultPoint(point) {
		return nil, fmt.Errorf("điểm chèn lỗi lạ %q (chín tên hợp lệ: %v)", point, faultPoints)
	}
	if point == fpRaceBarrier && parallel < 2 {
		return nil, fmt.Errorf("race_barrier cần parallel >= 2, được %d", parallel)
	}
	if point != fpRaceBarrier && parallel != 0 {
		return nil, fmt.Errorf("parallel chỉ dùng với race_barrier (điểm %q)", point)
	}
	c := &faultCtl{point: point, reached: map[string]int{}}
	if point == fpRaceBarrier {
		c.rao = newRao(parallel, wait)
	}
	return c, nil
}

func (c *faultCtl) reach(p string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.reached[p]++
	if p != c.point || c.fired {
		return false
	}
	c.fired = true
	return true
}

func (c *faultCtl) reachedCount(p string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.reached[p]
}

func (c *faultCtl) didFire() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.fired
}

func (c *faultCtl) hold(fn func()) {
	c.mu.Lock()
	c.held = append(c.held, fn)
	c.mu.Unlock()
}

func (c *faultCtl) releaseHeld() {
	c.mu.Lock()
	fns := c.held
	c.held = nil
	c.mu.Unlock()
	for _, f := range fns {
		f()
	}
}

type faultStore struct {
	inner Store
	ctl   *faultCtl

	mu             sync.Mutex
	writeUnitCalls int
	auditWrites    int
	innerWrites    int
}

var _ Store = (*faultStore)(nil)

func (s *faultStore) bump(f func()) { s.mu.Lock(); f(); s.mu.Unlock() }

func (s *faultStore) counters() (writeUnits, audits int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeUnitCalls, s.auditWrites
}

func (s *faultStore) FindLedger(ctx context.Context, caller, commandID string) (LedgerRecord, bool, error) {
	return s.inner.FindLedger(ctx, caller, commandID)
}

func (s *faultStore) FindOpenTicket(ctx context.Context, subjectKey, metric, day string) (TicketRef, bool, error) {
	return s.inner.FindOpenTicket(ctx, subjectKey, metric, day)
}

func (s *faultStore) WriteTicket(ctx context.Context, u WriteUnit) error {
	s.bump(func() { s.writeUnitCalls++ })
	if s.ctl.rao != nil {
		if err := s.ctl.rao.await(); err != nil {
			return fmt.Errorf("%w: %v", ErrBeforeCommit, err)
		}
	}
	if s.ctl.reach(fpBeforeBegin) {
		return fmt.Errorf("%w: F1 before_begin: lớp lưu trữ báo lỗi trước khi mở giao dịch", ErrBeforeCommit)
	}
	if s.ctl.reach(fpCommitDelayed) {
		held := context.WithoutCancel(ctx)
		s.ctl.hold(func() {
			s.bump(func() { s.innerWrites++ })
			_ = s.inner.WriteTicket(held, u)
		})
		return fmt.Errorf("%w: F5 commit_delayed: COMMIT đến sau khi pipeline đã báo UNKNOWN", ErrCommitUnknown)
	}
	s.bump(func() { s.innerWrites++ })
	err := s.inner.WriteTicket(ctx, u)
	if err == nil && s.ctl.reach(fpCommitAckLost) {
		return fmt.Errorf("%w: F3 commit_ack_lost: đã commit nhưng ack bị mất", ErrCommitUnknown)
	}
	return err
}

func (s *faultStore) ReadBack(ctx context.Context, caller, commandID, ticketID string) (Stored, error) {
	if s.ctl.reach(fpReadbackFail) {
		return Stored{}, errors.New("F6 readback_fail: đọc lại hỏng")
	}
	if s.ctl.reach(fpReadbackStale) {
		return Stored{}, nil
	}
	return s.inner.ReadBack(ctx, caller, commandID, ticketID)
}

func (s *faultStore) WriteAudit(ctx context.Context, a Audit) error {
	s.bump(func() { s.auditWrites++ })
	return s.inner.WriteAudit(ctx, a)
}

type traceSaver interface {
	Save(ctx context.Context, out Outcome) error
}

type memTraceSaver struct {
	mu    sync.Mutex
	saved []string
}

func (m *memTraceSaver) Save(_ context.Context, out Outcome) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.saved = append(m.saved, out.Result.TraceID)
	return nil
}

type faultTraceSaver struct {
	inner traceSaver
	ctl   *faultCtl
}

func (f *faultTraceSaver) Save(ctx context.Context, out Outcome) error {
	if f.ctl.reach(fpTraceSaveFail) {
		return errors.New("F8 trace_save_fail: kho vết lỗi khi lưu vết của lượt")
	}
	return f.inner.Save(ctx, out)
}

type faultWorld struct {
	t    *testing.T
	mem  *memStore
	fs   *faultStore
	ctl  *faultCtl
	pipe *Pipeline
}

func newFaultWorld(t *testing.T, point string, parallel int, wait time.Duration) *faultWorld {
	t.Helper()
	ctl, err := newFaultCtl(point, parallel, wait)
	if err != nil {
		t.Fatal(err)
	}
	mem := newMemStore()
	if point == fpInTxAuditInsert {
		mem.failAuditInTx = 1
	}
	fs := &faultStore{inner: mem, ctl: ctl}
	data := &mutableData{facts: buildFacts(1), dir: buildDirectory(1)}
	p, err := New(Deps{
		Tenant: string(tenantA), Location: ict, Tool: testTool(), Policy: testPolicy(), Catalog: testCatalog(t),
		Facts: data, Directory: data, Store: fs, PackVersion: "pack-test", CodeVersion: "code-test",
		Now: func() time.Time { return fixedNow },
	})
	if err != nil {
		t.Fatal(err)
	}
	return &faultWorld{t: t, mem: mem, fs: fs, ctl: ctl, pipe: p}
}

func (w *faultWorld) run(pr contracts.Principal, r Request) Outcome {
	return w.pipe.Run(context.Background(), pr, r)
}

func TestFaultInjectionChinNameDiem(t *testing.T) {
	want := []string{"before_begin", "in_tx_audit_insert", "commit_ack_lost", "reply_lost", "commit_delayed",
		"readback_fail", "readback_stale", "race_barrier", "trace_save_fail"}
	if len(faultPoints) != len(want) {
		t.Fatalf("muốn đúng chín điểm, có %d", len(faultPoints))
	}
	for i, p := range want {
		if faultPoints[i] != p || !validFaultPoint(p) {
			t.Fatalf("điểm %d: %q, muốn %q", i, faultPoints[i], p)
		}
	}
	for _, bad := range []string{"", "before-begin", "BEFORE_BEGIN", "f1", "commit"} {
		if validFaultPoint(bad) {
			t.Fatalf("tên %q không được hợp lệ", bad)
		}
	}
	if _, err := newFaultCtl("điểm_lạ", 0, time.Second); err == nil {
		t.Fatal("điểm lạ phải bị từ chối")
	}
	if _, err := newFaultCtl(fpRaceBarrier, 1, time.Second); err == nil {
		t.Fatal("race_barrier với parallel < 2 phải bị từ chối")
	}
	if _, err := newFaultCtl(fpBeforeBegin, 3, time.Second); err == nil {
		t.Fatal("parallel chỉ dùng với race_barrier")
	}
}

func TestFaultInjectionReachValidSingleLane(t *testing.T) {
	c, err := newFaultCtl(fpReadbackFail, 0, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if c.reach(fpBeforeBegin) || c.reach(fpReadbackStale) {
		t.Fatal("điểm không được chọn không được bắn")
	}
	if !c.reach(fpReadbackFail) {
		t.Fatal("lần đầu tới điểm đã chọn phải bắn")
	}
	if c.reach(fpReadbackFail) || c.reach(fpReadbackFail) {
		t.Fatal("điểm đã bắn rồi không được bắn lần nữa")
	}
	if c.reachedCount(fpReadbackFail) != 3 || !c.didFire() {
		t.Fatalf("thống kê đi-tới: được %d, muốn 3", c.reachedCount(fpReadbackFail))
	}
}

func TestFaultInjectionF1VersionBeforeWhenOpenGiaoDich(t *testing.T) {
	w := newFaultWorld(t, fpBeforeBegin, 0, time.Second)
	dir := user("p-1", "director", "")
	o := w.run(dir, req(1, "EX-03", day1))
	wantFail(t, o, StatusFailed, ReasonStoreUnavailable)
	if w.fs.innerWrites != 0 || w.mem.countOpen(tenantA) != 0 || w.mem.countLedger(tenantA) != 0 {
		t.Fatalf("F1 phải bắn trước kho gốc: innerWrites=%d phiếu=%d sổ lệnh=%d", w.fs.innerWrites, w.mem.countOpen(tenantA), w.mem.countLedger(tenantA))
	}
	if wr, _ := w.fs.counters(); wr != 1 {
		t.Fatalf("bộ đếm (1) tăng ngay lúc gọi kể cả khi F1: được %d, muốn 1", wr)
	}
	wantDone(t, w.run(dir, req(1, "EX-03", day1)), false)
	if w.fs.innerWrites != 1 || w.mem.countOpen(tenantA) != 1 {
		t.Fatalf("lời gọi sau F1 phải chạy thường: innerWrites=%d phiếu=%d", w.fs.innerWrites, w.mem.countOpen(tenantA))
	}
	if w.ctl.reachedCount(fpBeforeBegin) != 2 {
		t.Fatalf("hai lời gọi đã đi tới F1, được %d", w.ctl.reachedCount(fpBeforeBegin))
	}
}

func TestFaultInjectionErrorGoiRejectedBeforeNoLamLostTurnVersion(t *testing.T) {
	w := newFaultWorld(t, fpBeforeBegin, 0, time.Second)
	wantFail(t, w.run(user("p-7", "site_engineer", "PRJ-A"), req(1, "EX-03", day1)), StatusFailed, ReasonPermissionDenied)
	if w.ctl.didFire() || w.ctl.reachedCount(fpBeforeBegin) != 0 {
		t.Fatal("lời gọi bị từ chối ở C4 không được đi tới F1")
	}
	wantFail(t, w.run(user("p-1", "director", ""), req(2, "EX-03", day1)), StatusFailed, ReasonStoreUnavailable)
	if !w.ctl.didFire() {
		t.Fatal("F1 phải bắn ở lời gọi đầu tiên đi tới nó")
	}
}

func TestFaultInjectionF2VersionInUnitWrite(t *testing.T) {
	w := newFaultWorld(t, fpInTxAuditInsert, 0, time.Second)
	dir := user("p-1", "director", "")
	wantFail(t, w.run(dir, req(1, "EX-03", day1)), StatusFailed, ReasonStoreUnavailable)
	if w.fs.innerWrites != 1 {
		t.Fatalf("F2 bắn trong kho gốc: innerWrites=%d, muốn 1", w.fs.innerWrites)
	}
	w.mem.mu.Lock()
	left := w.mem.failAuditInTx
	w.mem.mu.Unlock()
	if left != 0 {
		t.Fatalf("lần INSERT audit đã tiêu thụ lượt bắn, còn %d", left)
	}
	if w.mem.countOpen(tenantA) != 0 || w.mem.countLedger(tenantA) != 0 || len(w.mem.audits(tenantA, AuditExecuted, "", "")) != 0 {
		t.Fatal("F2 phải huỷ cả ba dòng: phiếu, sổ lệnh, audit EXECUTED")
	}
	wantDone(t, w.run(dir, req(1, "EX-03", day1)), false)
	if w.mem.countOpen(tenantA) != 1 {
		t.Fatal("lời gọi sau F2 phải chạy thường")
	}
}

func TestFaultInjectionF2NoVersionWhenNotYetToiInsertAudit(t *testing.T) {
	w := newFaultWorld(t, fpInTxAuditInsert, 0, time.Second)
	dir := user("p-1", "director", "")

	wantFail(t, w.run(dir, req(1, "EX-03", day1)), StatusFailed, ReasonStoreUnavailable)
	wantDone(t, w.run(dir, req(2, "EX-03", day1)), false)
	w.mem.mu.Lock()
	w.mem.failAuditInTx = 1
	w.mem.mu.Unlock()

	u := WriteUnit{
		Ticket: TicketRecord{ID: "t-x", Status: TicketOpen, SubjectKey: "EX-04", Metric: "issue_vs_measured", Day: day1, CommandID: cmdID(2), CreatedBy: "p-1"},
		Ledger: LedgerRecord{Caller: "p-1", CommandID: cmdID(2), Fingerprint: "f", TicketID: "t-x"},
	}
	err := w.mem.WriteTicket(contracts.WithTenant(context.Background(), tenantA), u)
	if !errors.Is(err, ErrUniqueViolation) {
		t.Fatalf("muốn vi phạm khoá duy nhất ở INSERT sổ lệnh, được %v", err)
	}
	w.mem.mu.Lock()
	left := w.mem.failAuditInTx
	w.mem.mu.Unlock()
	if left != 1 {
		t.Fatalf("hỏng ở INSERT sổ lệnh không được tiêu thụ lượt bắn F2: còn %d, muốn 1", left)
	}
}

func TestFaultInjectionF3CommitRoiEachBaoError(t *testing.T) {
	w := newFaultWorld(t, fpCommitAckLost, 0, time.Second)
	dir := user("p-1", "director", "")
	wantFail(t, w.run(dir, req(1, "EX-03", day1)), StatusUnknown, ReasonCommitUnknown)
	if w.mem.countOpen(tenantA) != 1 || w.mem.countLedger(tenantA) != 1 || w.fs.innerWrites != 1 {
		t.Fatalf("F3 phải bắn SAU commit: phiếu=%d sổ lệnh=%d innerWrites=%d", w.mem.countOpen(tenantA), w.mem.countLedger(tenantA), w.fs.innerWrites)
	}
	wantDone(t, w.run(dir, req(1, "EX-03", day1)), true)
	if w.mem.countOpen(tenantA) != 1 {
		t.Fatal("gửi lại sau F3 không được tạo phiếu thứ hai")
	}
}

func TestFaultInjectionF5CommitDenMuon(t *testing.T) {
	w := newFaultWorld(t, fpCommitDelayed, 0, time.Second)
	dir := user("p-1", "director", "")
	wantFail(t, w.run(dir, req(1, "EX-03", day1)), StatusUnknown, ReasonCommitUnknown)
	if w.mem.countOpen(tenantA) != 0 || w.fs.innerWrites != 0 {
		t.Fatalf("COMMIT bị giữ: kho chưa được có gì, được phiếu=%d innerWrites=%d", w.mem.countOpen(tenantA), w.fs.innerWrites)
	}
	w.ctl.releaseHeld()
	if w.mem.countOpen(tenantA) != 1 || w.fs.innerWrites != 1 {
		t.Fatalf("sau khi thả: phải có đúng 1 phiếu, được phiếu=%d innerWrites=%d", w.mem.countOpen(tenantA), w.fs.innerWrites)
	}
	wantDone(t, w.run(dir, req(1, "EX-03", day1)), true)
	if w.mem.countOpen(tenantA) != 1 {
		t.Fatal("tổng cộng đúng một phiếu, không hai")
	}
}

func TestFaultInjectionF6ReplayError(t *testing.T) {
	w := newFaultWorld(t, fpReadbackFail, 0, time.Second)
	dir := user("p-1", "director", "")
	wantFail(t, w.run(dir, req(1, "EX-03", day1)), StatusUnknown, ReasonReadbackUnavailable)
	if w.mem.countOpen(tenantA) != 1 {
		t.Fatal("F6 bắn SAU commit: phiếu phải có")
	}
	wantDone(t, w.run(dir, req(1, "EX-03", day1)), true)
	if w.ctl.reachedCount(fpReadbackFail) != 2 {
		t.Fatalf("hai lượt đã đi tới đọc lại, được %d", w.ctl.reachedCount(fpReadbackFail))
	}
}

func TestFaultInjectionF6ReplayLegacy(t *testing.T) {
	w := newFaultWorld(t, fpReadbackStale, 0, time.Second)
	dir := user("p-1", "director", "")
	wantFail(t, w.run(dir, req(1, "EX-03", day1)), StatusUnknown, ReasonVerifyMismatch)
	if n := len(w.mem.audits(tenantA, AuditVerifyFailed, "", "")); n != 1 {
		t.Fatalf("audit VERIFY_FAILED: được %d, muốn 1", n)
	}
	if w.mem.countOpen(tenantA) != 1 {
		t.Fatal("phiếu đã commit; chỉ phần đọc lại bị cũ")
	}
}

func TestFaultInjectionF7ThaSameLuc(t *testing.T) {
	const n = 3
	w := newFaultWorld(t, fpRaceBarrier, n, 5*time.Second)
	out := make([]Outcome, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i] = w.run(user("p-1", "director", ""), req(10+i, "EX-03", day1))
		}()
	}
	wg.Wait()
	if w.ctl.rao.arrivedCount() != n || !w.ctl.rao.isReleased() || w.ctl.rao.timedOut.Load() {
		t.Fatalf("rào phải giữ đủ %d lời gọi rồi thả: đến=%d thả=%v hết hạn=%v", n, w.ctl.rao.arrivedCount(), w.ctl.rao.isReleased(), w.ctl.rao.timedOut.Load())
	}
	if wr, _ := w.fs.counters(); wr != n {
		t.Fatalf("cả %d lời gọi phải tới đơn vị ghi (không lần nào bị chặn trước C6): được %d", n, wr)
	}
	done, dup := 0, 0
	for _, o := range out {
		switch {
		case o.Result.Status == StatusDone:
			done++
		case o.Result.ReasonCode == ReasonDuplicateOpenTicket:
			dup++
		}
	}
	if done != 1 || dup != n-1 || w.mem.countOpen(tenantA) != 1 {
		t.Fatalf("muốn 1 DONE và %d DUPLICATE_OPEN_TICKET, được %d và %d; phiếu=%d", n-1, done, dup, w.mem.countOpen(tenantA))
	}
}

func TestFaultInjectionF7NoFullErrorGoiIsDo(t *testing.T) {
	w := newFaultWorld(t, fpRaceBarrier, 2, 150*time.Millisecond)
	o := w.run(user("p-1", "director", ""), req(1, "EX-03", day1))
	if !w.ctl.rao.timedOut.Load() {
		t.Fatal("rào phải ghi nhận hết hạn để ca ĐỎ")
	}
	wantFail(t, o, StatusFailed, ReasonStoreUnavailable)
	if w.mem.countOpen(tenantA) != 0 {
		t.Fatal("lời gọi bị rào chặn không được ghi gì")
	}
}

func TestFaultInjectionF2PGVersionMidInsertNumberCommandAndInsertAudit(t *testing.T) {
	e := newScratchEnv(t, "chenloi")
	tn := e.tenant("f2")
	ctl, err := newFaultCtl(fpInTxAuditInsert, 0, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, e, tn, richUnit(1, "p-1", "EX-03"))
	e.pg.beforeAuditInsert = func() error {
		if ctl.reach(fpInTxAuditInsert) {
			return errors.New("F2 in_tx_audit_insert: INSERT audit bị từ chối giữa giao dịch")
		}
		return nil
	}
	defer func() { e.pg.beforeAuditInsert = nil }()
	if err := e.pg.WriteTicket(ctxOf(tn), richUnit(1, "p-1", "EX-04")); !errors.Is(err, ErrUniqueViolation) {
		t.Fatalf("muốn vi phạm khoá chính của sổ lệnh, được %v", err)
	}
	if ctl.reachedCount(fpInTxAuditInsert) != 0 || ctl.didFire() {
		t.Fatal("hỏng ở INSERT sổ lệnh thì không được tới móc F2 (móc đứng SAU hai INSERT đầu)")
	}
	u := richUnit(2, "p-1", "EX-05")
	if err := e.pg.WriteTicket(ctxOf(tn), u); !errors.Is(err, ErrBeforeCommit) {
		t.Fatalf("F2 phải làm đơn vị ghi hỏng TRƯỚC COMMIT, được %v", err)
	}
	if ctl.reachedCount(fpInTxAuditInsert) != 1 || !ctl.didFire() {
		t.Fatalf("móc phải được gọi đúng một lần, được %d", ctl.reachedCount(fpInTxAuditInsert))
	}
	if e.openTickets(tn) != 1 || e.ledgerRows(tn) != 1 || e.auditRows(tn, AuditExecuted, "", "") != 1 {
		t.Fatalf("F2 huỷ cả ba dòng của đơn vị bị hỏng: phiếu=%d sổ lệnh=%d EXECUTED=%d, muốn 1 mỗi loại (chỉ đơn vị (1))",
			e.openTickets(tn), e.ledgerRows(tn), e.auditRows(tn, AuditExecuted, "", ""))
	}
	mustWrite(t, e, tn, u)
	if ctl.reachedCount(fpInTxAuditInsert) != 2 || e.openTickets(tn) != 2 {
		t.Fatalf("lần gửi lại ghi bình thường: móc được gọi %d lần, phiếu=%d", ctl.reachedCount(fpInTxAuditInsert), e.openTickets(tn))
	}
}

func TestFaultInjectionF8VersionCellLaneSaveTraceStartMoney(t *testing.T) {
	ctl, err := newFaultCtl(fpTraceSaveFail, 0, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	mem := &memTraceSaver{}
	var sv traceSaver = &faultTraceSaver{inner: mem, ctl: ctl}
	if err := sv.Save(context.Background(), Outcome{Result: Result{TraceID: "t-1"}}); err == nil {
		t.Fatal("lần lưu vết đầu tiên phải hỏng")
	}
	if err := sv.Save(context.Background(), Outcome{Result: Result{TraceID: "t-2"}}); err != nil {
		t.Fatalf("lần lưu sau chạy thường: %v", err)
	}
	if len(mem.saved) != 1 || mem.saved[0] != "t-2" || ctl.reachedCount(fpTraceSaveFail) != 2 {
		t.Fatalf("chỉ lượt sau được lưu: %v (đi tới %d lần)", mem.saved, ctl.reachedCount(fpTraceSaveFail))
	}
}
