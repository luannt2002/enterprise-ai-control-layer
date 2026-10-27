package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// raGia dựng đầu ra winreport -v giả: dòng TỔNG và từng ca theo đúng khuôn in của winreport.
func raGia(dat, tong int, do ...string) string {
	var b strings.Builder
	b.WriteString("BỘ CA WIN\nrouting               3/3  \n")
	fmt.Fprintf(&b, "%-20s %3d/%-3d\n\nCA ĐỎ:\n", "TỔNG", dat, tong)
	b.WriteString("  ĐẠT WIN-I-001 [entity] \n      → \"…\"\n")
	for _, id := range do {
		b.WriteString("  ĐỎ  " + id + " [entity] thiếu số 3.850 trong câu trả lời\n      → \"…\"\n")
	}
	return b.String()
}

func TestChamCongWin(t *testing.T) {
	moc := "# chú thích\nh1 WIN-I-201\n\nh3 WIN-I-507\n"
	bo := []string{"h1", "h3"}
	for _, c := range []struct {
		ten     string
		outs    map[string]string
		code    int
		phaiCo  []string
		khongCo []string
	}{
		{"đúng mốc: xanh", map[string]string{"h1": raGia(2, 3, "WIN-I-201"), "h3": raGia(4, 5, "WIN-I-507")}, 0, []string{"h1 TỔNG 2/3", "2 ca đỏ, mốc 2"}, []string{"ĐỎ MỚI", "HẾT ĐỎ"}},
		{"ca đỏ mới: đỏ, nêu đúng tên", map[string]string{"h1": raGia(1, 3, "WIN-I-201", "WIN-I-429"), "h3": raGia(4, 5, "WIN-I-507")}, 1, []string{"ĐỎ MỚI so với mốc (1 ca):\n  h1 WIN-I-429"}, []string{"HẾT ĐỎ"}},
		{"cùng mã ở bộ khác là ca khác", map[string]string{"h1": raGia(2, 3, "WIN-I-201"), "h3": raGia(3, 5, "WIN-I-507", "WIN-I-201")}, 1, []string{"h3 WIN-I-201"}, nil},
		{"ca hết đỏ: nhắc cập nhật mốc, không đỏ", map[string]string{"h1": raGia(3, 3), "h3": raGia(4, 5, "WIN-I-507")}, 0, []string{"HẾT ĐỎ so với mốc (1 ca)", "h1 WIN-I-201"}, []string{"ĐỎ MỚI"}},
		{"bộ không có dòng TỔNG (winreport lỗi): đỏ", map[string]string{"h1": "LỖI: open /khong-co/manifest.json", "h3": raGia(4, 5, "WIN-I-507")}, 1, []string{"h1 KHÔNG có ca được chấm"}, nil},
		{"tổng 0: rỗng không phải xanh", map[string]string{"h1": raGia(0, 0), "h3": raGia(4, 5, "WIN-I-507")}, 1, []string{"h1 KHÔNG có ca được chấm"}, nil},
		{"khuôn in đổi, không đọc được tên đỏ: đỏ", map[string]string{"h1": strings.ReplaceAll(raGia(2, 3, "WIN-I-201"), "ĐỎ  ", "ĐỎ "), "h3": raGia(4, 5, "WIN-I-507")}, 1, []string{"h1 đọc được 0 tên ca đỏ, dòng TỔNG 2/3 báo 1"}, nil},
	} {
		var out bytes.Buffer
		if code := cham(moc, bo, c.outs, &out); code != c.code {
			t.Errorf("%s: mã thoát %d, muốn %d\n%s", c.ten, code, c.code, out.String())
		}
		for _, s := range c.phaiCo {
			if !strings.Contains(out.String(), s) {
				t.Errorf("%s: thiếu %q\n%s", c.ten, s, out.String())
			}
		}
		for _, s := range c.khongCo {
			if strings.Contains(out.String(), s) {
				t.Errorf("%s: không được có %q\n%s", c.ten, s, out.String())
			}
		}
	}
}
