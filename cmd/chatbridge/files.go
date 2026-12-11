package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os/exec"
	"path"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

const (
	fileFetchTimeout = 60 * time.Second
	maxFileRedirects = 3
	maxZipEntryBytes = 40 << 20
	maxFileRunes     = 60_000
	maxFileImages    = 20

	fileRecentWindow = contextWindow
)

const fileFailReply = "Em chưa đọc được tệp «%s» (%v). Anh/chị gửi lại dạng docx, xlsx hoặc pdf có chữ, hoặc dán nội dung giúp em nhé."

type fileFetcher struct {
	img    *imageFetcher
	max    int64
	client *http.Client
}

func newFileFetcher(hosts []string, max int64) *fileFetcher {
	f := &fileFetcher{img: &imageFetcher{hosts: hosts, allow: publicIP}, max: max}
	d := &net.Dialer{Timeout: 10 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		if ap, err := netip.ParseAddrPort(address); err != nil || !f.img.allow(ap.Addr()) {
			return errBlockedIP
		}
		return nil
	}}
	f.client = &http.Client{
		Transport: &http.Transport{DialContext: d.DialContext, ForceAttemptHTTP2: true, TLSHandshakeTimeout: 10 * time.Second,
			MaxResponseHeaderBytes: 64 << 10, DisableKeepAlives: true},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > maxFileRedirects {
				return errors.New("quá nhiều lần chuyển hướng")
			}
			return f.urlOK(req.URL)
		},
	}
	return f
}

func (f *fileFetcher) urlOK(u *url.URL) error {
	if u.User != nil || u.Scheme != "https" || (u.Port() != "" && u.Port() != "443") || !f.img.hostOK(u.Hostname()) {
		return errors.New("URL không phải https cổng 443 tới host trong FILE_HOSTS")
	}
	return nil
}

func (f *fileFetcher) get(ctx context.Context, raw string) ([]byte, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, errors.New("URL hỏng")
	}
	if err := f.urlOK(u); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, fileFetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, errors.New("không dựng được yêu cầu tải tệp")
	}
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, netErr(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("máy chủ tệp trả %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, f.max+1))
	if err != nil {
		return nil, fmt.Errorf("tải tệp dở: %v", err)
	}
	if int64(len(b)) > f.max {
		return nil, fmt.Errorf("tệp quá trần %d byte", f.max)
	}
	return b, nil
}

func extractText(ctx context.Context, b []byte) (string, [][]byte, error) {
	s, err := extractPlain(ctx, b)
	if err != nil || !bytes.HasPrefix(b, []byte("PK\x03\x04")) {
		return s, nil, err
	}
	zr, _ := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	return docxImages(zr, s)
}

func extractPlain(ctx context.Context, b []byte) (string, error) {
	switch {
	case bytes.HasPrefix(b, []byte("PK\x03\x04")):
		zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
		if err != nil {
			return "", fmt.Errorf("zip hỏng: %v", err)
		}
		if part := zipPart(zr, "word/document.xml"); part != nil {
			return docxText(part)
		}
		if zipPart(zr, "xl/workbook.xml") != nil {
			return xlsxText(zr)
		}
		return "", errors.New("tệp nén không phải docx / xlsx")
	case bytes.HasPrefix(b, []byte("%PDF")):
		ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "pdftotext", "-layout", "-enc", "UTF-8", "-", "-")
		cmd.Stdin = bytes.NewReader(b)
		out, err := cmd.Output()
		if err != nil {
			return "", fmt.Errorf("pdftotext: %v", err)
		}
		if strings.TrimSpace(string(out)) == "" {
			return "", errors.New("pdf không có lớp chữ (ảnh quét)")
		}
		return string(out), nil
	case utf8.Valid(b) && !bytes.ContainsRune(b, 0):
		return string(b), nil
	}
	return "", errors.New("loại tệp chưa đọc được (chỉ docx, xlsx, pdf có chữ, văn bản)")
}

func docxImages(zr *zip.Reader, s string) (string, [][]byte, error) {
	target := map[string]string{}
	if f := zipPart(zr, "word/_rels/document.xml.rels"); f != nil {
		err := walkXML(f, func(_ *xml.Decoder, t xml.StartElement) error {
			var id, tg string
			for _, a := range t.Attr {
				switch a.Name.Local {
				case "Id":
					id = a.Value
				case "Target":
					tg = a.Value
				}
			}
			if t.Name.Local == "Relationship" && id != "" {
				target[id] = path.Join("word", tg)
			}
			return nil
		})
		if err != nil {
			return "", nil, err
		}
	}
	const maxTotalDocxImageBytes = 32 << 20
	var imgs [][]byte
	totalImgBytes := 0
	parts := strings.Split(s, "\x00")
	for i := 1; i < len(parts); i += 2 {
		f := zipPart(zr, target[parts[i]])
		parts[i] = "[ẢNH: không gửi được]"
		if f == nil || len(imgs) == maxFileImages || totalImgBytes >= maxTotalDocxImageBytes {
			continue
		}
		rc, err := openPart(f)
		if err != nil {
			continue
		}
		remain := int64(maxTotalDocxImageBytes - totalImgBytes)
		b, err := io.ReadAll(io.LimitReader(rc, remain+1))
		rc.Close()
		if err == nil && int64(len(b)) <= remain && imageTypes[http.DetectContentType(b)] {
			totalImgBytes += len(b)
			imgs = append(imgs, b)
			parts[i] = fmt.Sprintf("[ẢNH %d]", len(imgs))
		}
	}
	return strings.Join(parts, ""), imgs, nil
}

func zipPart(zr *zip.Reader, name string) *zip.File {
	for _, f := range zr.File {
		if f.Name == name {
			return f
		}
	}
	return nil
}

func openPart(f *zip.File) (io.ReadCloser, error) {
	if f.UncompressedSize64 > maxZipEntryBytes {
		return nil, fmt.Errorf("%s quá %d byte khi giải nén", f.Name, maxZipEntryBytes)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	return struct {
		io.Reader
		io.Closer
	}{io.LimitReader(rc, maxZipEntryBytes), rc}, nil
}

func docxText(f *zip.File) (string, error) {
	rc, err := openPart(f)
	if err != nil {
		return "", err
	}
	defer rc.Close()
	var sb strings.Builder
	inT := false
	d := xml.NewDecoder(rc)
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return sb.String(), nil
		}
		if err != nil {
			return "", fmt.Errorf("docx hỏng: %v", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "blip":
				for _, at := range t.Attr {
					if at.Name.Local == "embed" {
						sb.WriteString("\x00" + at.Value + "\x00")
					}
				}
			case "t":
				inT = true
			case "tab":
				sb.WriteByte('\t')
			case "br":
				sb.WriteByte('\n')
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "t":
				inT = false
			case "p":
				sb.WriteByte('\n')
			case "tc":
				sb.WriteString(" | ")
			}
		case xml.CharData:
			if inT {
				sb.Write(t)
			}
		}
	}
}
