package normalization

import (
	"math/big"
)

func HasNumberWord(s string) bool {
	for _, t := range tokenize(s) {
		if _, ok := lookupNumberWord(t.text); ok && t.kind == tokWord {
			return true
		}
	}
	return false
}

func parseViNumberWords(toks []token, i int) (value *big.Rat, next int, hasScale bool, ok bool) {
	value, next, hasScale, ok, _, unitOnly := readNumberPhrase(toks, i)
	return value, next, hasScale, ok && !unitOnly
}

func readViNumberWords(toks []token, i int) (value *big.Rat, next int, hasScale, ok, colloquial, core, bare bool) {
	total := new(big.Rat)
	var group int64
	pending := int64(-1)
	implied := int64(1)
	lastUnit := int64(1)
	var scale int64
	filler := false
	var prev viWord
	consumed := 0
	j := i
	last := i

	for j < len(toks) {
		t := toks[j]
		if t.kind == tokSpace {

			if j+1 < len(toks) && toks[j+1].kind == tokWord {
				if _, isNum := lookupNumberWord(toks[j+1].text); isNum {
					j++
					continue
				}
			}
			break
		}
		if t.kind != tokWord {
			break
		}
		w, isNum := lookupNumberWord(t.text)
		if !isNum || (j+2 < len(toks) && toks[j+1].kind == tokSpace && ratioWord(t.text, toks[j+2].text)) {
			break
		}
		if w.kind == vwMuoiOrTens {
			w.kind = vwMuoi
			if pending >= 0 {
				w.kind = vwTens
			}
		}
		stop := false
		switch w.kind {
		case vwDigit:
			if pending >= 0 {
				stop = true
				break
			}
			core = true
			pending = w.value
			implied = 1
			if prev == vwHundred || prev == vwScale {
				implied = lastUnit / 10
			}
			lastUnit = 1
		case vwMuoi:
			if pending >= 0 {
				stop = true
				break
			}
			group += 10
			lastUnit = 10
			hasScale = true
			core = true
		case vwTens:
			if pending < 0 {
				stop = true
				break
			}
			group += pending * 10
			pending = -1
			lastUnit = 10
			hasScale = true
		case vwHundred:
			if group > 0 {
				colloquial = true
			}
			if pending < 0 {
				pending = 1
			}
			group += pending * 100
			pending = -1
			lastUnit = 100
			hasScale = true
		case vwScale:
			g := group
			if pending >= 0 {
				g += pending
			}
			if g == 0 && (total.Sign() == 0 || w.value <= scale) {
				g = 1
			}
			switch {
			case w.value > scale:

				total.Mul(total.Add(total, new(big.Rat).SetInt64(g)), new(big.Rat).SetInt64(w.value))
				if prev == vwScale {
					lastUnit *= w.value
				} else {
					lastUnit = w.value
				}
				scale = w.value
			default:
				total.Add(total, new(big.Rat).SetInt64(g*w.value))
				lastUnit = w.value
			}
			group, pending = 0, -1
			hasScale = true
		case vwFiller:

			filler = true
		case vwHalf:
			switch {
			case lastUnit >= 1000:
				total.Add(total, new(big.Rat).SetInt64(lastUnit/2))
			case lastUnit == 100 || lastUnit == 10:
				group += lastUnit / 2
			case pending >= 0 && implied > 1:
				group += pending*implied + implied/2
				pending = -1
				colloquial = true
			case pending >= 0:
				group += pending
				pending = -1
				total.Add(total, big.NewRat(1, 2))
			default:
				stop = true
			}
			if !stop {
				hasScale = true
				core = true
				consumed++
				last = j
				j++

				goto done
			}
		}
		if stop {
			break
		}
		prev = w.kind
		consumed++
		last = j
		j++
	}
done:
	if consumed == 0 {
		return nil, i, false, false, false, false, false
	}
	if pending >= 0 {
		group += pending * implied
		colloquial = colloquial || implied > 1
	}
	if toks[last].kind == tokWord {
		if w, _ := lookupNumberWord(toks[last].text); w.kind == vwFiller {
			colloquial = true
		}
	}
	total.Add(total, new(big.Rat).SetInt64(group))
	return total, last + 1, hasScale, true, colloquial, core, !core && !filler && (prev == vwScale || prev == vwHundred)
}
