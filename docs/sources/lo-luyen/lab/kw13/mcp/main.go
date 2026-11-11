// Server MCP thô bằng Go (chỉ thư viện chuẩn) qua stdio: mỗi dòng vào là một yêu cầu JSON-RPC 2.0, mỗi dòng ra là một phản hồi.
// Theo trang kiến trúc MCP bản 2026-07-28 (mở 06/11/2026): không trạng thái, mỗi yêu cầu mang _meta có phiên bản giao thức;
// server/discover, tools/list, tools/call. Log ra stderr (logging qua giao thức đã deprecated ở bản này).
// Ranh giới an ninh nằm ở SERVER: tenant gắn phía server, tham số không được mang tenant (keyword 07).
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

const phienBan = "2026-07-28"

type yeuCau struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type loiRPC struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// so: sổ dầu theo tenant (giả lập). Người gọi chỉ thấy sổ của tenant server được cấu hình.
var so = map[string]map[string]string{
	"cong-ty-a": {"03/nay": "1240", "03/truoc": "1100"},
	"cong-ty-b": {"11/nay": "900"},
}

func tenantServer() string {
	if t := os.Getenv("LO_MCP_TENANT"); t != "" {
		return t
	}
	return "cong-ty-a"
}

var cong = map[string]any{
	"name": "doc_so_dau", "title": "Đọc số dầu",
	"description": "Đọc số lít dầu một máy đã đổ trong một tuần, của tenant đang dùng server này.",
	"inputSchema": map[string]any{"type": "object", "required": []string{"may", "tuan"},
		"properties": map[string]any{"may": map[string]any{"type": "string"}, "tuan": map[string]any{"type": "string", "enum": []string{"nay", "truoc"}}}},
}

var reMot = regexp.MustCompile(`^\d$`)

func xuLy(y yeuCau) (any, *loiRPC) {
	var p struct {
		Meta      map[string]any             `json:"_meta"`
		Name      string                     `json:"name"`
		Arguments map[string]json.RawMessage `json:"arguments"`
	}
	if len(y.Params) > 0 {
		if err := json.Unmarshal(y.Params, &p); err != nil { // lỗi đọc params phải báo đúng loại, không đổ sang lỗi phiên bản
			return nil, &loiRPC{-32602, "Invalid params: " + err.Error()}
		}
	}
	if v, _ := p.Meta["io.modelcontextprotocol/protocolVersion"].(string); v != phienBan {
		return nil, &loiRPC{-32602, fmt.Sprintf("UnsupportedProtocolVersionError: nhận %q, hỗ trợ [%q]", v, phienBan)}
	}
	switch y.Method {
	case "server/discover":
		return map[string]any{"resultType": "complete", "supportedVersions": []string{phienBan},
			"capabilities": map[string]any{"tools": map[string]any{}},
			"_meta":        map[string]any{"io.modelcontextprotocol/serverInfo": map[string]string{"name": "lo-dau", "version": "0.1.0"}}}, nil
	case "tools/list":
		return map[string]any{"resultType": "complete", "tools": []any{cong}}, nil
	case "tools/call":
		if p.Name != "doc_so_dau" {
			return nil, &loiRPC{-32602, "tool không có: " + p.Name}
		}
		ten := make([]string, 0, len(p.Arguments))
		for k := range p.Arguments {
			if strings.EqualFold(k, "tenant") { // xét trước mọi khoá lạ: thông báo luôn nói rõ là tenant; không phân biệt hoa thường
				return nil, &loiRPC{-32602, "tham số không được mang tenant: tenant gắn phía server"}
			}
			ten = append(ten, k)
		}
		sort.Strings(ten)
		for _, k := range ten { // lược đồ đóng: chỉ may, tuan
			if k != "may" && k != "tuan" {
				return nil, &loiRPC{-32602, "tham số lạ: " + k}
			}
		}
		var may, tuan string
		if json.Unmarshal(p.Arguments["may"], &may) != nil || json.Unmarshal(p.Arguments["tuan"], &tuan) != nil {
			return nil, &loiRPC{-32602, "may và tuan phải là chuỗi"}
		}
		if reMot.MatchString(may) {
			return nil, &loiRPC{-32602, fmt.Sprintf("MƠ HỒ: máy %q có thể là \"0%s\", không tự thêm số 0", may, may)}
		}
		v, ok := so[tenantServer()][may+"/"+tuan]
		if !ok {
			return nil, &loiRPC{-32602, fmt.Sprintf("không có số cho máy %q tuần %q", may, tuan)}
		}
		return map[string]any{"resultType": "complete", "content": []any{map[string]string{"type": "text", "text": v + " lít"}}}, nil
	}
	return nil, &loiRPC{-32601, "Method not found: " + y.Method}
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	out := json.NewEncoder(os.Stdout)
	for sc.Scan() {
		var y yeuCau
		if err := json.Unmarshal(sc.Bytes(), &y); err != nil {
			_ = out.Encode(map[string]any{"jsonrpc": "2.0", "id": nil, "error": loiRPC{-32700, "Parse error"}})
			continue
		}
		fmt.Fprintf(os.Stderr, "[mcp] %s id=%v\n", y.Method, y.ID)
		kq, loi := xuLy(y)
		if loi != nil {
			_ = out.Encode(map[string]any{"jsonrpc": "2.0", "id": y.ID, "error": loi})
			continue
		}
		_ = out.Encode(map[string]any{"jsonrpc": "2.0", "id": y.ID, "result": kq})
	}
}
