package meta

import (
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestMetaHasNoInternalEngineImports(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), e.Name(), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		n++
		for _, im := range f.Imports {
			if p, _ := strconv.Unquote(im.Path.Value); strings.HasPrefix(p, "github.com/luannt2002/enterprise-ai-control-layer/") {
				t.Errorf("%s import %s: phần meta của pack không được phụ thuộc gói nội bộ", e.Name(), p)
			}
		}
	}
	if n == 0 {
		t.Fatal("không thấy tệp .go nào: cổng rỗng không phải xanh")
	}
}
