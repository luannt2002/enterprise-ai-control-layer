package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

var boCa = []string{"tenants/construction/win/cases-independent.yaml", "docs/g7/holdout/h1.yaml", "docs/g7/holdout-h3/h3.yaml", "docs/g7/holdout-h4/h4.yaml"}

func main() {
	moc := flag.String("moc", "tenants/construction/win/winreport/gates/do-moc.txt", `tệp mốc: mỗi dòng "<bộ> <mã ca>" là một ca đỏ đã biết`)
	ra := flag.String("ra", "", "thư mục ghi đầu ra winreport (rỗng = thư mục tạm)")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "dùng: win-cong [-moc tệp] [-ra thư mục] <cây>")
		os.Exit(2)
	}
	os.Exit(run(flag.Arg(0), *moc, *ra, os.Stdout))
}

func run(cay, mocPath, ra string, w io.Writer) int {
	t0 := time.Now()
	moc, err := os.ReadFile(mocPath)
	if err == nil && ra == "" {
		ra, err = os.MkdirTemp("", "win-cong-")
	}
	if err == nil {
		ra, err = filepath.Abs(ra)
	}
	if err == nil {
		err = os.MkdirAll(ra, 0o755)
	}
	if err != nil {
		fmt.Fprintln(w, "win-cong:", err)
		return 2
	}
	lenh := func(args ...string) ([]byte, error) {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = cay
		return cmd.CombinedOutput()
	}
	gen, rep, data := filepath.Join(ra, "gen"), filepath.Join(ra, "winreport"), filepath.Join(ra, "data")
	for _, x := range [][]string{
		{"go", "build", "-o", gen, "./tenants/construction/win/gen/cmd/gen"},
		{"go", "build", "-o", rep, "./tenants/construction/win/winreport"},
		{gen, "-world", "tenants/construction/win/world.yaml", "-out", data, "-profile", "functional", "-seed", "42"},
	} {
		if out, err := lenh(x...); err != nil {
			fmt.Fprintf(w, "win-cong: %s: %v\n%s", strings.Join(x, " "), err, out)
			return 2
		}
	}
	var bo []string
	outs := map[string]string{}
	for _, c := range boCa {
		b := strings.TrimSuffix(filepath.Base(c), ".yaml")
		out, _ := lenh(rep, "-v", "-data", data, "-cases", c)
		if err := os.WriteFile(filepath.Join(ra, b+".txt"), out, 0o644); err != nil {
			fmt.Fprintln(w, "win-cong:", err)
			return 2
		}
		bo, outs[b] = append(bo, b), string(out)
	}
	code := cham(string(moc), bo, outs, w)
	fmt.Fprintf(w, "win-cong: rc=%d · %v · đầu ra ở %s\n", code, time.Since(t0).Round(100*time.Millisecond), ra)
	return code
}

var (
	reTong = regexp.MustCompile(`(?m)^TỔNG\s+(\d+)/(\d+)`)
	reDo   = regexp.MustCompile(`(?m)^  ĐỎ  (WIN-[A-Za-z0-9-]+)`)
)

func cham(moc string, bo []string, outs map[string]string, w io.Writer) int {
	code := 0
	do, biet := map[string]bool{}, map[string]bool{}
	for _, b := range bo {
		m := reTong.FindStringSubmatch(outs[b])
		ten := reDo.FindAllStringSubmatch(outs[b], -1)
		if m == nil || m[2] == "0" {
			fmt.Fprintf(w, "win-cong: %s KHÔNG có ca được chấm (không có dòng TỔNG, hoặc tổng 0) — rỗng không phải xanh\n", b)
			code = 1
			continue
		}
		dat, tong := atoi(m[1]), atoi(m[2])

		if len(ten) != tong-dat {
			fmt.Fprintf(w, "win-cong: %s đọc được %d tên ca đỏ, dòng TỔNG %d/%d báo %d — khuôn đầu ra winreport đổi?\n", b, len(ten), dat, tong, tong-dat)
			code = 1
		} else {
			fmt.Fprintf(w, "win-cong: %s TỔNG %d/%d\n", b, dat, tong)
		}
		for _, x := range ten {
			do[b+" "+x[1]] = true
		}
	}
	for _, l := range strings.Split(moc, "\n") {
		if f := strings.Fields(l); len(f) > 0 && !strings.HasPrefix(f[0], "#") {
			biet[strings.Join(f, " ")] = true
		}
	}
	if moi := tru(do, biet); len(moi) > 0 {
		fmt.Fprintf(w, "win-cong: ĐỎ MỚI so với mốc (%d ca):\n  %s\n", len(moi), strings.Join(moi, "\n  "))
		code = 1
	}
	if het := tru(biet, do); len(het) > 0 {
		fmt.Fprintf(w, "win-cong: HẾT ĐỎ so với mốc (%d ca) — xoá các dòng này khỏi tệp mốc:\n  %s\n", len(het), strings.Join(het, "\n  "))
	}
	fmt.Fprintf(w, "win-cong: %d ca đỏ, mốc %d\n", len(do), len(biet))
	return code
}

func tru(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if !b[k] {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
