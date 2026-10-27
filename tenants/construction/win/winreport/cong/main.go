// Lệnh cong: cổng WIN đường bộ nhớ. Chạy winreport -v trên 117 / H1 / H3 / H4 của MỘT cây rồi so danh sách ca ĐỎ theo TÊN với mốc
// do-moc.txt cạnh tệp này. Nằm trong tenants/ (không ở scripts/cong) vì biết đường dẫn của tenant tham chiếu — mã dùng chung thì không. TestWinRatchet chỉ chấm bộ 117: thiếu bước này thì hồi quy ở H1 / H3 / H4 lọt qua cổng dù go test xanh.
// Dữ liệu sinh như TestWinRatchet: functional, seed 42. gen và winreport được dựng TỪ CÂY ĐANG KIỂM, mốc đọc từ thư mục chạy lệnh: kiểm
// được một cây khác (vd main sạch) mà không đụng cây đó.
//
// Dùng (từ gốc repo):
//
//	go run ./tenants/construction/win/winreport/cong [-moc tenants/construction/win/winreport/cong/do-moc.txt] [-ra <thư mục>] <cây>
//
// Mã thoát: 0 không ca đỏ mới và mọi bộ có ca được chấm · 1 có ca đỏ mới, hoặc một bộ không có dòng TỔNG / tổng 0 (rỗng không phải xanh),
// hoặc số tên ca đỏ đọc được lệch dòng TỔNG · 2 lỗi dùng / dựng / sinh dữ liệu. Ca hết đỏ: in lời nhắc xoá dòng khỏi mốc, không đỏ.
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

// boCa là bốn bộ ca của cổng; tên bộ trong mốc = tên tệp bỏ .yaml.
var boCa = []string{"tenants/construction/win/cases-independent.yaml", "docs/g7/holdout/h1.yaml", "docs/g7/holdout-h3/h3.yaml", "docs/g7/holdout-h4/h4.yaml"}

func main() {
	moc := flag.String("moc", "tenants/construction/win/winreport/cong/do-moc.txt", `tệp mốc: mỗi dòng "<bộ> <mã ca>" là một ca đỏ đã biết`)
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
		out, _ := lenh(rep, "-v", "-data", data, "-cases", c) // thoát 1 khi có ca đỏ sẵn: chỉ tin dòng TỔNG và tên ca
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

// cham đọc đầu ra winreport -v của từng bộ, so tập ca đỏ với mốc theo tên, in kết luận; trả mã thoát.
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
		// khuôn in đổi thì không đọc được tên nào và cổng xanh giả: số tên đọc được phải bằng số trượt của dòng TỔNG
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

// tru trả các phần tử của a không có trong b, đã sắp xếp.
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
