// Lọc quyền TRƯỚC hay SAU khi chấm điểm truy hồi. Cùng ý với intelligence/rag/rag.go:775-797 của EAIS:
// chỉ chấm trên đoạn người hỏi được thấy, và IDF cũng chỉ tính trên các đoạn đó.
package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

type doan struct {
	id, chu string
	vai     string // vai được đọc: "all" hoặc "ban-gd"; rỗng = thiếu nhãn quyền
}

var kho = []doan{
	{"QT-01", "định mức dầu máy đào 400 lít mỗi lần đổ", "all"},
	{"QT-02", "quy trình xin vượt định mức dầu phải có phó giám đốc duyệt", "all"},
	{"QT-03", "an toàn khi đổ dầu tại công trường", "all"},
	{"MAT-1", "định mức dầu máy đào mới dự kiến cắt còn 350 lít, chưa công bố", "ban-gd"},
	{"MAT-2", "định mức dầu mới cho máy đào của nhà thầu phụ, ưu đãi riêng", "ban-gd"},
}

// quyen: THẤY / KHÔNG / MƠ HỒ. Đoạn thiếu nhãn quyền là mơ hồ: không đoán là "all"; không đưa vào (đóng mặc định), báo để gắn nhãn.
func quyen(d doan, vai string) string {
	switch {
	case d.vai == "":
		return "MƠ HỒ"
	case d.vai == "all" || d.vai == vai:
		return "THẤY"
	}
	return "KHÔNG"
}

func thay(d doan, vai string) bool { return quyen(d, vai) == "THẤY" }

// cham: điểm = tổng IDF của từ câu hỏi có trong đoạn. IDF tính trên tapIDF (tập đoạn dùng để đếm).
// Cộng theo thứ tự từ cố định để điểm tất định (số thực không kết hợp, keyword 01).
func cham(hoi string, ds []doan, tapIDF []doan) map[string]float64 {
	tu := strings.Fields(hoi)
	idf := map[string]float64{}
	for _, w := range tu {
		n := 0
		for _, d := range tapIDF {
			if strings.Contains(d.chu, w) {
				n++
			}
		}
		idf[w] = math.Log(1 + float64(len(tapIDF))/float64(1+n))
	}
	diem := map[string]float64{}
	for _, d := range ds {
		for _, w := range tu {
			if strings.Contains(d.chu, w) {
				diem[d.id] += idf[w]
			}
		}
	}
	return diem
}

func top(diem map[string]float64, k int) []string {
	var ids []string
	for id, s := range diem {
		if s > 0 {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool {
		if diem[ids[i]] != diem[ids[j]] {
			return diem[ids[i]] > diem[ids[j]]
		}
		return ids[i] < ids[j]
	})
	if len(ids) > k {
		ids = ids[:k]
	}
	return ids
}

func loc(ids []string, vai string) []string {
	var out []string
	for _, id := range ids {
		for _, d := range kho {
			if d.id == id && thay(d, vai) {
				out = append(out, id)
			}
		}
	}
	return out
}

func thayDuoc(vai string) []doan {
	var out []doan
	for _, d := range kho {
		if thay(d, vai) {
			out = append(out, d)
		}
	}
	return out
}

// truyHoi là đường đúng, dùng chung cho main và test: lọc theo vai TRƯỚC, rồi chấm và IDF chỉ trên đoạn được thấy.
func truyHoi(hoi, vai string, k int) []string {
	v := thayDuoc(vai)
	return top(cham(hoi, v, v), k)
}

func main() {
	hoi, vai, k := "định mức dầu máy đào mới", "doi-truong", 2
	fmt.Printf("câu hỏi %q · người hỏi vai %q · lấy k=%d đoạn\n\n", hoi, vai, k)
	tatCa := top(cham(hoi, kho, kho), k)
	fmt.Println("(a) QUÊN lọc quyền          :", tatCa, "← lộ đoạn mật")
	fmt.Println("(b) lọc SAU khi lấy top-k   :", loc(tatCa, vai), "← còn ít hoặc rỗng: hệ nói \"không đủ bằng chứng\"")
	fmt.Println("(c) lọc TRƯỚC rồi mới chấm  :", truyHoi(hoi, vai, k))
	v := thayDuoc(vai)
	d1, d2 := cham(hoi, v, kho)["QT-01"], cham(hoi, v, v)["QT-01"]
	fmt.Printf("\nđiểm của QT-01 khi IDF đếm cả đoạn mật: %.3f · chỉ đếm đoạn được thấy: %.3f\n", d1, d2)
}
