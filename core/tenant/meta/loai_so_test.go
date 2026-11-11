package meta

import "testing"

// Bước 3: number_kinds (S9 kiểm theo loại số) mặc định TẮT — pack không khai khoá chạy y như cũ; khai true mới bật.
func TestNumberKindsMacDinhTat(t *testing.T) {
	m, problems, err := docPackNguong(t, "")
	if err != nil || len(problems) > 0 || m.NumberKinds {
		t.Fatalf("không khai: muốn tắt, được %v %v %v", m.NumberKinds, problems, err)
	}
	m, problems, err = docPackNguong(t, "number_kinds: true\n")
	if err != nil || len(problems) > 0 || !m.NumberKinds {
		t.Fatalf("khai true: muốn bật, được %v %v %v", m.NumberKinds, problems, err)
	}
}
