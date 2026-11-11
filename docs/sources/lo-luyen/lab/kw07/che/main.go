// Che khoá và chuỗi giống bí mật TRƯỚC khi ghi log hoặc gửi cho model.
// Cùng ý với traces.Sanitize mà EAIS dùng ở S10 (core/pipeline/ask.go:339-341). Mọi khoá dưới đây là chuỗi GIẢ.
package main

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	daChe     = "[ĐÃ CHE]"     // chắc là bí mật: có nhãn (api_key=, Bearer)
	daCheMoHo = "[CHE: MƠ HỒ]" // chỉ giống bí mật theo hình dạng: che cho an toàn, nhưng gọi tên là nghi để đếm và xét
)

// tenKhoa: tên khoá có nhãn, kể cả tên ghép (access_token, client_secret).
const tenKhoa = `(?i)\b([\w-]*?(?:api[_-]?key|token|password|secret|mat_khau))`

var (
	reNhay   = regexp.MustCompile(tenKhoa + `("?\s*[:=]\s*")[^"]*`)                            // giá trị trong ngoặc kép (JSON, password="…"): che tới dấu nháy đóng
	reGan    = regexp.MustCompile(tenKhoa + `("?\s*[:=]\s*)(?:(?:bearer|basic)\s+)?[^\s"]+`)   // giá trị trần; "token: Bearer x" che cả x
	reBearer = regexp.MustCompile(`(?i)\b(bearer\s+|authorization["\[\s:]*basic\s+)[^\s"\]]+`) // cả dạng JSON "Authorization": "Basic …" và map[Authorization:[Basic …]]
	reDai    = regexp.MustCompile(`\b[A-Za-z0-9_-]{24,}\b`)                                    // chuỗi dài liền, không dấu cách
)

func coChuVaSo(s string) bool {
	return strings.ContainsAny(s, "0123456789") && strings.IndexFunc(s, func(r rune) bool {
		return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
	}) >= 0
}

// che: thà che dư (mất một mã lô khi đọc log) còn hơn lộ một khoá. Chỗ không phân biệt được thì che VÀ gắn nhãn MƠ HỒ.
func che(s string) string {
	s = reNhay.ReplaceAllString(s, "${1}${2}"+daChe)
	s = reGan.ReplaceAllString(s, "${1}${2}"+daChe)
	s = reBearer.ReplaceAllString(s, "${1}"+daChe)
	return reDai.ReplaceAllStringFunc(s, func(m string) string {
		if coChuVaSo(m) {
			return daCheMoHo
		}
		return m
	})
}

var mau = []string{
	"gọi model lỗi 401, api_key=gia-khong-that-0001 đã hết hạn",
	"Authorization: Bearer Ab12Cd34Ef56Gh78Ij90Kl12",
	"chị gửi khoá Xy98Wv76Ut54Sr32Qp10On98 để test",
	"máy 03 đổ 380 lít, phiếu PD-22, quy định QT-01",
	"mã lô PHIEU-2026-11-05-000123456 bị trùng",
}

func main() {
	for i, s := range mau {
		fmt.Printf("%d. trước: %s\n   sau  : %s\n", i+1, s, che(s))
	}
}
