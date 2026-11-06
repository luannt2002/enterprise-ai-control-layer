package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func yc(method, params string) yeuCau {
	return yeuCau{JSONRPC: "2.0", ID: 1, Method: method, Params: json.RawMessage(params)}
}

const meta = `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}`

func TestPhienBanSaiBiTuChoi(t *testing.T) {
	if _, loi := xuLy(yc("tools/list", `{"_meta":{"io.modelcontextprotocol/protocolVersion":"2024-11-05"}}`)); loi == nil {
		t.Error("phiên bản không hỗ trợ mà vẫn trả kết quả")
	}
}

func TestThamSoMangTenantBiTuChoi(t *testing.T) {
	_, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau","arguments":{"may":"11","tuan":"nay","tenant":"cong-ty-b"}}`))
	if loi == nil || !strings.Contains(loi.Message, "tenant") {
		t.Errorf("tham số mang tenant phải bị từ chối, ra %v", loi)
	}
}

func TestChiThaySoCuaTenantServer(t *testing.T) {
	t.Setenv("LO_MCP_TENANT", "cong-ty-a")
	if _, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau","arguments":{"may":"11","tuan":"nay"}}`)); loi == nil {
		t.Error("server của công ty A trả được số máy 11 của công ty B")
	}
	if kq, loi := xuLy(yc("tools/call", `{`+meta+`,"name":"doc_so_dau","arguments":{"may":"03","tuan":"nay"}}`)); loi != nil || kq == nil {
		t.Errorf("số của chính tenant A phải đọc được: %v", loi)
	}
}

func TestPhuongThucLa(t *testing.T) {
	if _, loi := xuLy(yc("tools/xoa", `{`+meta+`}`)); loi == nil || loi.Code != -32601 {
		t.Errorf("phương thức lạ phải ra -32601, ra %v", loi)
	}
}
