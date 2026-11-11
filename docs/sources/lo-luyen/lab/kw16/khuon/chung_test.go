package main

import (
	"fmt"
	"testing"
)

// Nhãn SMOKE tính trên số câu CHUNG: hai nhánh mỗi bên 31 câu mà chỉ 6 câu chung thì vẫn là SMOKE.
func TestSmokeTheoCauChung(t *testing.T) {
	nen, moi := map[string]bool{}, map[string]bool{}
	for i := 0; i < 31; i++ {
		nen[fmt.Sprint("n", i)] = true
		moi[fmt.Sprint("m", i)] = true
	}
	for i := 0; i < 6; i++ {
		moi[fmt.Sprint("n", i)] = true
		delete(moi, fmt.Sprint("m", i))
	}
	if s := cungCau(nen, moi); len(s.chung) != 6 || s.nhan != "SMOKE" {
		t.Errorf("31 câu mỗi bên, 6 câu chung: muốn SMOKE trên 6 câu, ra %d câu chung, nhãn %q", len(s.chung), s.nhan)
	}
}
