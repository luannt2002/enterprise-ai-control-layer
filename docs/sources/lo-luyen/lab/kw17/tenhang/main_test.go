package main

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestKhongTenHangTrongMaLo(t *testing.T) {
	goc, err := gocRepo()
	if err != nil {
		t.Fatalf("cần cây git của EAIS: %v", err)
	}
	cam, n, gap, err := quet(goc)
	if err != nil {
		t.Fatal(err)
	}
	if cam < 10 || n < 50 { // rỗng không phải xanh
		t.Fatalf("chỉ có %d băm, quét %d tệp", cam, n)
	}
	for f, k := range gap {
		t.Errorf("%s: %d từ trùng danh sách tên hãng — tên hãng, model, endpoint chỉ ở .env", f, k)
	}
}

// Ca âm cho cách tách từ, với một tên giả (băm tính lúc chạy): bắt được khi dính trong định danh CamelCase và cạnh số.
func TestTachTuBatTenDinh(t *testing.T) {
	h := sha256.Sum256([]byte("hangxyz"))
	cam := hex.EncodeToString(h[:])
	for _, s := range []string{"// hangxyz", "type HangxyzClient struct{}", "model := \"hangxyz3\""} {
		bat := false
		for w := range tu(s) {
			g := sha256.Sum256([]byte(w))
			bat = bat || hex.EncodeToString(g[:]) == cam
		}
		if !bat {
			t.Errorf("không bắt được tên giả trong %q", s)
		}
	}
}
