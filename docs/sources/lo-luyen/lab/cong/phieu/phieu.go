// Cổng phiếu: tệp keyword/NN-*.md phải khớp phiếu NN của README.md (mục 2) ở những chỗ máy so được:
// tập AC (số hiệu), các bài lab và dải AC mà DoD của phiếu đòi, điều kiện Postgres của Pre-condition, và từng mục "Gồm".
// Thêm ngoài phiếu mà không sửa phiếu là lỗi (skill viet-keyword §1); sửa phiếu thì cổng xanh lại.
package phieu

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Phieu là phần máy so được của một phiếu hay của một tệp.
type Phieu struct {
	AC       map[string]bool
	DoD, Pre string
	Gom      []string
	coPhieu  bool
}

var (
	reTheThe = regexp.MustCompile(`(?m)^#### (\d\d) ·`)
	reACThe  = regexp.MustCompile(`\bAC(\d+):`)
	reACTep  = regexp.MustCompile(`(?m)^\| AC(\d+) \|`)
	reDai    = regexp.MustCompile(`AC(\d+)–AC(\d+)`)
	reBai    = regexp.MustCompile(`\bL\d\.\d\b|Buổi 0`)
)

// DocPhieu tách phiếu NN khỏi README.
func DocPhieu(readme, nn string) Phieu {
	p := Phieu{AC: map[string]bool{}}
	locs := reTheThe.FindAllStringSubmatchIndex(readme, -1)
	for i, l := range locs {
		if readme[l[2]:l[3]] != nn {
			continue
		}
		het := len(readme)
		if i+1 < len(locs) {
			het = locs[i+1][0]
		}
		if j := strings.Index(readme[l[0]:het], "\n### "); j >= 0 {
			het = l[0] + j
		}
		the := readme[l[0]:het]
		p.coPhieu = true
		for _, m := range reACThe.FindAllStringSubmatch(the, -1) {
			p.AC[m[1]] = true
		}
		p.DoD = dong(the, "4. **DoD.**")
		p.Pre = dong(the, "2. **Pre-condition.**")
		if g := dong(the, "**Gồm:**"); g != "" {
			g = regexp.MustCompile(`\([^)]*\)`).ReplaceAllString(g, "") // bỏ chỗ dẫn nguồn trong ngoặc trước khi cắt
			for _, x := range regexp.MustCompile(`[,;·:]| và `).Split(g, -1) {
				x = strings.TrimSpace(regexp.MustCompile(`\*|"|“|”|\.$`).ReplaceAllString(x, ""))
				if len(strings.Fields(x)) >= 2 {
					p.Gom = append(p.Gom, x)
				}
			}
		}
	}
	return p
}

func dong(s, dau string) string {
	i := strings.Index(s, dau)
	if i < 0 {
		return ""
	}
	r, _, _ := strings.Cut(s[i+len(dau):], "\n")
	return r
}

// DocTep lấy AC (mục 3), DoD (mục 4) và Pre-condition (mục 2) của một tệp keyword.
func DocTep(tep string) Phieu {
	p := Phieu{AC: map[string]bool{}}
	for _, m := range reACTep.FindAllStringSubmatch(muc(tep, "## 3."), -1) {
		p.AC[m[1]] = true
	}
	p.DoD, p.Pre = muc(tep, "## 4."), muc(tep, "## 2.")
	return p
}

func muc(s, dau string) string {
	i := strings.Index(s, "\n"+dau)
	if i < 0 {
		return ""
	}
	r := s[i+1:]
	if j := strings.Index(r[1:], "\n## "); j >= 0 {
		r = r[:j+1]
	}
	return r
}

// So trả mọi chỗ tệp lệch phiếu. toanTep là cả nội dung tệp (để tìm mục "Gồm").
func So(phieu, tep Phieu, toanTep string) []string {
	if !phieu.coPhieu {
		return []string{"README không có phiếu này"}
	}
	var loi []string
	if a, b := khoa(phieu.AC), khoa(tep.AC); a != b {
		loi = append(loi, fmt.Sprintf("AC lệch: phiếu %s, tệp %s", a, b))
	}
	for _, m := range reDai.FindAllString(phieu.DoD, -1) {
		if !strings.Contains(tep.DoD, m) {
			loi = append(loi, "DoD của tệp không đòi "+m+" như phiếu")
		}
	}
	for _, b := range reBai.FindAllString(phieu.DoD, -1) {
		if !strings.Contains(tep.DoD, b) {
			loi = append(loi, "DoD của tệp thiếu bài "+b+" mà phiếu đòi")
		}
	}
	if strings.Contains(phieu.Pre, "Postgres") && !strings.Contains(tep.Pre, "Postgres") {
		loi = append(loi, "Pre-condition của tệp thiếu điều kiện Postgres của phiếu")
	}
	thuong := strings.ToLower(toanTep)
	for _, g := range phieu.Gom {
		if !strings.Contains(thuong, strings.ToLower(g)) {
			loi = append(loi, fmt.Sprintf("mục Gồm %q của phiếu không có trong tệp", g))
		}
	}
	return loi
}

func khoa(m map[string]bool) string {
	var k []string
	for x := range m {
		k = append(k, "AC"+x)
	}
	sort.Slice(k, func(i, j int) bool { return len(k[i]) < len(k[j]) || len(k[i]) == len(k[j]) && k[i] < k[j] })
	return strings.Join(k, ",")
}
