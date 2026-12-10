package normalization

import (
	"testing"

	"golang.org/x/text/unicode/norm"
)

func TestFoldAndHasDiacriticHandleNFDInput(t *testing.T) {
	nfd := norm.NFD.String("Tiếng Việt đĐ hoá")
	if got := Fold(nfd); got != "tieng viet dd hoa" {
		t.Fatalf("Fold(NFD) = %q; muốn %q", got, "tieng viet dd hoa")
	}
	if !HasDiacritic(norm.NFD.String("a\u0301")) {
		t.Fatal("HasDiacritic(NFD 'á') phải trả true")
	}
	if HasDiacritic("hello 123") {
		t.Fatal("HasDiacritic('hello 123') phải trả false")
	}
}
