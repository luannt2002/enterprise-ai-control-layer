// Cổng trích dẫn của lò: mọi `tệp:dòng` trong keyword/*.md và README.md phải trỏ tới một dòng có thật, có nội dung,
// ở đúng bản đối chiếu (EAIS @f24c0e9, learning-with @873e975, tệp của lò ở bản đang có). Dòng nào có trong sổ sự thật
// (so.tsv) thì phải chứa đúng đoạn ghi trong sổ: đó là chỗ duy nhất giữ "sự thật EAIS dùng chung" cho cả 17 tệp.
package trichdan

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	MocEAIS   = "f24c0e9"
	MocLW     = "873e975"
	MocSubllm = "3e467b4"
)

// TrichDan là một trích dẫn đã tách khỏi tài liệu.
type TrichDan struct {
	Nguon      string // tệp md chứa trích dẫn
	DongNguon  int    // dòng trong tệp md
	Tep        string // như đã viết
	Tu, Den    int
	ChiCoSo    bool   // dạng `:N`, tên tệp lấy từ trích dẫn đứng trước trên cùng dòng
	KhongRoTep bool   // dạng `:N` mà trên dòng không có tên tệp nào trước nó
	Nhan       string // nhãn nguồn (🎙 💬 🎬 📝 💡) của cùng vế: gần nhất phía trước, không có thì đầu tiên phía sau; "" nếu không có
}

var (
	reDayDu = regexp.MustCompile("`([A-Za-z0-9_./~-]+\\.(?:go|md|sql|yml|yaml|py|sh|json))(?: @`?[0-9a-f]{7}`?)?:(\\d+)(?:-(\\d+))?`")
	reSo    = regexp.MustCompile("`:(\\d+)(?:-(\\d+))?`")
	reMs    = regexp.MustCompile("`((?:qit|lt)/\\d{2}):(\\d+)(?:-(\\d+))?`")
)

func soNguyen(s string, macDinh int) int {
	if s == "" {
		return macDinh
	}
	n, _ := strconv.Atoi(s)
	return n
}

// Tach lấy mọi trích dẫn trên một dòng tài liệu, theo thứ tự xuất hiện. `:N` thuộc tệp được nhắc ngay trước nó TRÊN
// CÙNG DÒNG; không có thì là mơ hồ. Không kế thừa qua dòng: trong bảng, kế thừa từng gán nhầm tệp mà vẫn xanh.
func Tach(nguon string, dongNguon int, dong string) []TrichDan {
	type vt struct {
		pos, het int
		td       TrichDan
	}
	var all []vt
	for _, re := range []*regexp.Regexp{reDayDu, reMs} {
		for _, m := range re.FindAllStringSubmatchIndex(dong, -1) {
			tu := soNguyen(dong[m[4]:m[5]], 0)
			den := tu
			if m[6] >= 0 {
				den = soNguyen(dong[m[6]:m[7]], tu)
			}
			all = append(all, vt{m[0], m[1], TrichDan{Nguon: nguon, DongNguon: dongNguon, Tep: dong[m[2]:m[3]], Tu: tu, Den: den}})
		}
	}
	for _, m := range reSo.FindAllStringSubmatchIndex(dong, -1) {
		tu := soNguyen(dong[m[2]:m[3]], 0)
		den := tu
		if m[4] >= 0 {
			den = soNguyen(dong[m[4]:m[5]], tu)
		}
		all = append(all, vt{m[0], m[1], TrichDan{Nguon: nguon, DongNguon: dongNguon, Tu: tu, Den: den, ChiCoSo: true}})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].pos < all[j].pos })
	var out []TrichDan
	truoc := ""
	for i, v := range all {
		td := v.td
		dau := ve(dong[:v.pos], false)
		td.Nhan = nhanTruoc(dong[dau:v.pos])
		if td.Nhan == "" {
			het := len(dong)
			if i+1 < len(all) {
				het = all[i+1].pos
			}
			sau := dong[v.het:het]
			td.Nhan = nhanDau(sau[:ve(sau, true)])
		}
		if td.ChiCoSo {
			if truoc == "" {
				td.KhongRoTep = true
			}
			td.Tep = truoc
		} else {
			truoc = td.Tep
		}
		out = append(out, td)
	}
	return out
}

var cacNhan = []string{"🎙", "💬", "🎬", "📝", "💡"}

// ve: chỗ cắt vế trong s (dấu " · ", "; ", "| ", ". "): cuối cùng (dau=false, trả vị trí sau dấu) hay đầu tiên (dau=true).
func ve(s string, dau bool) int {
	tot := 0
	if dau {
		tot = len(s)
	}
	for _, d := range []string{" · ", "; ", "| ", ". "} {
		if dau {
			if i := strings.Index(s, d); i >= 0 && i < tot {
				tot = i
			}
		} else if i := strings.LastIndex(s, d); i >= 0 && i+len(d) > tot {
			tot = i + len(d)
		}
	}
	return tot
}

func nhanDau(s string) string {
	tot, vt := "", len(s)
	for _, n := range cacNhan {
		if i := strings.Index(s, n); i >= 0 && i < vt {
			tot, vt = n, i
		}
	}
	return tot
}

func nhanTruoc(s string) string {
	tot, vt := "", -1
	for _, n := range cacNhan {
		if i := strings.LastIndex(s, n); i > vt {
			tot, vt = n, i
		}
	}
	return tot
}

// Kho đọc nội dung tệp ở đúng bản đối chiếu, có đệm.
type Kho struct {
	GocEAIS, GocLo, GocLW, Home string
	dsEAIS                      map[string]bool
	theoTen                     map[string][]string
	dem                         map[string][]string
}

func MoKho(gocEAIS, gocLo, gocLW, home string) (*Kho, error) {
	out, err := exec.Command("git", "-C", gocEAIS, "ls-tree", "-r", "--name-only", MocEAIS).Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-tree %s: %w", MocEAIS, err)
	}
	k := &Kho{GocEAIS: gocEAIS, GocLo: gocLo, GocLW: gocLW, Home: home, dsEAIS: map[string]bool{}, theoTen: map[string][]string{}, dem: map[string][]string{}}
	for _, p := range strings.Fields(string(out)) {
		k.dsEAIS[p] = true
		k.theoTen[filepath.Base(p)] = append(k.theoTen[filepath.Base(p)], p)
	}
	return k, nil
}

// GiaiTep đổi tên tệp như đã viết thành (nguồn, đường dẫn). Lỗi khi không có hay mơ hồ.
func (k *Kho) GiaiTep(tep string) (nguon, duong string, err error) {
	switch {
	case strings.HasPrefix(tep, "~/"):
		return "đĩa", filepath.Join(k.Home, tep[2:]), nil
	case strings.HasPrefix(tep, "subllm/"):
		return "subllm", strings.TrimPrefix(tep, "subllm/"), nil
	case strings.HasPrefix(tep, "qit/") || strings.HasPrefix(tep, "lt/"):
		thu := map[string]string{"qit": "quan-it/docs", "lt": "lauren-tan/docs"}[strings.Split(tep, "/")[0]]
		so := strings.Split(tep, "/")[1]
		ms, _ := filepath.Glob(filepath.Join(k.GocLW, thu, so+"-*.md"))
		if len(ms) != 1 {
			return "", "", fmt.Errorf("%s: không tìm thấy đúng một tệp learning-with", tep)
		}
		r, _ := filepath.Rel(k.GocLW, ms[0])
		return "lw", r, nil
	case strings.HasPrefix(tep, "lw/"): // tệp ở gốc learning-with, như LUONG-MINDSET.md
		return "lw", strings.TrimPrefix(tep, "lw/"), nil
	case strings.HasPrefix(tep, "lab/") || strings.HasPrefix(tep, "keyword/") || strings.HasPrefix(tep, "nguon/") || strings.HasPrefix(tep, "log/") || strings.HasPrefix(tep, ".claude/"):
		return "đĩa", filepath.Join(k.GocLo, tep), nil
	case regexp.MustCompile(`^kw\d\d/`).MatchString(tep):
		return "đĩa", filepath.Join(k.GocLo, "lab", tep), nil
	case strings.HasPrefix(tep, "lo-luyen/"):
		return "đĩa", filepath.Join(k.GocLo, strings.TrimPrefix(tep, "lo-luyen/")), nil
	case k.dsEAIS[tep]:
		return "eais", tep, nil
	}
	ds := k.theoTen[filepath.Base(tep)]
	var khop []string
	for _, p := range ds {
		if strings.HasSuffix(p, "/"+tep) || p == tep {
			khop = append(khop, p)
		}
	}
	switch len(khop) {
	case 1:
		return "eais", khop[0], nil
	case 0:
		if _, e := os.Stat(filepath.Join(k.GocEAIS, tep)); e == nil {
			return "đĩa", filepath.Join(k.GocEAIS, tep), nil // tệp của repo có sau f24c0e9 (vd ten_hang_test.go): đọc bản đang có
		}
		return "", "", fmt.Errorf("%s: không có ở EAIS @%s", tep, MocEAIS)
	default:
		return "", "", fmt.Errorf("%s: mơ hồ, %d tệp cùng tên (%s…): ghi đường dẫn đủ", tep, len(khop), khop[0])
	}
}

func (k *Kho) Dong(nguon, duong string) ([]string, error) {
	khoa := nguon + ":" + duong
	if d, ok := k.dem[khoa]; ok {
		return d, nil
	}
	var b []byte
	var err error
	switch nguon {
	case "eais":
		b, err = exec.Command("git", "-C", k.GocEAIS, "show", MocEAIS+":"+duong).Output()
	case "lw":
		b, err = exec.Command("git", "-C", k.GocLW, "show", MocLW+":"+duong).Output()
	case "subllm":
		b, err = exec.Command("git", "-C", filepath.Join(k.GocEAIS, "..", "subllm"), "show", MocSubllm+":"+duong).Output()
	default:
		b, err = os.ReadFile(duong)
	}
	if err != nil {
		return nil, fmt.Errorf("đọc %s: %w", khoa, err)
	}
	d := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	k.dem[khoa] = d
	return d, nil
}

var reVo = regexp.MustCompile(`^\s*[})\]]*[,;]?\s*$`)

// Kiem một trích dẫn: tệp có, dòng trong tệp, dòng đầu có nội dung (không trống, không chỉ là dấu đóng ngoặc).
func (k *Kho) Kiem(td TrichDan) error {
	if td.KhongRoTep {
		return fmt.Errorf("`:%d` không rõ của tệp nào: ghi tên tệp trên cùng dòng", td.Tu)
	}
	nguon, duong, err := k.GiaiTep(td.Tep)
	if err != nil {
		return err
	}
	d, err := k.Dong(nguon, duong)
	if err != nil {
		return err
	}
	if td.Tu < 1 || td.Den < td.Tu || td.Den > len(d) {
		return fmt.Errorf("%s:%d-%d ngoài tệp (%d dòng)", td.Tep, td.Tu, td.Den, len(d))
	}
	if reVo.MatchString(d[td.Tu-1]) {
		return fmt.Errorf("%s:%d trỏ vào dòng rỗng hay chỉ có dấu đóng: %q", td.Tep, td.Tu, d[td.Tu-1])
	}
	return nil
}

// MucSo là một dòng của sổ sự thật: dòng `Dong` của `Tep` phải chứa `Doan`.
type MucSo struct {
	ID, Tep string
	Dong    int
	Doan    string
}

func DocSo(duong string) ([]MucSo, error) {
	f, err := os.Open(duong)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []MucSo
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		l := sc.Text()
		if strings.TrimSpace(l) == "" || strings.HasPrefix(l, "#") {
			continue
		}
		c := strings.Split(l, "\t")
		if len(c) < 4 {
			return nil, fmt.Errorf("%s:%d: cần 4 cột (id, tệp, dòng, đoạn)", duong, n)
		}
		out = append(out, MucSo{ID: c[0], Tep: c[1], Dong: soNguyen(c[2], 0), Doan: c[3]})
	}
	return out, sc.Err()
}

// KiemSo: dòng ghi trong sổ phải chứa đúng đoạn mong đợi.
func (k *Kho) KiemSo(m MucSo) error {
	nguon, duong, err := k.GiaiTep(m.Tep)
	if err != nil {
		return fmt.Errorf("%s: %w", m.ID, err)
	}
	d, err := k.Dong(nguon, duong)
	if err != nil {
		return fmt.Errorf("%s: %w", m.ID, err)
	}
	if m.Dong < 1 || m.Dong > len(d) || !strings.Contains(d[m.Dong-1], m.Doan) {
		thay := ""
		if m.Dong >= 1 && m.Dong <= len(d) {
			thay = strings.TrimSpace(d[m.Dong-1])
		}
		return fmt.Errorf("%s: %s:%d phải chứa %q, thấy %q", m.ID, m.Tep, m.Dong, m.Doan, thay)
	}
	return nil
}

// QuetTep tách mọi trích dẫn của một tài liệu, bỏ qua mục "5.11 Nhật ký sửa" (nó cố ý ghi lại số dòng sai cũ).
func QuetTep(nguon, noiDung string) []TrichDan {
	var out []TrichDan
	trongNhatKy := false
	for i, dong := range strings.Split(noiDung, "\n") {
		if strings.HasPrefix(dong, "#") {
			trongNhatKy = strings.HasPrefix(dong, "### 5.11")
			continue
		}
		if !trongNhatKy {
			out = append(out, Tach(nguon, i+1, dong)...)
		}
	}
	return out
}

// KiemNhan: nhãn của trích dẫn learning-with phải khớp dấu trên dòng nguồn. learning-with đánh dấu lời người được ghi bằng
// 🎙 (nguyên văn) hay 💬 (lời TD) ngay trên dòng; dòng không có hai dấu đó là ghi chú của người ghi (📝 ở lò, không phải 💡).
func (k *Kho) KiemNhan(td TrichDan) error {
	if td.Nhan == "" || td.KhongRoTep || !(strings.HasPrefix(td.Tep, "qit/") || strings.HasPrefix(td.Tep, "lt/") || strings.HasPrefix(td.Tep, "lw/")) {
		return nil
	}
	nguon, duong, err := k.GiaiTep(td.Tep)
	if err != nil {
		return err
	}
	d, err := k.Dong(nguon, duong)
	if err != nil || td.Tu < 1 || td.Den > len(d) {
		return err // ngoài tệp: Kiem đã báo
	}
	// dòng mở đầu bằng 💡 / 📝 là ghi chú của người ghi, kể cả khi nó nhắc tới 🎙 ("Lauren nói về … (🎙); chia 4 nấc là cách người ghi…")
	khoi, loiNoi := "", false
	for _, l := range d[td.Tu-1 : td.Den] {
		goc := strings.TrimLeft(l, " >-*0123456789.")
		if strings.HasPrefix(goc, "💡") || strings.HasPrefix(goc, "📝") {
			continue
		}
		khoi += l + "\n"
		loiNoi = loiNoi || strings.Contains(l, "🎙") || strings.Contains(l, "💬")
	}
	switch {
	case td.Nhan == "🎙" && !strings.Contains(khoi, "🎙"):
		return fmt.Errorf("%s:%d gắn 🎙 nhưng dòng nguồn không có dấu nguyên văn 🎙", td.Tep, td.Tu)
	case td.Nhan == "💬" && !strings.Contains(khoi, "💬"):
		return fmt.Errorf("%s:%d gắn 💬 nhưng dòng nguồn không phải lời TD (không có 💬)", td.Tep, td.Tu)
	case td.Nhan == "💡" && !loiNoi:
		return fmt.Errorf("%s:%d gắn 💡 nhưng dòng nguồn là ghi chú của người ghi: nhãn đúng là 📝", td.Tep, td.Tu)
	}
	return nil
}
