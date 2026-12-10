package meta

import "testing"

func TestNumberKindsDefaultOff(t *testing.T) {
	m, problems, err := docPackNguong(t, "")
	if err != nil || len(problems) > 0 || m.NumberKinds {
		t.Fatalf("không khai: muốn tắt, được %v %v %v", m.NumberKinds, problems, err)
	}
	m, problems, err = docPackNguong(t, "number_kinds: true\n")
	if err != nil || len(problems) > 0 || !m.NumberKinds {
		t.Fatalf("khai true: muốn bật, được %v %v %v", m.NumberKinds, problems, err)
	}
}
