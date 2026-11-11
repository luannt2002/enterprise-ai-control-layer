// So nhánh mới với nhánh nền CHỈ trên cùng câu, và luật dừng vá (keyword 16; ~/.claude/CLAUDE.md câu 5):
// nhánh nền thắng · 2 bước liên tiếp không tăng ⇒ DỪNG vá, xét lại khuôn. Vế "hoặc hoà" là luật của lò (keyword 16), không có
// trong CLAUDE.md. Số liệu là minh hoạ, không phải số của case thật.
package main

import (
	"fmt"
	"sort"
)

type soSanh struct {
	chung          []string
	nenDat, moiDat int
	nhan           string // SMOKE khi < 20 câu chung (skill hoc-sau-keyword)
}

func cungCau(nen, moi map[string]bool) soSanh {
	var r soSanh
	for c := range nen {
		if _, co := moi[c]; co {
			r.chung = append(r.chung, c)
		}
	}
	sort.Strings(r.chung)
	for _, c := range r.chung {
		if nen[c] {
			r.nenDat++
		}
		if moi[c] {
			r.moiDat++
		}
	}
	r.nhan = "đủ cỡ"
	if len(r.chung) < 20 {
		r.nhan = "SMOKE"
	}
	return r
}

// dungVa: "DỪNG" khi nhánh mới không hơn nhánh nền, hoặc có 2 bước liên tiếp không tăng; "CẦN NGƯỜI XEM" khi mẫu
// chung là SMOKE (< 20 câu): chưa đủ để kết luận, máy không tự quyết. Vế thứ ba của luật (2 vòng soát KHÔNG ĐẠT
// cùng lớp lỗi) chưa có trong mã: nó cần sổ soát, không phải điểm số.
func dungVa(s soSanh, diemTungBuoc []int) (string, string) {
	if s.nhan == "SMOKE" {
		return "CẦN NGƯỜI XEM", fmt.Sprintf("chỉ %d câu chung (SMOKE): chưa đủ để kết luận nhánh nào hơn", len(s.chung))
	}
	if s.moiDat <= s.nenDat {
		return "DỪNG", "nhánh nền thắng hoặc hoà trên cùng câu"
	}
	for i := 2; i < len(diemTungBuoc); i++ {
		if diemTungBuoc[i] <= diemTungBuoc[i-1] && diemTungBuoc[i-1] <= diemTungBuoc[i-2] {
			return "DỪNG", fmt.Sprintf("bước %d và %d liên tiếp không tăng", i, i+1)
		}
	}
	return "VÁ TIẾP", ""
}

func ti(dat, tong int) string { return fmt.Sprintf("%d/%d", dat, tong) }

func main() {
	// Nhánh nền chạy 12 câu c01–c12. Nhánh mới chạy 10 câu: c07–c12 và 4 câu mới d01–d04 (dễ hơn).
	nen := map[string]bool{}
	for i, d := range []bool{true, false, false, true, false, false, true, true, false, true, true, false} {
		nen[fmt.Sprintf("c%02d", i+1)] = d
	}
	moi := map[string]bool{"c07": true, "c08": false, "c09": false, "c10": true, "c11": true, "c12": false,
		"d01": true, "d02": true, "d03": true, "d04": true}
	demDat := func(m map[string]bool) (n int) {
		for _, d := range m {
			if d {
				n++
			}
		}
		return
	}
	fmt.Printf("so NGÂY THƠ (khác câu): nền %s · mới %s\n", ti(demDat(nen), len(nen)), ti(demDat(moi), len(moi)))
	s := cungCau(nen, moi)
	fmt.Printf("so CÙNG CÂU (%d câu %v, %s): nền %s · mới %s\n", len(s.chung), s.chung, s.nhan, ti(s.nenDat, len(s.chung)), ti(s.moiDat, len(s.chung)))
	kq, lyDo := dungVa(s, []int{3, 5, 5, 4})
	fmt.Printf("luật dừng vá: %s (%s)\n", kq, lyDo)
}
