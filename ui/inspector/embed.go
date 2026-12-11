package inspector

import _ "embed"

//go:embed inspector.html
var LiveWorkbenchHTML string

//go:embed report.html
var EvalReportHTML string
