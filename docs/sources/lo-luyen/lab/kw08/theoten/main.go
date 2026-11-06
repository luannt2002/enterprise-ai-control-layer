// So kết quả test giữa bản nền và bản mới: đếm SỐ hay đối chiếu theo TÊN.
// SKIP không bao giờ tính là xanh (cùng luật với CI của EAIS: .github/workflows/ci.yml:89-90).
package main

import (
	"fmt"
	"sort"
)

type ketQua map[string]string // tên test → PASS / FAIL / SKIP

func demXanh(k ketQua) int {
	n := 0
	for _, v := range k {
		if v == "PASS" {
			n++
		}
	}
	return n
}

// theoTen trả các khác biệt có tên, theo thứ tự tên để đầu ra tất định.
func theoTen(nen, moi ketQua) []string {
	var ten []string
	for t := range nen {
		ten = append(ten, t)
	}
	for t := range moi {
		if _, co := nen[t]; !co {
			ten = append(ten, t)
		}
	}
	sort.Strings(ten)
	var out []string
	for _, t := range ten {
		a, coA := nen[t]
		b, coB := moi[t]
		switch {
		case !coB:
			out = append(out, t+": MẤT (có ở bản nền, không còn ở bản mới)")
		case !coA:
			out = append(out, t+": MỚI ("+b+")")
		case b == "SKIP":
			out = append(out, t+": SKIP (không phải xanh)")
		case a != b:
			out = append(out, t+": "+a+" → "+b)
		}
	}
	return out
}

func main() {
	nen := ketQua{"TestRLSChanTenantKhac": "PASS", "TestKiemSo": "PASS", "TestRouter": "PASS", "TestGhiMotLan": "PASS"}
	moi := ketQua{"TestKiemSo": "PASS", "TestRouter": "PASS", "TestGhiMotLan": "SKIP", "TestRouterMoi": "PASS", "TestCache": "PASS"}
	fmt.Printf("đếm số: bản nền %d xanh · bản mới %d xanh → \"không giảm\"\n\n", demXanh(nen), demXanh(moi))
	fmt.Println("đối chiếu theo tên:")
	for _, d := range theoTen(nen, moi) {
		fmt.Println("  " + d)
	}
}
