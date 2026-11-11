// Cổng tên hãng cục bộ cho lò (keyword 17, TN3): cổng của EAIS (ten_hang_test.go ở gốc repo) bỏ qua mọi tệp dưới docs/, nên mã lab
// không được quét. Cổng này dùng CHÍNH danh sách băm của cổng EAIS (không chép tên hãng nào vào lò) và quét mọi tệp mã trong lò,
// kể cả tệp chưa track. shortcut: chỉ chạy khi người chạy `go test` trong lab (CI không chạy lab); cổng thật là ĐỀ XUẤT ở log/HANG-DOI.md.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

var (
	reBam    = regexp.MustCompile(`"([0-9a-f]{64})"`)
	reManh   = regexp.MustCompile(`[A-Z]?[a-z]+|[A-Z]+|[0-9]+`) // shortcut: "HANGXYZClient" ra mảnh "hangxyzc", "XYZBrandname" ra "randname": tên dính cụm viết hoa có thể lọt
	duoiMa   = regexp.MustCompile(`\.(go|sh|py|ya?ml|json)$`)
	thuMucLo = filepath.Join("docs", "sources", "lo-luyen")
)

// danhSachCam đọc danh sách băm giữa "var tenHangSHA256" và "var tenHangChoPhep" trong cổng của EAIS.
func danhSachCam(goc string) (map[string]bool, error) {
	b, err := os.ReadFile(filepath.Join(goc, "ten_hang_test.go"))
	if err != nil {
		return nil, err
	}
	s := string(b)
	i, j := strings.Index(s, "var tenHangSHA256"), strings.Index(s, "var tenHangChoPhep")
	if i < 0 || j < i {
		return nil, fmt.Errorf("không thấy danh sách băm trong ten_hang_test.go")
	}
	cam := map[string]bool{}
	for _, m := range reBam.FindAllStringSubmatch(s[i:j], -1) {
		cam[m[1]] = true
	}
	return cam, nil
}

// choPhep: tệp của lò được tạm giữ tên hãng, kèm lý do (như tenHangChoPhep của cổng EAIS). Đang rỗng.
var choPhep = map[string]string{}

// phanLoai: có tên hãng mà không được tạm giữ là CẤM; được tạm giữ là CẦN NGƯỜI XEM (không tự kết luận sạch hay bẩn);
// được tạm giữ mà không còn tên hãng là THỪA: mục giữ phải gỡ, để tên không quay lại lặng lẽ.
func phanLoai(rel string, soTu int, giu map[string]string) string {
	_, co := giu[rel]
	switch {
	case soTu > 0 && co:
		return "CẦN NGƯỜI XEM"
	case soTu > 0:
		return "CẤM"
	case co:
		return "THỪA"
	}
	return ""
}

// tu: từ chữ thường, cộng các mảnh CamelCase và chữ ↔ số, như cổng EAIS.
func tu(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		out[strings.ToLower(w)] = true
		for _, m := range reManh.FindAllString(w, -1) {
			out[strings.ToLower(m)] = true
		}
	}
	return out
}

// quet trả số băm cấm, số tệp đã quét, và tệp → số từ trùng danh sách cấm.
func quet(goc string) (int, int, map[string]int, error) {
	cam, err := danhSachCam(goc)
	if err != nil {
		return 0, 0, nil, err
	}
	n, gap := 0, map[string]int{}
	err = filepath.WalkDir(filepath.Join(goc, thuMucLo), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !duoiMa.MatchString(p) {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		n++
		rel, _ := filepath.Rel(goc, p)
		for w := range tu(rel + "\n" + string(b)) {
			h := sha256.Sum256([]byte(w))
			if cam[hex.EncodeToString(h[:])] {
				gap[rel]++
			}
		}
		return nil
	})
	return len(cam), n, gap, err
}

func gocRepo() (string, error) {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	return strings.TrimSpace(string(out)), err
}

func main() {
	goc, err := gocRepo()
	if err != nil {
		fmt.Println("cần chạy trong repo EAIS:", err)
		os.Exit(1)
	}
	cam, n, gap, err := quet(goc)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Printf("băm cấm: %d · tệp mã của lò đã quét: %d · tệp có tên hãng: %d\n", cam, n, len(gap))
	ten := make([]string, 0, len(gap)) // in theo tên: đầu ra tất định
	for f := range gap {
		ten = append(ten, f)
	}
	sort.Strings(ten)
	for _, f := range ten {
		fmt.Printf("  %s: %d từ · %s\n", f, gap[f], phanLoai(f, gap[f], choPhep)) // CẦN NGƯỜI XEM hiện ở đây, test chỉ t.Logf
	}
}
