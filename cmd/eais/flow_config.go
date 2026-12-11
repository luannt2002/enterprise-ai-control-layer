package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/luannt2002/enterprise-ai-control-layer/observability/traces"
)

type RuntimeMode string

const (
	ModeDev  RuntimeMode = "dev"
	ModeProd RuntimeMode = "prod"
)

type FlowLogConfig struct {
	Mode       RuntimeMode
	DevFlowLog bool
}

func LoadFlowLogConfig(defaultMode RuntimeMode, getenv func(string) string) FlowLogConfig {
	mode := defaultMode
	if getenv != nil {
		if raw := strings.ToLower(strings.TrimSpace(getenv("EAIS_ENV"))); raw != "" {
			mode = RuntimeMode(raw)
		}
	}
	cfg := FlowLogConfig{
		Mode:       mode,
		DevFlowLog: mode == ModeDev,
	}
	if getenv != nil {
		if raw := strings.ToLower(strings.TrimSpace(getenv("EAIS_DEV_FLOW_LOG"))); raw != "" {
			cfg.DevFlowLog = raw == "1" || raw == "true" || raw == "yes"
		}
	}
	return cfg
}

func (c FlowLogConfig) Validate() error {
	switch c.Mode {
	case ModeDev, ModeProd:
	default:
		return fmt.Errorf("flow_log: invalid EAIS_ENV mode %q (expected dev or prod)", c.Mode)
	}
	if c.Mode == ModeProd && c.DevFlowLog {
		return fmt.Errorf("flow_log: EAIS_DEV_FLOW_LOG cannot be enabled in prod mode")
	}
	return nil
}

func (c FlowLogConfig) NewLogger(w io.Writer) traces.FlowLogger {
	if c.Mode != ModeDev || !c.DevFlowLog {
		return traces.NoopFlowLogger{}
	}
	return traces.NewDevFlowLogger(w)
}
