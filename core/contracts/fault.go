package contracts

import (
	"errors"
	"net/http"
	"strings"
)

const (
	FaultInput  = "input"
	FaultPolicy = "policy"
	FaultData   = "data"
	FaultCode   = "code"
)

const (
	KindRateLimit   = "rate_limit"
	KindUnavailable = "unavailable"
	KindUnreachable = "unreachable"
	KindTimeout     = "timeout"
	KindBadResponse = "bad_response"
)

const (
	thirdPartyPrefix = "third_party:"
	infraPrefix      = "infra:"
)

func ThirdParty(provider, kind string) string { return thirdPartyPrefix + provider + ":" + kind }
func Infra(component string) string           { return infraPrefix + component }

func isTransientKind(kind string) bool {
	switch kind {
	case KindRateLimit, KindUnavailable, KindUnreachable, KindTimeout, KindBadResponse:
		return true
	default:
		return false
	}
}

type Fault struct {
	Label string
	Err   error
}

func (f *Fault) Error() string {
	if f == nil {
		return ""
	}
	if f.Err == nil {
		return f.Label
	}
	return f.Err.Error()
}

func (f *Fault) Unwrap() error {
	if f == nil {
		return nil
	}
	return f.Err
}

func Label(label string, err error) error {
	if err == nil {
		return nil
	}
	if FaultOf(err) != "" {
		return err
	}
	if strings.TrimSpace(label) == "" {
		label = FaultCode
	}
	return &Fault{Label: label, Err: err}
}

func Errorf(label, msg string) error {
	if strings.TrimSpace(label) == "" {
		label = FaultCode
	}
	return &Fault{Label: label, Err: errors.New(msg)}
}

func FaultOf(err error) string {
	var f *Fault
	if errors.As(err, &f) {
		return f.Label
	}
	return ""
}

func IsThirdParty(err error) bool { return strings.HasPrefix(FaultOf(err), thirdPartyPrefix) }

func Retryable(err error) bool {
	label := FaultOf(err)
	if strings.HasPrefix(label, infraPrefix) {
		return true
	}
	rest, ok := strings.CutPrefix(label, thirdPartyPrefix)
	if !ok {
		return false
	}
	_, kind, ok := strings.Cut(rest, ":")
	return ok && isTransientKind(kind)
}

func HTTPStatus(err error) int {
	if err == nil {
		return http.StatusOK
	}
	label := FaultOf(err)
	switch {
	case label == FaultInput:
		return http.StatusBadRequest
	case label == FaultPolicy:
		return http.StatusForbidden
	case label == FaultData:
		return http.StatusConflict
	case Retryable(err):
		return http.StatusServiceUnavailable
	case strings.HasPrefix(label, thirdPartyPrefix):
		return http.StatusBadGateway
	default:
		return http.StatusInternalServerError
	}
}
