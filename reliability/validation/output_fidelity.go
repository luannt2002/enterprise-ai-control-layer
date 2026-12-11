package validation

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	mdScaffoldRe      = regexp.MustCompile(`[|*_` + "`" + `#~>\-]+`)
	critiqueTokenRe   = regexp.MustCompile(`(?i)\[\s*(supported|unsupported)\s*\]`)
	answerNumRe       = regexp.MustCompile(`\b\d+(?:[.,]\d+)*\b`)
)

type DegenerationResult struct {
	Degenerated        bool
	DistinctWordRatio  float64
	DistinctTriRatio   float64
	WordCount          int
}

func DetectDegeneration(answer string, minWords int, minWordRatio, minTriRatio float64) DegenerationResult {
	if minWords <= 0 {
		minWords = 24
	}
	if minWordRatio <= 0 {
		minWordRatio = 0.28
	}
	if minTriRatio <= 0 {
		minTriRatio = 0.45
	}
	clean := mdScaffoldRe.ReplaceAllString(answer, " ")
	words := strings.Fields(strings.ToLower(clean))
	res := DegenerationResult{WordCount: len(words)}
	if len(words) < minWords {
		return res
	}
	uniqW := make(map[string]struct{}, len(words))
	for _, w := range words {
		uniqW[w] = struct{}{}
	}
	res.DistinctWordRatio = float64(len(uniqW)) / float64(len(words))
	triTotal := len(words) - 2
	if triTotal > 0 {
		uniqTri := make(map[string]struct{}, triTotal)
		for i := 0; i < triTotal; i++ {
			uniqTri[words[i]+" "+words[i+1]+" "+words[i+2]] = struct{}{}
		}
		res.DistinctTriRatio = float64(len(uniqTri)) / float64(triTotal)
	}
	res.Degenerated = res.DistinctWordRatio < minWordRatio || res.DistinctTriRatio < minTriRatio
	return res
}

type CritiqueResult struct {
	Cleaned          string
	SupportedCount   int
	UnsupportedCount int
	UnsupportedRatio float64
}

func ParseCritiqueTokens(text string) CritiqueResult {
	var res CritiqueResult
	matches := critiqueTokenRe.FindAllStringSubmatch(text, -1)
	for _, m := range matches {
		if strings.EqualFold(m[1], "supported") {
			res.SupportedCount++
		} else {
			res.UnsupportedCount++
		}
	}
	total := res.SupportedCount + res.UnsupportedCount
	if total > 0 {
		res.UnsupportedRatio = float64(res.UnsupportedCount) / float64(total)
	}
	res.Cleaned = strings.TrimSpace(critiqueTokenRe.ReplaceAllString(text, ""))
	return res
}

func ShouldRefuseCritique(res CritiqueResult, maxUnsupportedRatio float64) bool {
	if maxUnsupportedRatio <= 0 {
		maxUnsupportedRatio = 0.5
	}
	return res.UnsupportedCount > 0 && res.UnsupportedRatio >= maxUnsupportedRatio
}

type CrossRowMismatch struct {
	Line   string
	Number string
}

func DetectCrossRowMisattribution(answer string, contextRows []string) []CrossRowMismatch {
	if answer == "" || len(contextRows) < 2 {
		return nil
	}
	rowTokens := make([]map[string]struct{}, len(contextRows))
	tokenDocFreq := make(map[string]int)
	for i, row := range contextRows {
		toks := rowWordSet(row)
		rowTokens[i] = toks
		for t := range toks {
			tokenDocFreq[t]++
		}
	}
	discriminative := make(map[string]struct{})
	for t, df := range tokenDocFreq {
		if df > 0 && df < len(contextRows) && len([]rune(t)) >= 3 && hasAnyLetter(t) {
			discriminative[t] = struct{}{}
		}
	}
	if len(discriminative) == 0 {
		return nil
	}

	var mismatches []CrossRowMismatch
	for _, line := range strings.Split(answer, "\n") {
		lineTrim := strings.TrimSpace(line)
		if lineTrim == "" {
			continue
		}
		lineToks := rowWordSet(lineTrim)
		var lineDisc []string
		for t := range lineToks {
			if _, ok := discriminative[t]; ok {
				lineDisc = append(lineDisc, t)
			}
		}
		if len(lineDisc) == 0 {
			continue
		}
		for _, num := range answerNumRe.FindAllString(lineTrim, -1) {
			if len(num) < 2 {
				continue
			}
			var rowsWithNum []int
			for i, row := range contextRows {
				if strings.Contains(row, num) {
					rowsWithNum = append(rowsWithNum, i)
				}
			}
			if len(rowsWithNum) == 0 {
				continue
			}
			matchedEntity := false
			for _, idx := range rowsWithNum {
				for _, dt := range lineDisc {
					if _, ok := rowTokens[idx][dt]; ok {
						matchedEntity = true
						break
					}
				}
				if matchedEntity {
					break
				}
			}
			if !matchedEntity {
				mismatches = append(mismatches, CrossRowMismatch{Line: lineTrim, Number: num})
			}
		}
	}
	return mismatches
}

func rowWordSet(s string) map[string]struct{} {
	out := make(map[string]struct{})
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if w != "" {
			out[w] = struct{}{}
		}
	}
	return out
}

func hasAnyLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}
