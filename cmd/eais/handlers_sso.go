package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/auth"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

const maxAuthBody = 8 << 10

func (s *server) ssoLogin(w http.ResponseWriter, r *http.Request) {
	var req auth.SSOLoginRequest
	if err := decodeJSONBody(r.Body, maxAuthBody, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, errBody{Error: err.Error(), Fault: contracts.FaultInput})
		return
	}
	resp, err := s.sso.Login(r.Context(), req)
	if err != nil {
		if errors.Is(err, auth.ErrUnauthenticated) {
			w.Header().Set("WWW-Authenticate", `Bearer realm="eais"`)
			writeJSON(w, http.StatusUnauthorized, errBody{Error: err.Error(), Fault: contracts.FaultPolicy})
			return
		}
		fault := contracts.FaultOf(err)
		writeJSON(w, contracts.HTTPStatus(err), errBody{Error: publicMessage(fault, err.Error()), Fault: publicFault(fault)})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *server) ssoDelegate(w http.ResponseWriter, r *http.Request, pr contracts.Principal) {
	var req auth.DelegateRequest
	if err := decodeJSONBody(r.Body, maxAuthBody, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, errBody{Error: err.Error(), Fault: contracts.FaultInput})
		return
	}
	resp, err := s.sso.DelegateToAgent(r.Context(), pr, req)
	if err != nil {
		fault := contracts.FaultOf(err)
		writeJSON(w, contracts.HTTPStatus(err), errBody{Error: publicMessage(fault, err.Error()), Fault: publicFault(fault)})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *server) ssoLogout(w http.ResponseWriter, r *http.Request, _ contracts.Principal) {
	tok, ok := auth.BearerToken(r.Header.Get("Authorization"))
	if !ok {
		writeJSON(w, http.StatusUnauthorized, errBody{Error: "thiếu token", Fault: contracts.FaultPolicy})
		return
	}
	if err := s.sso.Logout(r.Context(), tok); err != nil {
		fault := contracts.FaultOf(err)
		writeJSON(w, contracts.HTTPStatus(err), errBody{Error: publicMessage(fault, err.Error()), Fault: publicFault(fault)})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"revoked": true})
}

func (s *server) ssoUserInfo(w http.ResponseWriter, r *http.Request, pr contracts.Principal) {
	profile, err := s.sso.UserInfo(r.Context(), pr)
	if err != nil {
		fault := contracts.FaultOf(err)
		writeJSON(w, contracts.HTTPStatus(err), errBody{Error: publicMessage(fault, err.Error()), Fault: publicFault(fault)})
		return
	}
	writeJSON(w, http.StatusOK, profile)
}

func decodeJSONBody(body io.Reader, limit int64, dst any) error {
	dec := json.NewDecoder(io.LimitReader(body, limit+1))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("JSON không hợp lệ: %w", err)
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return fmt.Errorf("JSON không hợp lệ: dư dữ liệu sau đối tượng")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func deadline(w http.ResponseWriter, d time.Duration) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(d))
}

func isCallerFault(fault string) bool {
	return fault == contracts.FaultInput || fault == contracts.FaultPolicy
}

func publicMessage(fault, msg string) string {
	if isCallerFault(fault) {
		return msg
	}
	return "lỗi hệ thống (chi tiết nội bộ không công bố qua API)"
}

func publicFault(fault string) string {
	class, _, _ := strings.Cut(fault, ":")
	return class
}
