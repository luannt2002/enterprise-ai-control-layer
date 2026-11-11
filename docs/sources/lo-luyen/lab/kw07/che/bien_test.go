package main

import (
	"strings"
	"testing"
)

// Tên khoá ghép (dấu "_" là chữ nên \b không tách) vẫn là khoá có nhãn; đáp án ghi tay, so nguyên văn.
func TestCheTenKhoaGhep(t *testing.T) {
	for in, muon := range map[string]string{
		"access_token=abc123xyz":   "access_token=" + daChe,
		"client_secret=xyz789abc":  "client_secret=" + daChe,
		"db_password=hunter2x":     "db_password=" + daChe,
		"max_tokens=200 tokenizer": "max_tokens=200 tokenizer", // "tokens", "tokenizer" không phải tên khoá
	} {
		if out := che(in); out != muon {
			t.Errorf("che(%q) = %q; muốn %q", in, out, muon)
		}
	}
}

// Khoá dán trần rất dài (64 ký tự có chữ và số) vẫn bị che kèm nhãn MƠ HỒ: "từ 24 ký tự" không có trần trên.
func TestKhoaTranRatDai(t *testing.T) {
	if out := che("khoá " + strings.Repeat("ab12", 16)); out != "khoá "+daCheMoHo {
		t.Errorf("chuỗi 64 ký tự phải che MƠ HỒ, ra %q", out)
	}
}

// Đường lộ "in lỗi kèm header, in nguyên messages" (5.2.5): khoá đi sau tên khoá và "Bearer"/"Basic", trong JSON hay map của Go,
// hay cụm mật khẩu có dấu cách trong ngoặc kép đều che trọn. Đáp án ghi tay, so nguyên văn.
func TestCheHeaderVaJSON(t *testing.T) {
	for in, muon := range map[string]string{
		"X-Auth-Token: Bearer eyJhbGciOi.eyJzdWIiOi.c2lnbmF0dXJl": "X-Auth-Token: " + daChe,
		"token: Bearer abc123xyz":                                 "token: " + daChe,
		`{"Authorization": "Basic dXNlcjpwYXNz"}`:                 `{"Authorization": "Basic ` + daChe + `"}`,
		"map[Authorization:[Basic dXNlcjpwYXNz]]":                 "map[Authorization:[Basic " + daChe + "]]",
		`password="correct horse battery staple"`:                 `password="` + daChe + `"`,
		"khoá sk_live_" + "Ab12Cd34Ef56Gh78Ij90":                  "khoá " + daCheMoHo, // "_" thuộc chuỗi dài liền
	} {
		if out := che(in); out != muon {
			t.Errorf("che(%q) = %q; muốn %q", in, out, muon)
		}
	}
}
