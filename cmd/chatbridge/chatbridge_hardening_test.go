package main

import (
	"archive/zip"
	"bytes"
	"net/url"
	"testing"
)

func TestChatBridgeHardeningURLUserinfoAndDocxImageCap(t *testing.T) {
	ff := newFileFetcher([]string{"files.example.com"}, 1<<20)
	u, err := url.Parse("https://user:secret@files.example.com/report.pdf")
	if err != nil {
		t.Fatalf("url.Parse: %v", err)
	}
	if err := ff.urlOK(u); err == nil {
		t.Fatal("fileFetcher.urlOK must reject URL with embedded userinfo")
	}

	okURL, _ := url.Parse("https://files.example.com/report.pdf")
	if err := ff.urlOK(okURL); err != nil {
		t.Fatalf("valid https URL should pass urlOK, got %v", err)
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	rels, err := zw.Create("word/_rels/document.xml.rels")
	if err != nil {
		t.Fatalf("create rels: %v", err)
	}
	_, _ = rels.Write([]byte(`<Relationships><Relationship Id="rId1" Target="media/img1.png"/><Relationship Id="rId2" Target="media/img2.png"/></Relationships>`))
	for i := 0; i < 2; i++ {
		w, err := zw.Create("word/media/img" + string(rune('1'+i)) + ".png")
		if err != nil {
			t.Fatalf("zip create: %v", err)
		}
		pngBytes := append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{0x00}, 64)...)
		if _, err := w.Write(pngBytes); err != nil {
			t.Fatalf("zip write: %v", err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("zip.NewReader: %v", err)
	}
	text, imgs, err := docxImages(zr, "\x00rId1\x00 \x00rId2\x00")
	if err != nil || len(imgs) != 2 || text != "[ẢNH 1] [ẢNH 2]" {
		t.Fatalf("unexpected docxImages result: text=%q imgs=%d err=%v", text, len(imgs), err)
	}
}
