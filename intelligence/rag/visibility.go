package rag

import (
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
	"slices"
	"time"
	"unicode/utf8"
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

		add := func(seq int, text, scored string, whole *wholeTable, path, label string) {
			terms, docLen := indexTerms(d.Title + " " + scored)
			pos := len(ix.chunks)
			ix.chunks = append(ix.chunks, chunk{doc: d, seq: seq, text: text, terms: terms, docLen: docLen, key: EmbedKey(d.Title + ": " + text), whole: whole,
				pos: pos, path: path, label: label})
			ix.docChunks[d]++
			ix.docLens[d] += max(1, docLen)
			for t := range terms {
				ix.postings[t] = append(ix.postings[t], pos)
			}
		}
		items := parseBody(d.Body)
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

			pre := pathLine(it.path)
			switch {
			case !it.table:
				var whole *wholeTable
				if it.tail != "" {
					whole = tables[it.hseq]
				}
				add(it.seq, pre+it.text+it.tail, it.path+" "+it.text, whole, it.path, "")
			case it.text == "":
				add(it.seq, pre+it.header, it.path+" "+it.header, nil, it.path, "")
			default:

				add(it.seq, pre+it.header+"\n"+it.text, it.text, tables[it.hseq], it.path, cells(it.text)[0])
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
