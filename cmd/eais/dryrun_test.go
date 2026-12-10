package main

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type chayThuResult struct {
	code  int
	out   string
	calls []string
}

func (r chayThuResult) called(sub string) bool {
	for _, c := range r.calls {
		if strings.Contains(c, sub) {
			return true
		}
	}
	return false
}

func (r chayThuResult) composeCalls() []string {
	var out []string
	for _, c := range r.calls {
		if strings.HasPrefix(c, "docker compose ") {
			out = append(out, c)
		}
	}
	return out
}

type fakeContainer struct {
	id, name, project, status string
}

const defaultPGContainer = "eais-pg"

func pgContainerName(env []string) string {
	name := ""
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, "EAIS_PG_CONTAINER="); ok {
			name = v
		}
	}
	if name == "" {
		return defaultPGContainer
	}
	return name
}

func runChayThu(t *testing.T, dockerRunning bool, env ...string) chayThuResult {
	t.Helper()
	return runChayThuScript(t, repoPath("scripts/chay-thu.sh"), dockerRunning, env...)
}

func runChayThuScript(t *testing.T, script string, dockerRunning bool, env ...string) chayThuResult {
	t.Helper()
	var containers []fakeContainer
	if dockerRunning {
		containers = []fakeContainer{{id: "0123456789ab", name: pgContainerName(env), status: "running"}}
	}
	return runChayThuDocker(t, script, containers, env...)
}

type chayThuRun struct {
	cmd       *exec.Cmd
	out       *bytes.Buffer
	callsPath string
	exited    chan struct{}
	err       error
}

func newChayThuRun(t *testing.T, script string, containers []fakeContainer, env ...string) *chayThuRun {
	t.Helper()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Fatalf("cần bash để chạy scripts/chay-thu.sh: %v", err)
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	tmp := filepath.Join(dir, "tmp")
	lock := filepath.Join(dir, "lock")
	for _, d := range []string{bin, tmp, lock} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	callsPath := filepath.Join(dir, "calls.log")
	stub := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	stub("docker", `echo "docker $* [EAIS_PG_CONTAINER=${EAIS_PG_CONTAINER-} EAIS_PG_PORT=${EAIS_PG_PORT-}]" >> "$FAKE_CALLS"
if [ "$1" = compose ] && [ -n "${FAKE_DOCKER_DOWN_HOLD-}" ]; then
	for a in "$@"; do
		if [ "$a" = down ]; then
			: > "$FAKE_DOCKER_DOWN_HOLD.dang-giu"
			i=0
			while [ ! -e "$FAKE_DOCKER_DOWN_HOLD" ] && [ $i -lt 600 ]; do sleep 0.05; i=$((i + 1)); done
		fi
	done
fi
if [ "$1" = ps ]; then
	all='' name='' label='' status='' fmt='' prev=''
	for a in "$@"; do
		f=''
		case $a in
		-a | --all | -aq | -qa) all=1 ;;
		--format=*) fmt=${a#--format=} ;;
		--filter=*) f=${a#--filter=} ;;
		*) if [ "$prev" = --filter ]; then f=$a; elif [ "$prev" = --format ]; then fmt=$a; fi ;;
		esac
		case $f in
		name=*) name=${f#name=} ;;
		label=*) label=${f#label=} ;;
		status=*) status=${f#status=} ;;
		esac
		prev=$a
	done
	printf '%s\n' "${FAKE_CONTAINERS-}" | while read -r id cname cproj cstat; do
		[ -n "$id" ] || continue
		if [ -z "$all" ] && [ -z "$status" ]; then
			case $cstat in running | paused | restarting) ;; *) continue ;; esac
		fi
		[ -z "$status" ] || [ "$status" = "$cstat" ] || continue
		[ -z "$name" ] || [ "$name" = "^/$cname\$" ] || continue
		case $label in
		'') ;;
		com.docker.compose.project=*) [ "${label#com.docker.compose.project=}" = "$cproj" ] || continue ;;
		com.docker.compose.project) [ "$cproj" != - ] || continue ;;
		*) continue ;;
		esac
		if [ -n "$fmt" ]; then echo "$cname"; else echo "$id"; fi
	done
fi
exit 0
`)

	stub("go", `{ printf 'go'; for a in "$@"; do printf ' [%s]' "$a"; done; echo; } >> "$FAKE_CALLS"
if [ -n "${FAKE_GO_HOLD-}" ]; then
	: > "$FAKE_GO_HOLD.dang-giu"
	i=0
	while [ ! -e "$FAKE_GO_HOLD" ] && [ $i -lt 600 ]; do sleep 0.05; i=$((i + 1)); done
fi
if [ -n "${FAKE_EAIS-}" ]; then
	case $1 in
	build)
		prev=''
		for a in "$@"; do
			if [ "$prev" = -o ]; then cp "$FAKE_EAIS" "$a" && chmod +x "$a"; fi
			prev=$a
		done
		exit 0 ;;
	run) exit 0 ;;
	esac
fi
exit 42
`)
	stub("curl", "exit 0\n")
	var fake []string
	for _, c := range containers {
		project := c.project
		if project == "" {
			project = "-"
		}
		fake = append(fake, c.id+" "+c.name+" "+project+" "+c.status)
	}
	pathTail, rest := os.Getenv("PATH"), []string(nil)
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, "PATH="); ok {
			pathTail = v
		} else {
			rest = append(rest, e)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, "bash", "--noprofile", "--norc", script)
	cmd.WaitDelay = 5 * time.Second
	cmd.Env = append([]string{"PATH=" + bin + ":" + pathTail, "HOME=" + os.Getenv("HOME"), "TMPDIR=" + tmp, "EAIS_LOCK_DIR=" + lock, "FAKE_CALLS=" + callsPath,
		"FAKE_CONTAINERS=" + strings.Join(fake, "\n"),
		"EAIS_WORK=" + filepath.Join(dir, "work"), "EAIS_PG_PORT=" + freePort(t)}, rest...)
	out := &bytes.Buffer{}
	cmd.Stdout, cmd.Stderr = out, out
	return &chayThuRun{cmd: cmd, out: out, callsPath: callsPath}
}

func (c *chayThuRun) start(t *testing.T) {
	t.Helper()
	if err := c.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	c.exited = make(chan struct{})
	go func() {
		c.err = c.cmd.Wait()
		close(c.exited)
	}()
}

func (c *chayThuRun) wait(t *testing.T) chayThuResult {
	t.Helper()
	<-c.exited
	code := 0
	if ee, ok := c.err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if c.err != nil {
		t.Fatal(c.err)
	}
	raw, _ := os.ReadFile(c.callsPath)
	var calls []string
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if l != "" {
			calls = append(calls, l)
		}
	}
	return chayThuResult{code: code, out: c.out.String(), calls: calls}
}

func (c *chayThuRun) choDangGiu(t *testing.T, marker string) {
	t.Helper()
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if _, err := os.Stat(marker + ".dang-giu"); err == nil {
			return
		}
		select {
		case <-c.exited:
			t.Fatalf("lần chạy thoát trước khi tới chỗ giữ %s:\n%s", filepath.Base(marker), c.wait(t).out)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("lần chạy không tới chỗ giữ %s sau 20 giây", filepath.Base(marker))
		}
	}
}

func runChayThuDocker(t *testing.T, script string, containers []fakeContainer, env ...string) chayThuResult {
	t.Helper()
	c := newChayThuRun(t, script, containers, env...)
	c.start(t)
	return c.wait(t)
}

func listenBusyPort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	return strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
}

func freePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	ln.Close()
	return port
}

func TestDryRunRejectsRunningContainer(t *testing.T) {
	r := runChayThu(t, true)
	if r.code != 2 {
		t.Errorf("container đang chạy, không EAIS_REUSE_PG: script thoát %d, muốn 2 (từ chối)\n%s", r.code, r.out)
	}
	for _, want := range []string{"TỪ CHỐI", "EAIS_REUSE_PG=1", "EAIS_PG_CONTAINER", "EAIS_PG_PORT", "EAIS_COMPOSE_PROJECT"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("lời từ chối thiếu %q:\n%s", want, r.out)
		}
	}
	if r.called("go ") || len(r.composeCalls()) > 0 {
		t.Errorf("script từ chối mà vẫn làm việc (migrate / nạp ghi vào PG của người khác nằm sau các lời gọi này): %q", r.calls)
	}
}

func TestDryRunRejectsBusyPort(t *testing.T) {
	port := listenBusyPort(t)
	r := runChayThu(t, false, "EAIS_PG_PORT="+port)
	if r.code != 2 || !strings.Contains(r.out, "TỪ CHỐI") || !strings.Contains(r.out, "127.0.0.1:"+port) {
		t.Errorf("cổng %s đã bị giữ: script thoát %d, muốn 2 và nêu cổng:\n%s", port, r.code, r.out)
	}
	if r.called("go ") || len(r.composeCalls()) > 0 {
		t.Errorf("script từ chối mà vẫn làm việc: %q", r.calls)
	}
}

func TestDryRunRejectsSameContainerNameDifferentPort(t *testing.T) {
	cases := []struct {
		name string
		env  []string
	}{
		{"tên mặc định", nil},
		{"tên và dự án đặt tay", []string{"EAIS_PG_CONTAINER=thu-pg", "EAIS_COMPOSE_PROJECT=thu-proj"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			port := freePort(t)
			env := append(append([]string{}, c.env...), "EAIS_PG_PORT="+port)
			r := runChayThu(t, true, env...)
			if r.code != 2 {
				t.Errorf("container %q đang chạy, cổng %s trống: script thoát %d, muốn 2 (từ chối)\n%s", pgContainerName(env), port, r.code, r.out)
			}
			if want := "container " + pgContainerName(env) + " ĐÃ chạy từ trước"; !strings.Contains(r.out, "TỪ CHỐI") || !strings.Contains(r.out, want) {
				t.Errorf("lời từ chối phải nêu %q (tín hiệu container, không phải cổng):\n%s", want, r.out)
			}
			if r.called("go ") || len(r.composeCalls()) > 0 {
				t.Errorf("script từ chối mà vẫn làm việc (compose up cùng dự án khác cổng sẽ TẠO LẠI container đang chạy): %q", r.calls)
			}
		})
	}
}

func TestChayThuReusePGChiNhanDungMot(t *testing.T) {
	where := map[string]struct {
		running bool
		env     []string
	}{
		"container đang chạy": {true, nil},
		"cổng bận":            {false, []string{"EAIS_PG_PORT=" + listenBusyPort(t)}},
	}
	for _, val := range []string{"0", "true"} {
		for name, c := range where {
			t.Run("EAIS_REUSE_PG="+val+" "+name, func(t *testing.T) {
				r := runChayThu(t, c.running, append([]string{"EAIS_REUSE_PG=" + val}, c.env...)...)
				if r.code != 2 || !strings.Contains(r.out, "TỪ CHỐI") {
					t.Errorf("EAIS_REUSE_PG=%s: script thoát %d, muốn 2 (chỉ \"1\" mới là dùng lại)\n%s", val, r.code, r.out)
				}
				if strings.Contains(r.out, "dùng lại, sẽ không gỡ nó") || r.called("go ") || len(r.composeCalls()) > 0 {
					t.Errorf("EAIS_REUSE_PG=%s mà script vẫn dùng lại / làm việc trên PG đang chạy: %q\n%s", val, r.calls, r.out)
				}
			})
		}
	}
}

func TestRunManualValidAgainWhenWithY(t *testing.T) {
	cases := map[string]struct {
		running bool
		env     []string
	}{
		"container đang chạy": {true, nil},
		"cổng bận":            {false, []string{"EAIS_PG_PORT=" + listenBusyPort(t)}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r := runChayThu(t, c.running, append([]string{"EAIS_REUSE_PG=1", "EAIS_PG_DOWN=1"}, c.env...)...)
			if !r.called("go [build]") {
				t.Errorf("EAIS_REUSE_PG=1 mà script không đi tiếp tới bước dịch: thoát %d, lời gọi %q\n%s", r.code, r.calls, r.out)
			}
			if !strings.Contains(r.out, "dùng lại, sẽ không gỡ nó") {
				t.Errorf("script không nói rõ là dùng lại và sẽ không gỡ:\n%s", r.out)
			}
			if len(r.composeCalls()) > 0 {
				t.Errorf("script gọi compose (dựng hay gỡ) trên PG mà nó không dựng: %q", r.calls)
			}
		})
	}
}

func TestDryRunRejectsSameProjectDifferentContainerAndPort(t *testing.T) {
	cases := []struct {
		name    string
		env     []string
		project string
		peer    fakeContainer
	}{
		{"dự án mặc định, chỉ đổi tên và cổng", []string{"EAIS_PG_CONTAINER=thu-pg"}, "eais", fakeContainer{"0123456789ab", "eais-pg", "eais", "running"}},
		{"dự án đặt tay", []string{"EAIS_PG_CONTAINER=thu-pg-b", "EAIS_COMPOSE_PROJECT=thu-proj"}, "thu-proj", fakeContainer{"0123456789ab", "thu-pg-a", "thu-proj", "running"}},
		{"container của dự án đang tạm dừng", []string{"EAIS_PG_CONTAINER=thu-pg-b", "EAIS_COMPOSE_PROJECT=thu-proj"}, "thu-proj", fakeContainer{"0123456789ab", "thu-pg-a", "thu-proj", "paused"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			other := fakeContainer{"ba98765432ab", "khac-pg", "khac-proj", "running"}
			r := runChayThuDocker(t, repoPath("scripts/chay-thu.sh"), []fakeContainer{other, c.peer}, c.env...)
			if r.code != 2 {
				t.Errorf("dự án %q đã có container %q (%s), tên và cổng của ca khác: script thoát %d, muốn 2 (từ chối)\n%s", c.project, c.peer.name, c.peer.status, r.code, r.out)
			}
			for _, want := range []string{"TỪ CHỐI", "dự án compose " + c.project, c.peer.name, "EAIS_COMPOSE_PROJECT", "EAIS_REUSE_PG=1"} {
				if !strings.Contains(r.out, want) {
					t.Errorf("lời từ chối thiếu %q:\n%s", want, r.out)
				}
			}
			if strings.Contains(r.out, other.name) {
				t.Errorf("lời từ chối nêu cả container của dự án KHÁC %q:\n%s", other.name, r.out)
			}
			if r.called("go ") || len(r.composeCalls()) > 0 {
				t.Errorf("script từ chối mà vẫn làm việc (compose up cùng dự án sẽ TẠO LẠI container đang chạy): %q", r.calls)
			}
		})
	}
}

func TestRunManualProjectDifferentHanThenDiContinue(t *testing.T) {
	port := freePort(t)
	others := []fakeContainer{
		{"0123456789ab", "eais-pg", "eais", "running"},
		{"ba98765432ab", "khac-pg", "khac-proj", "paused"},
		{"1111111111ab", "tay-pg", "", "running"},
	}
	r := runChayThuDocker(t, repoPath("scripts/chay-thu.sh"), others, "EAIS_PG_CONTAINER=thu-pg", "EAIS_PG_PORT="+port, "EAIS_COMPOSE_PROJECT=thu-proj", "EAIS_PG_DOWN=1")
	up := "docker compose -p thu-proj -f deploy/docker-compose.yml up -d --wait [EAIS_PG_CONTAINER=thu-pg EAIS_PG_PORT=" + port + "]"
	down := "docker compose -p thu-proj -f deploy/docker-compose.yml down [EAIS_PG_CONTAINER=thu-pg EAIS_PG_PORT=" + port + "]"
	if got := r.composeCalls(); len(got) != 2 || got[0] != up || got[1] != down {
		t.Errorf("dự án khác hẳn: lời gọi compose = %q, muốn đúng [%q, %q]\n%s", got, up, down, r.out)
	}
	if r.code == 2 || strings.Contains(r.out, "TỪ CHỐI: ") || !r.called("go [build]") {
		t.Errorf("container của dự án khác mà script từ chối / không đi tiếp tới bước dịch: %q\n%s", r.calls, r.out)
	}
}

func TestRunManualContainerValidHanOfProjectNoBlocks(t *testing.T) {
	stopped := []fakeContainer{{"0123456789ab", "thu-pg-a", "thu-proj", "exited"}}
	r := runChayThuDocker(t, repoPath("scripts/chay-thu.sh"), stopped, "EAIS_PG_CONTAINER=thu-pg-b", "EAIS_COMPOSE_PROJECT=thu-proj")
	if r.code == 2 || strings.Contains(r.out, "TỪ CHỐI: ") {
		t.Errorf("container đã dừng hẳn của cùng dự án mà script từ chối (dữ liệu tmpfs đã mất, không còn gì để bảo vệ): thoát %d\n%s", r.code, r.out)
	}
	if len(r.composeCalls()) != 1 || !r.called("go [build]") {
		t.Errorf("container đã dừng hẳn: muốn script dựng PG (1 lời gọi compose up) rồi đi tiếp tới bước dịch; lời gọi %q\n%s", r.calls, r.out)
	}
}

func TestDryRunRejectsPausedContainerFreePort(t *testing.T) {
	paused := []fakeContainer{{"0123456789ab", defaultPGContainer, "", "paused"}}
	r := runChayThuDocker(t, repoPath("scripts/chay-thu.sh"), paused)
	if r.code != 2 {
		t.Errorf("container %q đang tạm dừng, cổng trống: script thoát %d, muốn 2 (từ chối)\n%s", defaultPGContainer, r.code, r.out)
	}
	if want := "container " + defaultPGContainer + " ĐÃ chạy từ trước"; !strings.Contains(r.out, "TỪ CHỐI") || !strings.Contains(r.out, want) {
		t.Errorf("lời từ chối phải nêu %q (tín hiệu container, không phải cổng):\n%s", want, r.out)
	}
	if r.called("go ") || len(r.composeCalls()) > 0 {
		t.Errorf("script từ chối mà vẫn làm việc: %q", r.calls)
	}
}

func TestRunManualValidAgainSameProjectWhenWithY(t *testing.T) {
	peer := []fakeContainer{{"0123456789ab", "thu-pg-a", "thu-proj", "running"}}
	r := runChayThuDocker(t, repoPath("scripts/chay-thu.sh"), peer, "EAIS_PG_CONTAINER=thu-pg-b", "EAIS_COMPOSE_PROJECT=thu-proj", "EAIS_REUSE_PG=1", "EAIS_PG_DOWN=1")
	if !r.called("go [build]") {
		t.Errorf("EAIS_REUSE_PG=1 mà script không đi tiếp tới bước dịch: thoát %d, lời gọi %q\n%s", r.code, r.calls, r.out)
	}
	if !strings.Contains(r.out, "dùng lại, sẽ không gỡ nó") {
		t.Errorf("script không nói rõ là dùng lại và sẽ không gỡ:\n%s", r.out)
	}
	if got := r.composeCalls(); len(got) > 0 {
		t.Errorf("script gọi compose (dựng hay gỡ) trên PG mà nó không dựng: %q", got)
	}
}

func TestRunManualForInThenFromValid(t *testing.T) {
	port := freePort(t)
	r := runChayThu(t, false, "EAIS_PG_CONTAINER=thu-pg", "EAIS_PG_PORT="+port, "EAIS_COMPOSE_PROJECT=thu-proj", "EAIS_PG_DOWN=1")
	up := "docker compose -p thu-proj -f deploy/docker-compose.yml up -d --wait [EAIS_PG_CONTAINER=thu-pg EAIS_PG_PORT=" + port + "]"
	down := "docker compose -p thu-proj -f deploy/docker-compose.yml down [EAIS_PG_CONTAINER=thu-pg EAIS_PG_PORT=" + port + "]"
	got := r.composeCalls()
	if len(got) != 2 || got[0] != up || got[1] != down {
		t.Errorf("chỗ trống: lời gọi compose = %q, muốn đúng [%q, %q]\n%s", got, up, down, r.out)
	}
	if !r.called("go [build]") {
		t.Errorf("chỗ trống mà script không đi tiếp tới bước dịch: %q\n%s", r.calls, r.out)
	}
}

func TestRunManualDSNWithFloorUnscoredDocker(t *testing.T) {
	r := runChayThu(t, true, "EAIS_PG_ADMIN_DSN=postgres://postgres@127.0.0.1:1/x?sslmode=disable", "EAIS_PG_DSN=postgres://eais_app@127.0.0.1:1/x?sslmode=disable")
	if r.called("docker") || !r.called("go [build]") {
		t.Errorf("đã có DSN: script phải không gọi docker và đi tiếp tới bước dịch; lời gọi %q\n%s", r.calls, r.out)
	}
}

func (r chayThuResult) buildArgs() []string {
	for _, c := range r.calls {
		if strings.HasPrefix(c, "go [build]") {
			return strings.Split(strings.Trim(strings.TrimPrefix(c, "go "), "[]"), "] [")
		}
	}
	return nil
}

func (r chayThuResult) linkedVersion() (string, bool) {
	args := r.buildArgs()
	for i, a := range args {
		if a == "-ldflags" && i+1 < len(args) {
			return strings.CutPrefix(args[i+1], "-X main.buildVersion=")
		}
	}
	return "", false
}

func gitTmp(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null"}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func scriptTrongKho(t *testing.T, dir string) string {
	t.Helper()
	raw, err := os.ReadFile(repoPath("scripts/chay-thu.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "scripts", "chay-thu.sh")
	if err := os.WriteFile(path, raw, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunManualEmbedVersionCode(t *testing.T) {
	dsn := []string{"EAIS_PG_ADMIN_DSN=postgres://postgres@127.0.0.1:1/x?sslmode=disable", "EAIS_PG_DSN=postgres://eais_app@127.0.0.1:1/x?sslmode=disable"}
	gitEnv := []string{"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null"}
	mkRepo := func(t *testing.T) (script, dir, head string) {
		t.Helper()
		dir = t.TempDir()
		script = scriptTrongKho(t, dir)
		if err := os.WriteFile(filepath.Join(dir, "da-theo-doi.txt"), []byte("v1\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		gitTmp(t, dir, "init", "-q")
		gitTmp(t, dir, "add", "scripts", "da-theo-doi.txt")
		gitTmp(t, dir, "commit", "-q", "-m", "x")
		return script, dir, gitTmp(t, dir, "rev-parse", "HEAD")
	}
	check := func(t *testing.T, r chayThuResult, want string) {
		t.Helper()
		got, ok := r.linkedVersion()
		if !ok || got != want {
			t.Errorf("-ldflags nhúng %q (có cờ: %v), muốn %q; lời gọi go build: %q\n%s", got, ok, want, r.buildArgs(), r.out)
		}
	}

	t.Run("kho sạch: mã git của HEAD", func(t *testing.T) {
		script, _, head := mkRepo(t)
		check(t, runChayThuScript(t, script, false, append(dsn, gitEnv...)...), head)
	})
	t.Run("sửa tệp đã theo dõi: +dirty", func(t *testing.T) {
		script, dir, head := mkRepo(t)
		if err := os.WriteFile(filepath.Join(dir, "da-theo-doi.txt"), []byte("v2\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		check(t, runChayThuScript(t, script, false, append(dsn, gitEnv...)...), head+"+dirty")
	})
	t.Run("tệp mới chưa theo dõi: +dirty", func(t *testing.T) {
		script, dir, head := mkRepo(t)
		if err := os.WriteFile(filepath.Join(dir, "moi.go"), []byte("package x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		check(t, runChayThuScript(t, script, false, append(dsn, gitEnv...)...), head+"+dirty")
	})
	t.Run("EAIS_CODE_VERSION thắng git", func(t *testing.T) {
		script, _, _ := mkRepo(t)
		const pinned = "0123456789abcdef0123456789abcdef01234567"
		check(t, runChayThuScript(t, script, false, append(append(dsn, gitEnv...), "EAIS_CODE_VERSION="+pinned)...), pinned)
	})
	t.Run("không có git: không nhúng gì (ứng dụng dùng băm binary)", func(t *testing.T) {
		dir := t.TempDir()
		script := scriptTrongKho(t, dir)

		check(t, runChayThuScript(t, script, false, append(append(dsn, gitEnv...), "GIT_CEILING_DIRECTORIES="+filepath.Dir(dir))...), "")
	})
	t.Run("giá trị lạ bị từ chối trước khi làm gì", func(t *testing.T) {
		script, _, _ := mkRepo(t)
		for _, bad := range []string{"a b", "a;b", "$(id)", "a\"b", "-X x=y"} {
			r := runChayThuScript(t, script, false, append(append(dsn, gitEnv...), "EAIS_CODE_VERSION="+bad)...)
			if r.code != 2 || !strings.Contains(r.out, "EAIS_CODE_VERSION") || r.called("go ") || r.called("docker") {
				t.Errorf("EAIS_CODE_VERSION=%q: thoát %d, lời gọi %q, muốn thoát 2, nêu EAIS_CODE_VERSION, chưa gọi go / docker\n%s", bad, r.code, r.calls, r.out)
			}
		}
	})
	t.Run("kho thật của repo: mã git hoặc rỗng nếu không có git", func(t *testing.T) {
		cmd := exec.Command("git", "rev-parse", "--verify", "-q", "HEAD")
		cmd.Dir = repoPath(".")
		raw, err := cmd.Output()
		r := runChayThu(t, false, dsn...)
		got, ok := r.linkedVersion()
		if err != nil {
			if !ok || got != "" {
				t.Errorf("cây không có git: nhúng %q (có cờ: %v), muốn rỗng", got, ok)
			}
			return
		}
		head := strings.TrimSpace(string(raw))
		if !ok || (got != head && got != head+"+dirty") {
			t.Errorf("nhúng %q (có cờ: %v), muốn %q hoặc %q+dirty", got, ok, head, head)
		}
	})
}

func requireFlock(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("flock"); err != nil {
		t.Fatalf("cần flock (util-linux; macOS: brew install flock) để kiểm khoá theo dự án của scripts/chay-thu.sh: %v", err)
	}
}

func lockFree(t *testing.T, path string) bool {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("tệp khoá không có ở chỗ đáng có: %v", err)
	}
	err := exec.Command("flock", "-n", path, "true").Run()
	if err == nil {
		return true
	}
	if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 {
		return false
	}
	t.Fatalf("flock -n %s true: %v", path, err)
	return false
}

const (
	fakeEais = `#!/bin/sh
if [ "$1" = serve ]; then
	echo $$ > "$FAKE_SERVER_PID"
	echo "code_version=$EAIS_CODE_VERSION"
	echo "đang nghe http://127.0.0.1:1"
	exec sleep 60
fi
exit 0
`

	fakeSmokeXanh = `#!/bin/sh
echo "smoke E2E: 21 đạt, 0 hỏng"
`

	fakeSmokeGiet = `#!/bin/sh
exec >/dev/null 2>&1
kill -9 $PPID
i=0
while [ ! -e "$FAKE_SMOKE_STOP" ] && [ $i -lt 400 ]; do sleep 0.05; i=$((i + 1)); done
`
)

type toolchainGia struct {
	env       []string
	serverPID string
	stop      string
}

func newToolchainGia(t *testing.T, smoke string) toolchainGia {
	t.Helper()
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	tc := toolchainGia{serverPID: filepath.Join(dir, "server.pid"), stop: filepath.Join(dir, "smoke.stop")}
	tc.env = []string{"FAKE_EAIS=" + write("eais-gia", fakeEais), "EAIS_SMOKE=" + write("smoke-gia", smoke),
		"FAKE_SERVER_PID=" + tc.serverPID, "FAKE_SMOKE_STOP=" + tc.stop, "EAIS_CODE_VERSION=thu"}
	t.Cleanup(func() {
		os.WriteFile(tc.stop, nil, 0o644)
		if pid, ok := tc.pid(); ok {
			if p, err := os.FindProcess(pid); err == nil {
				p.Kill()
			}
		}
	})
	return tc
}

func (tc toolchainGia) pid() (int, bool) {
	raw, err := os.ReadFile(tc.serverPID)
	if err != nil {
		return 0, false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	return pid, err == nil && pid > 0
}

func processAlive(pid int) bool {
	p, err := os.FindProcess(pid)
	return err == nil && p.Signal(syscall.Signal(0)) == nil
}

func TestRunManualKeyByProject(t *testing.T) {
	requireFlock(t)
	script := repoPath("scripts/chay-thu.sh")
	shared := t.TempDir()
	lockFile := filepath.Join(shared, "eais-chay-thu-thu-proj.lock")
	release := filepath.Join(t.TempDir(), "nha")
	envOf := func(project string, extra ...string) []string {
		return append([]string{"EAIS_LOCK_DIR=" + shared, "EAIS_COMPOSE_PROJECT=" + project, "EAIS_PG_CONTAINER=" + project + "-pg", "EAIS_PG_DOWN=1"}, extra...)
	}

	first := newChayThuRun(t, script, nil, envOf("thu-proj", "FAKE_GO_HOLD="+release)...)
	first.start(t)
	t.Cleanup(func() {
		os.WriteFile(release, nil, 0o644)
		<-first.exited
	})
	first.choDangGiu(t, release)
	if _, err := os.Stat(lockFile); err != nil {
		t.Errorf("tệp khoá không nằm ở EAIS_LOCK_DIR (muốn %s): %v", lockFile, err)
	}

	second := runChayThuDocker(t, script, nil, envOf("thu-proj", "EAIS_PG_CONTAINER=thu-pg-b")...)
	if second.code != 2 {
		t.Errorf("lần 1 còn sống, lần 2 cùng dự án: thoát %d, muốn 2 (từ chối)\n%s", second.code, second.out)
	}
	for _, want := range []string{"TỪ CHỐI", "một lần chạy khác của dự án compose thu-proj", lockFile} {
		if !strings.Contains(second.out, want) {
			t.Errorf("lời từ chối thiếu %q:\n%s", want, second.out)
		}
	}
	if len(second.calls) != 0 {
		t.Errorf("lần 2 bị từ chối mà vẫn gọi docker / go (cleanup của nó gỡ PG của lần 1): %q", second.calls)
	}

	other := runChayThuDocker(t, script, nil, envOf("thu-proj-khac")...)
	if other.code == 2 || strings.Contains(other.out, "TỪ CHỐI: ") || !other.called("go [build]") {
		t.Errorf("dự án khác mà script từ chối / không đi tiếp tới bước dịch: thoát %d, lời gọi %q\n%s", other.code, other.calls, other.out)
	}

	viaDSN := runChayThuDocker(t, script, nil, envOf("thu-proj", "EAIS_PG_ADMIN_DSN=postgres://postgres@127.0.0.1:1/x?sslmode=disable", "EAIS_PG_DSN=postgres://eais_app@127.0.0.1:1/x?sslmode=disable")...)
	if viaDSN.code == 2 || viaDSN.called("docker") || !viaDSN.called("go [build]") {
		t.Errorf("đã có DSN: script phải đi tiếp tới bước dịch, không chạm docker, không đòi khoá dự án; thoát %d, lời gọi %q\n%s", viaDSN.code, viaDSN.calls, viaDSN.out)
	}

	if err := os.WriteFile(release, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	r1 := first.wait(t)
	if got := r1.composeCalls(); r1.code != 42 || len(got) != 2 || !strings.Contains(got[0], " up -d --wait ") || !strings.Contains(got[1], " down ") {
		t.Errorf("lần 1: thoát %d (muốn 42 của go giả), lời gọi compose %q (muốn đúng một up rồi một down của chính nó)\n%s", r1.code, got, r1.out)
	}
	again := runChayThuDocker(t, script, nil, envOf("thu-proj")...)
	if again.code == 2 || strings.Contains(again.out, "TỪ CHỐI: ") || !again.called("go [build]") {
		t.Errorf("lần 1 đã xong mà khoá dự án vẫn giữ: lần chạy sau thoát %d, lời gọi %q\n%s", again.code, again.calls, again.out)
	}
}

func TestRunManualKeyNoKetWhenScriptIsSigkill(t *testing.T) {
	requireFlock(t)
	script := repoPath("scripts/chay-thu.sh")
	lockDir := t.TempDir()
	lockFile := filepath.Join(lockDir, "eais-chay-thu-thu-proj.lock")
	tc := newToolchainGia(t, fakeSmokeGiet)
	envOf := func(extra ...string) []string {
		return append([]string{"EAIS_LOCK_DIR=" + lockDir, "EAIS_COMPOSE_PROJECT=thu-proj", "EAIS_PG_CONTAINER=thu-pg"}, extra...)
	}

	first := newChayThuRun(t, script, nil, envOf(tc.env...)...)
	first.start(t)
	select {
	case <-first.exited:
	case <-time.After(20 * time.Second):
		t.Fatal("smoke giả không giết được script sau 20 giây (script không chạy tới bước smoke?)")
	}
	r1 := first.wait(t)
	if r1.code != -1 {
		t.Fatalf("script thoát %d, muốn -1 (bị SIGKILL):\n%s", r1.code, r1.out)
	}
	pid, ok := tc.pid()
	if !ok {
		t.Fatalf("server giả không ghi PID (script chưa tới bước chạy server nền?):\n%s", r1.out)
	}

	if lockFree(t, lockFile) {
		t.Errorf("script đã bị SIGKILL, smoke con còn sống mà khoá dự án đã trống (smoke con không kế thừa fd khoá?)")
	}

	if err := os.WriteFile(tc.stop, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	free := false
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if free = lockFree(t, lockFile); free {
			break
		}
	}
	if !free {
		t.Errorf("smoke con đã thoát mà khoá dự án vẫn bị giữ sau 5 giây: server mồ côi (PID %d) giữ khoá hộ (lệnh chạy server nền thiếu `9>&-`?)", pid)
	}
	if !processAlive(pid) {
		t.Errorf("server giả (PID %d) đã chết trước khi kiểm xong: ca không còn chứng minh được khoá nhả KHI server mồ côi còn sống", pid)
	}

	again := runChayThuDocker(t, script, nil, envOf()...)
	if again.code == 2 || strings.Contains(again.out, "TỪ CHỐI: ") || !again.called("go [build]") {
		t.Errorf("khoá của lần chạy đã bị SIGKILL làm kẹt lần chạy sau: thoát %d, lời gọi %q\n%s", again.code, again.calls, again.out)
	}
}

func TestRunManualKeyDefaultNoSubBelongsToTMPDIR(t *testing.T) {
	requireFlock(t)
	script := repoPath("scripts/chay-thu.sh")
	project := fmt.Sprintf("thu-tmpdir-%d-%d", os.Getpid(), time.Now().UnixNano())
	lockFile := "/tmp/eais-chay-thu-" + project + ".lock"
	t.Cleanup(func() { os.Remove(lockFile) })
	release := filepath.Join(t.TempDir(), "nha")
	envOf := func(container string, extra ...string) []string {
		return append([]string{"EAIS_LOCK_DIR=", "EAIS_COMPOSE_PROJECT=" + project, "EAIS_PG_CONTAINER=" + container, "EAIS_PG_DOWN=1"}, extra...)
	}

	first := newChayThuRun(t, script, nil, envOf(project+"-a", "FAKE_GO_HOLD="+release)...)
	first.start(t)
	t.Cleanup(func() {
		os.WriteFile(release, nil, 0o644)
		<-first.exited
	})
	first.choDangGiu(t, release)
	second := runChayThuDocker(t, script, nil, envOf(project+"-b")...)
	if second.code != 2 || !strings.Contains(second.out, "một lần chạy khác của dự án compose "+project) || !strings.Contains(second.out, lockFile) || len(second.calls) != 0 {
		t.Errorf("hai lần chạy cùng dự án, TMPDIR khác nhau: lần 2 thoát %d, lời gọi %q; muốn thoát 2, từ chối vì khoá %s, chưa gọi docker / go\n%s", second.code, second.calls, lockFile, second.out)
	}
}

func TestRunManualKeyBaoCaseStepGo(t *testing.T) {
	requireFlock(t)
	script := repoPath("scripts/chay-thu.sh")
	lockDir := t.TempDir()
	release := filepath.Join(t.TempDir(), "nha")
	tc := newToolchainGia(t, fakeSmokeXanh)
	envOf := func(extra ...string) []string {
		return append([]string{"EAIS_LOCK_DIR=" + lockDir, "EAIS_COMPOSE_PROJECT=thu-proj", "EAIS_PG_CONTAINER=thu-pg", "EAIS_PG_DOWN=1"}, extra...)
	}

	first := newChayThuRun(t, script, nil, envOf(slices.Concat(tc.env, []string{"FAKE_DOCKER_DOWN_HOLD=" + release})...)...)
	first.start(t)
	t.Cleanup(func() {
		os.WriteFile(release, nil, 0o644)
		<-first.exited
	})
	first.choDangGiu(t, release)

	second := runChayThuDocker(t, script, nil, envOf("EAIS_PG_CONTAINER=thu-pg-b")...)
	if second.code != 2 || !strings.Contains(second.out, "một lần chạy khác của dự án compose thu-proj") || len(second.calls) != 0 {
		t.Errorf("lần 1 đang gỡ PG (compose down), lần 2 cùng dự án: thoát %d, lời gọi %q; muốn thoát 2 vì khoá và chưa gọi docker / go\n%s", second.code, second.calls, second.out)
	}

	if err := os.WriteFile(release, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	r1 := first.wait(t)
	if got := r1.composeCalls(); r1.code != 0 || !strings.Contains(r1.out, "smoke XANH") || len(got) != 2 || !strings.Contains(got[0], " up -d --wait ") || !strings.Contains(got[1], " down ") {
		t.Errorf("lần 1: thoát %d (muốn 0, smoke XANH), lời gọi compose %q (muốn đúng một up rồi một down của chính nó)\n%s", r1.code, got, r1.out)
	}
}

func TestRunManualReusePGStillKey(t *testing.T) {
	requireFlock(t)
	script := repoPath("scripts/chay-thu.sh")
	lockDir := t.TempDir()
	release := filepath.Join(t.TempDir(), "nha")
	envOf := func(container string, extra ...string) []string {
		return append([]string{"EAIS_LOCK_DIR=" + lockDir, "EAIS_COMPOSE_PROJECT=thu-proj", "EAIS_PG_CONTAINER=" + container, "EAIS_PG_DOWN=1"}, extra...)
	}

	first := newChayThuRun(t, script, nil, envOf("thu-pg", "FAKE_GO_HOLD="+release)...)
	first.start(t)
	t.Cleanup(func() {
		os.WriteFile(release, nil, 0o644)
		<-first.exited
	})
	first.choDangGiu(t, release)

	peer := []fakeContainer{{"0123456789ab", "thu-pg", "thu-proj", "running"}}
	second := runChayThuDocker(t, script, peer, envOf("thu-pg-b", "EAIS_REUSE_PG=1")...)
	if second.code != 2 || !strings.Contains(second.out, "một lần chạy khác của dự án compose thu-proj") || len(second.calls) != 0 {
		t.Errorf("EAIS_REUSE_PG=1 lúc lần 1 cùng dự án còn sống: lần 2 thoát %d, lời gọi %q; muốn thoát 2 vì khoá và chưa gọi docker / go\n%s", second.code, second.calls, second.out)
	}

	if err := os.WriteFile(release, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	first.wait(t)
}

func pathKhongFlock(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, tool := range []string{"dirname", "mkdir", "git"} {
		p, err := exec.LookPath(tool)
		if err != nil {
			continue
		}
		if err := os.Symlink(p, filepath.Join(dir, tool)); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func pathFlockGia(t *testing.T, rc int) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "flock"), []byte("#!/bin/sh\nexit "+strconv.Itoa(rc)+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir + ":" + os.Getenv("PATH")
}

func TestRunManualNoKeyAllowedThenWarningRoiDiContinue(t *testing.T) {
	script := repoPath("scripts/chay-thu.sh")
	cases := []struct {
		name string
		env  []string
		also string
	}{
		{"máy không có flock", []string{"PATH=" + pathKhongFlock(t)}, "lệnh flock"},
		{"không mở được tệp khoá", []string{"EAIS_LOCK_DIR=" + filepath.Join(t.TempDir(), "khong-co-thu-muc")}, "EAIS_LOCK_DIR"},
		{"flock báo lỗi lạ (mã 3)", []string{"PATH=" + pathFlockGia(t, 3)}, "mã 3"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := runChayThuDocker(t, script, nil, c.env...)
			if r.code == 2 || strings.Contains(r.out, "TỪ CHỐI: ") || !r.called("go [build]") {
				t.Errorf("không khoá được mà script từ chối / không đi tiếp tới bước dịch: thoát %d, lời gọi %q\n%s", r.code, r.calls, r.out)
			}
			for _, want := range []string{"CẢNH BÁO", "đồng thời", c.also} {
				if !strings.Contains(r.out, want) {
					t.Errorf("thiếu %q trong cảnh báo (không khoá được phải nói rõ nguyên nhân và rủi ro còn lại):\n%s", want, r.out)
				}
			}
		})
	}
}
