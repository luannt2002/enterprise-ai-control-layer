// Ghi đúng một lần khi mạng đứt đúng lúc: kho đã COMMIT nhưng câu trả lời "đã ghi" không về tới bên gọi.
// So bên gọi ngây thơ (thấy lỗi là thử lại) với bên gọi có khoá chống trùng + phân loại UNKNOWN + đọc lại.
// Kho ở đây là map trong RAM (minh hoạ); EAIS làm điều này trên PostgreSQL thật (execution/commands).
package main

import (
	"errors"
	"fmt"
)

var errMatTraLoi = errors.New("đứt kết nối sau khi gửi COMMIT: không biết đã ghi chưa")

type kho struct {
	phieu  []string          // các phiếu đã ghi
	theoKh map[string]string // khoá chống trùng → mã phiếu (ràng buộc UNIQUE trong DB thật)
	matLan int               // số lần tới, kho ghi xong nhưng câu trả lời bị mất (mô phỏng mạng đứt)
}

// tao ghi một phiếu. Có khoá thì khoá trùng trả lại phiếu cũ, không ghi thêm.
func (k *kho) tao(khoa string, lit int) (string, error) {
	if khoa != "" {
		if ma, ok := k.theoKh[khoa]; ok {
			return ma, nil
		}
	}
	ma := fmt.Sprintf("P-%d", len(k.phieu)+1)
	k.phieu = append(k.phieu, fmt.Sprintf("%s: %d lít", ma, lit))
	if khoa != "" {
		k.theoKh[khoa] = ma
	}
	if k.matLan > 0 { // đã COMMIT xong, nhưng câu trả lời không về
		k.matLan--
		return "", errMatTraLoi
	}
	return ma, nil
}

func (k *kho) docLai(khoa string) (string, bool) { ma, ok := k.theoKh[khoa]; return ma, ok }

func nganTho(k *kho) string {
	for lan := 1; lan <= 3; lan++ {
		if ma, err := k.tao("", 380); err == nil {
			return "báo DONE " + ma
		}
	}
	return "báo FAILED"
}

// ketCuc: lỗi TRƯỚC khi gửi COMMIT là FAILED chắc chắn; lỗi SAU khi gửi là UNKNOWN, phải đối soát, không đoán.
func coKhoa(k *kho, khoa string) string {
	ma, err := k.tao(khoa, 380)
	if errors.Is(err, errMatTraLoi) {
		// UNKNOWN: không đoán FAILED rồi ghi lại. Đối soát bằng khoá (đọc lại); không thấy thì gửi lại CÙNG khoá.
		if m, ok := k.docLai(khoa); ok {
			return "UNKNOWN → đọc lại theo khoá thấy " + m + " → báo DONE " + m
		}
		if ma, err = k.tao(khoa, 380); err != nil {
			return "UNKNOWN, báo người kiểm"
		}
	}
	if m, ok := k.docLai(khoa); !ok || m != ma { // C7: chỉ DONE khi đọc lại thấy đúng phiếu
		return "ghi xong nhưng đọc lại không khớp: UNKNOWN"
	}
	return "báo DONE " + ma
}

func main() {
	for _, c := range []struct {
		ten  string
		dut  bool
		chay func(*kho) string
	}{
		{"ngây thơ, mạng ổn", false, nganTho},
		{"ngây thơ, mạng đứt 1 lần", true, nganTho},
		{"có khoá, mạng ổn", false, func(k *kho) string { return coKhoa(k, "lenh-0611-001") }},
		{"có khoá, mạng đứt 1 lần", true, func(k *kho) string { return coKhoa(k, "lenh-0611-001") }},
	} {
		k := &kho{theoKh: map[string]string{}}
		if c.dut {
			k.matLan = 1
		}
		kq := c.chay(k)
		fmt.Printf("%-26s → %-58s kho có %d phiếu %v\n", c.ten, kq, len(k.phieu), k.phieu)
	}
}
