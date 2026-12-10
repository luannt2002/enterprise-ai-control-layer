package main

import (
	"archive/zip"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"path"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

func xlsxText(zr *zip.Reader) (string, error) {
	var shared []string
	if f := zipPart(zr, "xl/sharedStrings.xml"); f != nil {
		err := walkXML(f, func(d *xml.Decoder, t xml.StartElement) error {
			if t.Name.Local != "si" {
				return nil
			}
			var si struct {
				T []string `xml:"t"`
				R []struct {
					T string `xml:"t"`
				} `xml:"r"`
			}
			if err := d.DecodeElement(&si, &t); err != nil {
				return err
			}
			s := strings.Join(si.T, "")
			for _, r := range si.R {
				s += r.T
			}
			shared = append(shared, s)
			return nil
		})
		if err != nil {
			return "", err
		}
	}
	var sheets []*zip.File
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, "xl/worksheets/") && strings.HasSuffix(f.Name, ".xml") {
			sheets = append(sheets, f)
		}
	}
	sort.Slice(sheets, func(i, j int) bool { return sheets[i].Name < sheets[j].Name })
	var sb strings.Builder
	for _, f := range sheets {
		fmt.Fprintf(&sb, "[Trang %s]\n", strings.TrimSuffix(path.Base(f.Name), ".xml"))
		first := true
		err := walkXML(f, func(d *xml.Decoder, t xml.StartElement) error {
			switch t.Name.Local {
			case "row":
				if !first {
					sb.WriteByte('\n')
				}
				first = false
			case "c":
				var c struct {
					T  string `xml:"t,attr"`
					V  string `xml:"v"`
					Is struct {
						T string `xml:"t"`
					} `xml:"is"`
				}
				if err := d.DecodeElement(&c, &t); err != nil {
					return err
				}
				v := c.V
				switch c.T {
				case "s":
					var i int
					if _, err := fmt.Sscan(c.V, &i); err == nil && i >= 0 && i < len(shared) {
						v = shared[i]
					}
				case "inlineStr":
					v = c.Is.T
				}
				sb.WriteString(v)
				sb.WriteByte('\t')
			}
			return nil
		})
		if err != nil {
			return "", err
		}
		sb.WriteString("\n\n")
	}
	return sb.String(), nil
}

func walkXML(f *zip.File, fn func(*xml.Decoder, xml.StartElement) error) error {
	rc, err := openPart(f)
	if err != nil {
		return err
	}
	defer rc.Close()
	d := xml.NewDecoder(rc)
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%s hỏng: %v", f.Name, err)
		}
		if t, ok := tok.(xml.StartElement); ok {
			if err := fn(d, t); err != nil {
				return err
			}
		}
	}
}

func (in inbound) fileAttachments() []attachment {
	var out []attachment
	for _, a := range in.Attachments {
		at, _ := time.Parse(time.RFC3339, a.SentAt)
		d := in.SentAt.Sub(at)
		if a.Kind == "file" && (a.Relation != "recent" || !in.SentAt.IsZero() && d >= 0 && d <= fileRecentWindow) {
			out = append(out, a)
		}
	}
	slices.SortStableFunc(out, func(x, y attachment) int {
		tx, _ := time.Parse(time.RFC3339, x.SentAt)
		ty, _ := time.Parse(time.RFC3339, y.SentAt)
		return tx.Compare(ty)
	})
	return out
}

func truncateRunes(s string, n int) (string, bool) {
	if utf8.RuneCountInString(s) <= n {
		return s, false
	}
	r := []rune(s)
	return string(r[:n]), true
}

func fileImageURIs(uris []string, imgs [][]byte, maxBytes int64) ([]string, error) {
	var px, n int64
	for _, u := range uris {
		n += int64(len(u)) * 3 / 4
	}
	for i, b := range imgs {
		mt := http.DetectContentType(b)
		w, h, err := imageSize(b, mt)
		if err != nil || w <= 0 || h <= 0 {
			return nil, fmt.Errorf("ảnh %d trong tệp hỏng", i+1)
		}
		if px += int64(w) * int64(h); px > maxImagePixels {
			return nil, fmt.Errorf("ảnh trong tệp quá %d điểm ảnh cộng lại", maxImagePixels)
		}
		if n += int64(len(b)); n > maxBytes {
			return nil, fmt.Errorf("ảnh trong tệp quá %d byte cộng lại", maxBytes)
		}
		uris = append(uris, "data:"+mt+";base64,"+base64.StdEncoding.EncodeToString(b))
	}
	return uris, nil
}
