---
name: may-luannt-pc-tran-ram-agent
description: "luannt-pc 16GB RAM — 10/11 sigforge nới tối đa 5 subagent (Go vẫn 1 flock); việc khác: từ 26/10 user chốt 1 agent chính + TỐI ĐA 2 subagent song song (kể cả agent chỉ-đọc); build/test Go qua flock+RAM guard; 5 agent build Go song song từng làm earlyoom giết VS Code/Chrome, phải reboot (14/10)"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 2ebc6723-fe8a-44b4-93c1-91c9f41133fc
  modified: 2026-11-10T08:56:59.276Z
---

**Đo RAM đúng cách:** `grep MemAvailable /proc/meminfo`. Đừng đọc cột của `free -m` bằng mắt. Ngày 10/11 đã đọc nhầm cột `free`
(2623MB) thành available (thực là 7748MB), rồi giữ agent lại oan; chủ dự án phải hỏi lại "ram còn khá mà?".

**Nới 10/11/2026 (user nói rõ, việc sigforge): tối đa 5 subagent Opus 5.5 effort max song song, "vừa làm vừa audit".** Điều kiện giữ: mọi `go` qua MỘT `flock /tmp/claude-1000/agent-go.lock` (build tuần tự, không lặp sự cố 14/10) · đo `free -m` MemAvailable ≥ 3000MB trước mỗi lần phóng (đo lúc nới: 6579MB). Việc khác ngoài sigforge chưa được nới ⇒ vẫn theo trần 26/10 dưới đây.

**Trần 26/10/2026 (user nói rõ): 1 agent chính + tối đa 2 subagent chạy song song — áp cho MỌI loại subagent, kể cả agent chỉ-đọc.** Lúc đó đang chạy 4 agent audit chỉ-đọc + 2 routine qwen cùng lúc; user: "giảm agent song song lại, 1 agent chính + 2 song song thôi nhé". Cần nhiều lát việc hơn → xếp hàng chạy nối tiếp, không bung ra. Quy tắc 21/10 bên dưới ("agent chỉ-đọc cứ tăng") đã bị thay thế.

On luannt-pc (12 cores, 15.9GB RAM, 8GB swap), never run more than 3 subagents that build/test Go at once.

The cap below was on parallel Go builds, not on agent count. On 21/10 the user said: "số agent làm việc song song nó khác số song song đi build dự án … cứ tăng lên". Read-only agents (read/grep, no `go`) run in-process and are cheap; that day the Claude process was ~400MB with 10 read-only workflow agents allowed. Still check MemAvailable ≥ 3000MB first, because other routines (dew track-*, ~1GB each) share the box.

- Before each dispatch, check `free -m`. MemAvailable must be at least 3000MB.
- Every Go build/test from agents goes through a guard script:
  - It holds a global `flock` with 2 slots, waits until MemAvailable is at least 3000MB, and sets GOMAXPROCS=2, GOMEMLIMIT=2GiB, -p=2.
  - For agent-cli it is `.superpowers/sdd/2026-10-14-multi-session-multi-project/go.sh`.
  - It exits rc=75 when the wait times out. The agent then reports BLOCKED; it must not call `go` directly to get around it.
- `-race` and E2E scripts (which build a 130MB binary and start servers) run once at the end, not every TDD round.
- Lock form to give agents: `flock /tmp/claude-1000/agent-go.lock env … go …`.
  - `flock 9 <cmd>` is a different thing: when a command follows, flock reads `9` as a lock-file name, not an fd. It created an empty file `9` in a worktree (22/10).
  - The fd form is `exec 9>lock; flock 9` with no command after it.

**Why:** on 14/10 at 15:53, 5 agents ran Go builds/tests in parallel (-race, E2E). The swap was already almost full from the user's desktop apps and old codex/claude sessions on a machine that had been up 9 days.
- RAM available dropped to 1.5GB and swap free to 0.
- earlyoom sent SIGTERM to the user's ChatGPT, VS Code and Chrome.
- The user had to reboot.
- The user said: "ăn hết ram server rồi … đừng có ngu nữa nhé".

**How to apply:**
- Count running agents before every dispatch, and queue work instead of fanning out.
- A load average below the core count does not mean RAM is fine. Measure MemAvailable and swap free; swap was full 8 minutes before the crash.
- After a reboot, check `journalctl -b -1 -u earlyoom` for what was killed.

Related: [[tri-dut-diem-khong-fix-tam]], [[khong-dung-man-hinh-user]].
