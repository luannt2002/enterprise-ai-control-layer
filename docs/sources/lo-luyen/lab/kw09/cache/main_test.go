package main

import "testing"

var kho = []muc{{"a", "định mức dầu năm 2025 là bao nhiêu", "400 lít"}}

func TestCoKhoaKhongTrungNham(t *testing.T) {
	if _, ok := tra(kho, "a", "định mức dầu năm 2026 là bao nhiêu", true); ok {
		t.Error("khác năm mà vẫn trúng cache")
	}
	for _, tn := range []string{"b", "ab", "a2", "A"} { // tenant khác hẳn, hay chỉ trùng tiền tố / khác hoa thường
		if _, ok := tra(kho, tn, "định mức dầu năm 2025 là bao nhiêu", true); ok {
			t.Errorf("tenant %q trúng cache của tenant \"a\": rò dữ liệu", tn)
		}
	}
}

// Ca âm khó: phủ định và đổi đơn vị đổi nghĩa mà cosine vẫn cao; khác chủ đề thì cosine thấp.
func TestPhuDinhDonViChuDeKhongTrung(t *testing.T) {
	for _, cau := range []string{"định mức dầu năm 2025 không phải là bao nhiêu", "định mức dầu năm 2025 là bao nhiêu khối", "lịch nghỉ lễ năm 2025 là bao nhiêu"} {
		if _, ok := tra(kho, "a", cau, true); ok {
			t.Errorf("%q không được trúng cache của %q", cau, kho[0].cau)
		}
	}
}

// Ca mơ hồ: hai mục cùng khoá cùng giống mà khác câu trả lời thì không dùng cache.
func TestHaiMucKhacTraLoiLaMoHo(t *testing.T) {
	hai := []muc{{"a", "định mức dầu năm 2025 là bao nhiêu", "400 lít"}, {"a", "định mức dầu năm 2025 là bao nhiêu ạ", "380 lít"}}
	if tl, ok := tra(hai, "a", "định mức dầu năm 2025 là bao nhiêu", true); ok { // trúng cả hai: cosine 1 và 0,9355
		t.Errorf("hai mục khác câu trả lời mà vẫn trả %q", tl)
	}
}

func TestCoKhoaVanTrungCauGiong(t *testing.T) {
	if _, ok := tra(kho, "a", "định mức dầu năm 2025 là bao nhiêu ạ", true); !ok {
		t.Error("cùng tenant, cùng số, chỉ thêm \"ạ\" mà không trúng: cache vô dụng")
	}
}

// Ca phủ định mà NGƯỠNG không chặn được (cosine = √(7,01/8,01) ≈ 0,9355 ≥ 0,90): chỉ khoá cứng chặn.
func TestPhuDinhChiKhoaChan(t *testing.T) {
	cau := "định mức dầu năm 2025 không là bao nhiêu"
	if c := cosine(nhung(kho[0].cau), nhung(cau)); c < nguong {
		t.Fatalf("ca này phải vượt ngưỡng (%.4f < %.2f), kẻo ngưỡng chặn thay khoá", c, nguong)
	}
	if _, ok := tra(kho, "a", cau, true); ok {
		t.Errorf("%q đổi nghĩa bằng phủ định, không được trúng cache của %q", cau, kho[0].cau)
	}
}

// Mỗi từ cứng (đơn vị, phủ định) đều ở trong khoá: thêm đúng một từ đó vào câu đã có trong cache thì cosine vẫn ≥ 0,90
// (√(7,01/8,01) ≈ 0,9355, tính tay) nên chỉ khoá chặn được. Danh sách ghi tay, không đọc từ tuCung.
func TestMoiTuCungDeuTrongKhoa(t *testing.T) {
	for _, w := range []string{"lít", "khối", "kg", "tấn", "không", "chưa", "chẳng"} {
		cau := "định mức dầu năm 2025 " + w + " là bao nhiêu"
		if _, ok := tra(kho, "a", cau, true); ok {
			t.Errorf("thêm %q đổi nghĩa mà vẫn trúng cache", w)
		}
	}
}

// Từ cứng viết hoa (đầu câu, hay gõ hoa cả từ) vẫn là từ cứng: "Không …" đổi nghĩa thì không được trúng cache.
func TestTuCungVietHoaVanTrongKhoa(t *testing.T) {
	for _, cau := range []string{"Không định mức dầu năm 2025 là bao nhiêu", "định mức dầu năm 2025 KHÔNG là bao nhiêu"} {
		if _, ok := tra(kho, "a", cau, true); ok {
			t.Errorf("%q đổi nghĩa mà vẫn trúng cache", cau)
		}
	}
}

// Hai mục cùng trúng mà CÙNG câu trả lời thì không mơ hồ: vẫn trúng cache.
func TestHaiMucCungTraLoiVanTrung(t *testing.T) {
	hai := []muc{kho[0], {"a", "định mức dầu năm 2025 là bao nhiêu ạ", "400 lít"}}
	if tl, ok := tra(hai, "a", "định mức dầu năm 2025 là bao nhiêu", true); !ok || tl != "400 lít" {
		t.Errorf("hai mục cùng trả \"400 lít\" phải trúng, ra %q, %v", tl, ok)
	}
}

// Dấu câu dính vào từ không giấu được từ cứng: "khối?" vẫn là "khối", "không?" vẫn là "không".
// Đổi lại "có … không?" không trúng "có …?": thà trượt cache còn hơn trúng nhầm.
func TestDauCauKhongGiauTuCung(t *testing.T) {
	for _, cau := range []string{"định mức dầu năm 2025 là bao nhiêu khối?", "định mức dầu năm 2025 không? là bao nhiêu"} {
		if _, ok := tra(kho, "a", cau, true); ok {
			t.Errorf("%q đổi nghĩa mà vẫn trúng cache", cau)
		}
	}
}

// Số MỘT chữ số cũng nằm trong khoá cứng: hỏi máy 5 không được trúng câu trả lời của máy 3.
func TestSoMotChuSoTrongKhoa(t *testing.T) {
	// câu dài 13 từ, khác đúng một từ: độ giống vẫn vượt ngưỡng, chỉ khoá cứng chặn được
	kho3 := []muc{{"a", "định mức dầu diesel của máy 3 tại công trường là bao nhiêu", "400 lít"}}
	if _, ok := tra(kho3, "a", "định mức dầu diesel của máy 5 tại công trường là bao nhiêu", true); ok {
		t.Error("máy 5 trúng câu trả lời của máy 3")
	}
}

// Túi từ: chữ số có trọng số 0,1, chữ thường 1 (điểm yếu cố ý của model nhúng minh hoạ).
func TestTrongSoChuSo(t *testing.T) {
	if v := nhung("năm 2025"); v["2025"] != 0.1 || v["năm"] != 1 {
		t.Errorf("muốn 2025 → 0,1, năm → 1; ra %v", v)
	}
}

// Chữ gõ kiểu tổ hợp (NFD: "o" + dấu mũ): "không" không được rơi khỏi khoá cứng; không chắc khoá thì trượt cache.
func TestChuToHopKhongTrungNham(t *testing.T) {
	if _, ok := tra(kho, "a", "định mức dầu năm 2025 không là bao nhiêu", true); ok {
		t.Error("\"không\" dạng NFD làm câu phủ định trúng cache của câu khẳng định")
	}
}
