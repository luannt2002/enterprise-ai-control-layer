package inspector

import (
	"strings"
	"testing"
)

func TestEmbeddedInspectorAssetsValid(t *testing.T) {
	if !strings.Contains(LiveWorkbenchHTML, "EAIS Visual RAG") {
		t.Fatalf("LiveWorkbenchHTML missing expected header")
	}
	if !strings.Contains(EvalReportHTML, "__EAIS_REPORT_JSON__") {
		t.Fatalf("EvalReportHTML missing JSON payload placeholder")
	}
}
