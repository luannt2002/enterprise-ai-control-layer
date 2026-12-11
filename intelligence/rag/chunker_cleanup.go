package rag

import (
	"strings"
	"unicode/utf8"
)

func coalesceTinyParagraphs(in []item) []item {
	if len(in) <= 10 {
		return in
	}
	out := make([]item, 0, len(in))
	for i := 0; i < len(in); i++ {
		cur := in[i]
		if cur.table || cur.tail != "" || utf8.RuneCountInString(cur.text) >= 35 {
			out = append(out, cur)
			continue
		}
		if i+1 < len(in) && !in[i+1].table && in[i+1].path == cur.path &&
			utf8.RuneCountInString(cur.text)+1+utf8.RuneCountInString(in[i+1].text) <= maxGroup {
			in[i+1].text = cur.text + "\n" + in[i+1].text
			in[i+1].seq = cur.seq
			continue
		}
		if len(out) > 0 && !out[len(out)-1].table && out[len(out)-1].path == cur.path &&
			utf8.RuneCountInString(out[len(out)-1].text)+1+utf8.RuneCountInString(cur.text) <= maxGroup {
			out[len(out)-1].text += "\n" + cur.text
			continue
		}
		out = append(out, cur)
	}
	return out
}

func isDecorativeRule(line string) bool {
	if utf8.RuneCountInString(line) < 3 {
		return false
	}
	for _, r := range line {
		if !strings.ContainsRune("_-=*─━—–.… ", r) {
			return false
		}
	}
	return strings.TrimSpace(line) != ""
}

func isOrphanHeading(it item) bool {
	if it.table || it.tail != "" || strings.Contains(it.text, "\n") {
		return false
	}
	t := strings.TrimSpace(it.text)
	if strings.HasPrefix(t, "|") {
		return false
	}
	n := utf8.RuneCountInString(t)
	if n == 0 || n >= 45 {
		return false
	}
	last, _ := utf8.DecodeLastRuneInString(t)
	return !strings.ContainsRune(".?!;:", last)
}

func mergeOrphanHeadings(in []item) []item {
	if len(in) < 2 {
		return in
	}
	out := make([]item, 0, len(in))
	for i := 0; i < len(in); i++ {
		if !isOrphanHeading(in[i]) {
			out = append(out, in[i])
			continue
		}
		j := i
		var prefix strings.Builder
		prefix.WriteString(in[i].text)
		for j+1 < len(in) && isOrphanHeading(in[j+1]) && in[j+1].path == in[i].path &&
			utf8.RuneCountInString(prefix.String())+1+utf8.RuneCountInString(in[j+1].text) <= maxGroup {
			j++
			prefix.WriteByte('\n')
			prefix.WriteString(in[j].text)
		}
		if j+1 < len(in) && !in[j+1].table && in[j+1].path == in[i].path &&
			utf8.RuneCountInString(prefix.String())+1+utf8.RuneCountInString(in[j+1].text) <= maxGroup {
			merged := in[j+1]
			merged.seq = in[i].seq
			merged.text = prefix.String() + "\n" + merged.text
			out = append(out, merged)
			i = j + 1
			continue
		}
		if len(in) > 10 && j > i {
			coalesced := in[i]
			coalesced.text = prefix.String()
			out = append(out, coalesced)
			i = j
			continue
		}
		if len(in) > 10 && len(out) > 0 && !out[len(out)-1].table && out[len(out)-1].path == in[i].path &&
			utf8.RuneCountInString(in[i].text) < 35 &&
			utf8.RuneCountInString(out[len(out)-1].text)+1+utf8.RuneCountInString(in[i].text) <= maxGroup {
			out[len(out)-1].text += "\n" + in[i].text
			continue
		}
		for k := i; k <= j; k++ {
			out = append(out, in[k])
		}
		i = j
	}
	return out
}
