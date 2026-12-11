package rag

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

func NewMemoryIndex(tenant string, docs []Document) *MemoryIndex {
	ix := &MemoryIndex{
		tenant:    tenant,
		docsByID:  make(map[string][]*Document, len(docs)),
		aclSet:    make(map[*Document]map[string]struct{}, len(docs)),
		docChunks: make(map[*Document]int, len(docs)),
		docLens:   make(map[*Document]int, len(docs)),
		postings:  make(map[string][]int),
		MinScore:  2.0,
		vocab:     &lazyVocab{},
		sections:  &lazySections{},
	}
	for i := range docs {
		docCopy := docs[i]
		d := &docCopy
		if d.Tenant != tenant {
			continue
		}
		ix.docs = append(ix.docs, d)
		ix.docsByID[d.ID] = append(ix.docsByID[d.ID], d)
		acl := make(map[string]struct{}, len(d.ACL))
		for _, r := range d.ACL {
			acl[r] = struct{}{}
		}
		ix.aclSet[d] = acl

		titlePrefix := d.Title
		if s := strings.TrimSpace(d.Summary); s != "" {
			titlePrefix += " " + s
		}
		items := parseBody(d.Body)
		seenKeys := make(map[string]struct{})
		dedupText := len(items) > 10
		add := func(seq int, text, scored string, whole *wholeTable, path, label string, isTable bool) {
			terms, docLen := indexTerms(titlePrefix + " " + scored)
			pos := len(ix.chunks)
			c := chunk{doc: d, seq: seq, text: text, terms: terms, docLen: docLen, whole: whole, pos: pos, path: path, label: label, table: isTable}
			c.key = EmbedKey(embedText(&c))
			if dedupText && !isTable {
				if _, dup := seenKeys[c.key]; dup {
					return
				}
				seenKeys[c.key] = struct{}{}
			}
			ix.chunks = append(ix.chunks, c)
			ix.docChunks[d]++
			ix.docLens[d] += max(1, docLen)
			for t := range terms {
				ix.postings[t] = append(ix.postings[t], pos)
			}
		}
		tables := map[int]*wholeTable{}
		for _, it := range items {
			if it.table && it.text != "" {
				t := tables[it.hseq]
				if t == nil {
					t = &wholeTable{seq: it.hseq, text: pathLine(it.path) + it.header}
					tables[it.hseq] = t
				}
				t.text += "\n" + it.text
				t.rows++
			}
		}
		for _, it := range items {
			if t := tables[it.hseq]; it.tail != "" && t != nil {
				t.seq, t.text = it.seq, pathLine(it.path)+it.text+it.tail
			}
		}
		for _, t := range tables {
			if t.runes = utf8.RuneCountInString(t.text); t.rows > maxTableRows || t.runes > maxTableRunes {
				t.text = ""
			}
		}
		for _, it := range items {
			if !it.table && it.path == "" && it.tail == "" && len(items) > 1 && strings.EqualFold(strings.TrimSpace(it.text), strings.TrimSpace(d.Title)) {
				continue
			}

			pre := pathLine(it.path)
			switch {
			case !it.table:
				var whole *wholeTable
				if it.tail != "" {
					whole = tables[it.hseq]
				}
				add(it.seq, pre+it.text+it.tail, it.path+" "+it.text, whole, it.path, "", false)
			case it.text == "":
				add(it.seq, pre+it.header, it.path+" "+it.header, nil, it.path, "", true)
			default:

				add(it.seq, pre+it.header+"\n"+it.text, it.text, tables[it.hseq], it.path, cells(it.text)[0], true)
			}
		}
	}
	return ix
}

func pathLine(path string) string {
	if path == "" {
		return ""
	}
	return path + "\n"
}

func (ix *MemoryIndex) docHasRole(d *Document, role string) bool {
	if acl := ix.aclSet[d]; acl != nil {
		_, ok := acl[role]
		return ok
	}
	return slices.Contains(d.ACL, role)
}

func (ix *MemoryIndex) visible(d *Document, pr contracts.Principal) bool {
	if len(d.Scope) == 0 {
		for _, r := range pr.Roles {
			if ix.docHasRole(d, r) {
				return true
			}
		}
		return false
	}
	for _, r := range pr.Roles {
		if !ix.docHasRole(d, r) {
			continue
		}
		one := pr
		one.Roles = []string{r}
		if ix.InScope != nil && ix.InScope(one, d.Scope) {
			return true
		}
	}
	return false
}

func servable(d *Document, today string) bool {
	return (d.Status == "" || d.Status == StatusApproved) &&
		(d.EffectiveFrom == "" || today >= d.EffectiveFrom) && (d.EffectiveTo == "" || today < d.EffectiveTo)
}

func (ix *MemoryIndex) today() string {
	if ix.Now != nil {
		return ix.Now().Format(dateLayout)
	}

	return time.Now().Format(dateLayout)
}

func (ix *MemoryIndex) notice(id string, kind NoticeKind, pr contracts.Principal) *VersionNotice {
	n := &VersionNotice{Kind: kind, DocumentID: id}
	top := -1
	for _, d := range ix.docsByID[id] {
		if ix.visible(d, pr) {
			if d.Version > top {
				n.Title, top = d.Title, d.Version
			}
			n.Versions = append(n.Versions, VersionInfo{Version: d.Version, Status: d.Status, EffectiveFrom: d.EffectiveFrom, EffectiveTo: d.EffectiveTo, Hold: d.Hold})
		}
	}
	slices.SortFunc(n.Versions, func(a, b VersionInfo) int { return a.Version - b.Version })
	return n
}
