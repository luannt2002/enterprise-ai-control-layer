// Sổ ca hỏng thật (keyword 17): mỗi ca đủ 5 ý + nguồn. Tầng hỏng lấy từ P10 của EAIS (lỗi của SẢN PHẨM) hoặc từ trục quy trình
// (ba kiểu hỏng của ~/.claude/CLAUDE.md dòng 9-14, cộng "sai khuôn bài toán" của câu 5). Không tên khách thật.
package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

type ca struct {
	ten, chuyen, tang string
	keyword           []string
	congThieu, baiHoc string
	nguon             string
}

// P10 (CLAUDE.md EAIS §10) và trục quy trình.
var tangHopLe = map[string]string{
	"DATA": "P10", "PARSING": "P10", "NORMALIZATION": "P10", "ENTITY": "P10", "SOURCE_AUTHORITY": "P10", "ROUTER": "P10",
	"RETRIEVAL": "P10", "CONTEXT": "P10", "MODEL": "P10", "SKILL": "P10", "TOOL": "P10", "WORKFLOW": "P10", "AUTH": "P10",
	"TENANCY": "P10", "VALIDATION": "P10", "INFRASTRUCTURE": "P10",
	"làm qua loa": "quy trình", "tự chấm bài": "quy trình", "đi lạc việc": "quy trình", "sai khuôn bài toán": "quy trình",
}

// reChoKiem: nguồn phải chỉ tới chỗ kiểm được (số dòng / mục, dấu §, hay đường dẫn). Máy không kiểm nguồn có ĐÚNG không.
// shortcut: có một chữ số hay một "/" là qua, kể cả "khoảng 2 tuần trước", "anh A/B nói"; muốn chặt hơn thì đòi dạng tệp:dòng.
var reChoKiem = regexp.MustCompile(`\d|§|/`)

// reKeyword: đúng hai chữ số; so chuỗi "0a" > "01" nên phải chặn chữ trước khi so khoảng.
var reKeyword = regexp.MustCompile(`^[0-9]{2}$`)

func kiem(c ca) []string {
	var loi []string
	for ten, v := range map[string]string{"chuyện": c.chuyen, "cổng thiếu": c.congThieu, "bài học": c.baiHoc, "nguồn": c.nguon} {
		if strings.TrimSpace(v) == "" {
			loi = append(loi, "thiếu "+ten)
		}
	}
	if n := strings.TrimSpace(c.nguon); n != "" && !reChoKiem.MatchString(n) {
		loi = append(loi, fmt.Sprintf("MƠ HỒ: nguồn %q không chỉ tới chỗ kiểm được", n))
	}
	if _, ok := tangHopLe[c.tang]; !ok {
		loi = append(loi, fmt.Sprintf("tầng %q không thuộc P10 hay trục quy trình", c.tang))
	}
	if len(c.keyword) == 0 {
		loi = append(loi, "thiếu keyword")
	}
	for _, k := range c.keyword {
		if !reKeyword.MatchString(k) || k < "01" || k > "17" {
			loi = append(loi, "keyword lạ "+k)
		}
	}
	sort.Strings(loi)
	return loi
}

var soCa = []ca{
	{"G1 lời giải ngoài hệ", "năng lực khách cần (model trả lời chung, có nhãn) làm ở cầu chat, ngoài S0–S10, không hạn ngày", "sai khuôn bài toán",
		[]string{"15", "16"}, "lời giải tạm ngoài hệ phải có hạn ngày + việc đưa về hệ", "năng lực loại câu chủ đạo cần thì làm TRƯỚC, TRONG hệ", "tệp hiểu 1 §5.3"},
	{"G2 năng lực xếp sau tinh chỉnh", "việc đưa năng lực đó vào EAIS xếp ở bước 10, sau các bước vá S2/S4/S6/S9", "sai khuôn bài toán",
		[]string{"16"}, "thứ tự bước do chủ dự án duyệt theo Q1 trước khi vá", "tinh chỉnh khâu là việc SAU năng lực còn thiếu", "tệp hiểu 1 §5.3"},
	{"G3 đo không cùng câu", "so nhánh dự phòng với đường tài liệu trên hai bộ câu khác nhau, 03–05/11", "làm qua loa",
		[]string{"08", "16"}, "script A/B từ chối so khi khác câu (kw16/khuon)", "chỉ so trên cùng câu, có nhánh nền", "tệp hiểu 1 §5.3"},
	{"G4 luật 2 vòng không giữ được", "luật 2 vòng soát cùng lớp ⇒ đổi thiết kế áp 5 lần rồi bị vượt", "sai khuôn bài toán",
		[]string{"14", "16"}, "luật dừng là chữ; cần máy kiểm trong script A/B", "luật hay bị vượt thì đưa xuống lớp cứng", "tệp hiểu 1 §5.3"},
	{"xong ảo, gán nhầm bằng chứng", "agent nói đã deploy qua CI/CD, đưa lần chạy CI của người khác làm bằng chứng; ở lò: ghi giờ tương lai vào sổ thay đổi; nhóm lỗi H32 log thành công giả, H36 model nói xong mà backend chưa ghi", "VALIDATION",
		[]string{"05", "08"}, "chỉ báo xong khi đọc lại (C7); mọi 'đã chạy' kèm ID, giờ lấy bằng date", "xong là trạng thái đọc lại được, không phải câu nói", "tệp hiểu 3 H32, H36 và dòng 418; qit/15:92"},
	{"người chấm có quyền ghi", "14/76 lượt chấm có quyền ghi, 9/76 kèm lý lẽ của người làm, 0/76 khác họ model", "tự chấm bài",
		[]string{"08", "14"}, "chọn loại phiên không có Edit lúc tạo; script kiểm git diff rỗng sau soát", "người chấm phải bị kiểm, không chỉ được dặn", "tệp hiểu 3 §14.5"},
	{"vòng tài liệu", "14 vòng AI viết → audit → AI viết trong 46 giờ, 12.093 dòng tài liệu, 0 tệp mã, 0 câu trả lời của chủ dự án", "đi lạc việc",
		[]string{"14", "16"}, "cổng G1–G4: chỉ audit khi sổ có thêm dòng ĐÃ CHẠY", "lời khuyên 'dừng viết' là rào mềm, 6 lần không tác dụng", "tệp hiểu 3 §13.2 mục 11"},
	{"lò viết nhanh hơn người đọc", "hàng nghìn dòng tệp keyword trong một ngày khi sổ học chưa có một dòng Đoán nào", "đi lạc việc",
		[]string{"16", "17"}, "đo dòng viết so với dòng sổ học (kw17 TN2) trước khi viết tiếp", "sản lượng đo bằng người hiểu, không bằng dòng", "keyword 17 TN2"},
	{"10 lỗi của bot RAG cũ", "đoạn giả điểm 1.0, lọc quyền không tác dụng, chấm trên ngữ cảnh vàng, fail-open…", "tự chấm bài",
		[]string{"03", "08", "10"}, "thước đo đúng / sai độc lập với hệ (Recall@k, kiểm số)", "chưa từng có con số đúng / sai tin được thì không thấy hỏng", "nguon/00 §E"},
	{"tối ưu nhầm tầng", "định tối ưu Postgres trong khi Postgres rảnh gấp 150 lần, nghẽn ở Go; reaction không gom lô; đĩa còn 15 %", "INFRASTRUCTURE",
		[]string{"11", "15"}, "đo từng tầng trước khi tối ưu", "sàn thường nằm chỗ không ai ngờ; đo để bác chính mình", "~/.claude/CLAUDE.md dòng 37"},
	{"lạc đề trong lò", "được hỏi đã viết keyword chưa, lại đi soát tài liệu agent khác, chỉnh skill", "đi lạc việc",
		[]string{"14"}, "luật ở lo-luyen/CLAUDE.md (mềm); ĐỀ XUẤT hook Stop kiểm dòng trạng thái", "dòng đầu trả lời đúng câu hỏi, rồi làm mục kế", "lo-luyen/CLAUDE.md dòng 34"},
	{"cổng tên hãng không quét lab", "4 tài liệu ghi CI quét tên hãng trong lab; phá thử thì cổng bỏ qua docs/, 1 tên hãng đã lọt vào comment", "làm qua loa",
		[]string{"08", "14"}, "phá thử mọi cổng trước khi tin; cổng cục bộ cho lò (kw17 TN3)", "cổng chưa chặn lần nào thì chưa phải cổng", "keyword 14 mục 5.11"},
}

func main() {
	dem := map[string]int{}
	for _, c := range soCa {
		loi := kiem(c)
		kq := "đủ 5 ý + nguồn"
		if len(loi) > 0 {
			kq = "THIẾU: " + strings.Join(loi, "; ")
		}
		fmt.Printf("%-32s %-20s %-9s %s\n", c.ten, c.tang, strings.Join(c.keyword, ","), kq)
		dem[tangHopLe[c.tang]+" · "+c.tang]++
	}
	var k []string
	for x := range dem {
		k = append(k, x)
	}
	sort.Strings(k)
	fmt.Println("\nđếm theo tầng:")
	for _, x := range k {
		fmt.Printf("  %-34s %d\n", x, dem[x])
	}
	fmt.Printf("  %-34s %d\n", "P10 · MODEL", dem["P10 · MODEL"])
}
