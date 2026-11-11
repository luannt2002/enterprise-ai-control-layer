// Cổng đột biến của lò: mỗi dòng của dotbien.tsv là một luật của bộ kiểm trong lab, kèm một đột biến phá đúng luật đó và
// tên test phải đỏ. Cổng chép lab ra thư mục tạm (bỏ .env* và runs/), cài đột biến, chạy đúng test đó: test phải ĐỎ, đỏ
// ở đúng tên đó, và không phải vì không biên dịch hay panic. Đột biến sống sót = luật đã viết mà không có test giữ.
// Cột 7 là tên luật: các tên luật của một gói là BẢNG LUẬT ĐÓNG của gói đó (README 6.1). Soát độc lập tính một đột biến
// tự nghĩ còn sống là lỗi khi nó phá một luật trong bảng, hay phá điều tệp keyword khẳng định về lab.
package dotbien

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// DotBien là một dòng của bảng.
type DotBien struct {
	ID, Goi, Tep, Cu, Moi, Test, Luat string
}

func moGoi(s string) string { return strings.NewReplacer(`\t`, "\t", `\n`, "\n").Replace(s) }

// Doc đọc bảng: id, gói (từ lab/), tệp (từ lab/), chuỗi cũ, chuỗi mới, test phải đỏ, tên luật. `\t`, `\n` trong hai cột chuỗi là tab, xuống dòng.
func Doc(duong string) ([]DotBien, error) {
	f, err := os.Open(duong)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []DotBien
	da := map[string]bool{}
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		l := sc.Text()
		if strings.TrimSpace(l) == "" || strings.HasPrefix(l, "#") {
			continue
		}
		c := strings.Split(l, "\t")
		if len(c) != 7 || strings.TrimSpace(c[6]) == "" {
			return nil, fmt.Errorf("%s:%d: cần 7 cột và tên luật không rỗng, có %d cột", duong, n, len(c))
		}
		if da[c[0]] {
			return nil, fmt.Errorf("%s:%d: id %q lặp", duong, n, c[0])
		}
		da[c[0]] = true
		out = append(out, DotBien{c[0], c[1], c[2], moGoi(c[3]), moGoi(c[4]), c[5], c[6]})
	}
	return out, sc.Err()
}

// chepLab chép cây lab sang dich, bỏ .env* (bí mật) và runs/ (đầu ra của người học).
func chepLab(goc, dich string) error {
	return filepath.WalkDir(goc, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		r, _ := filepath.Rel(goc, p)
		if strings.HasPrefix(d.Name(), ".env") || r == "runs" {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dich, r), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dich, r), b, 0o644)
	})
}

// Chay cài đột biến lên bản chép trong tam và chạy test đã khai. Trả nil khi test đỏ đúng chỗ, đúng lý do.
func Chay(gocLab, tam string, d DotBien) error {
	if err := chepLab(gocLab, tam); err != nil {
		return err
	}
	p := filepath.Join(tam, d.Tep)
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	if n := strings.Count(string(b), d.Cu); n != 1 {
		return fmt.Errorf("%s: chuỗi cũ xuất hiện %d lần trong %s (phải đúng 1): mã đã đổi, bảng chưa theo", d.ID, n, d.Tep)
	}
	if err := os.WriteFile(p, []byte(strings.Replace(string(b), d.Cu, d.Moi, 1)), 0o644); err != nil {
		return err
	}
	cmd := exec.Command("go", "test", "-count=1", "-v", "-run", "^("+d.Test+")$", "./"+d.Goi)
	cmd.Dir = tam
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOFLAGS=")
	out, err := cmd.CombinedOutput()
	s := string(out)
	switch {
	case err == nil:
		return fmt.Errorf("%s: đột biến SỐNG SÓT, %s vẫn xanh", d.ID, d.Test)
	case strings.Contains(s, "[build failed]") || strings.Contains(s, "[setup failed]"):
		return fmt.Errorf("%s: đỏ vì không biên dịch, không chứng minh gì:\n%s", d.ID, dauRa(s))
	case strings.Contains(s, "panic: "):
		return fmt.Errorf("%s: đỏ vì chương trình sập (panic), không phải vì test bắt được:\n%s", d.ID, dauRa(s))
	case !strings.Contains(s, "--- FAIL: "+d.Test):
		return fmt.Errorf("%s: đỏ nhưng không phải ở %s:\n%s", d.ID, d.Test, dauRa(s))
	}
	return nil
}

func dauRa(s string) string {
	if len(s) > 600 {
		return s[:600] + "…"
	}
	return s
}
