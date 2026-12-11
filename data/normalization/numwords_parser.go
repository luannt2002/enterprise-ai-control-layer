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
	implied := big.NewInt(1)
	lastUnit := big.NewInt(1)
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
		if w.kind == vwTenOrTens {
			w.kind = vwTen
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
			implied = big.NewInt(1)
			if prev == vwHundred || prev == vwScale {
				implied = new(big.Int).Quo(lastUnit, big.NewInt(10))
			}
			lastUnit = big.NewInt(1)
		case vwTen:
			if pending >= 0 {
				stop = true
				break
			}
			group += 10
			lastUnit = big.NewInt(10)
			hasScale = true
			core = true
		case vwTens:
			if pending < 0 {
				stop = true
				break
			}
			group += pending * 10
			pending = -1
			lastUnit = big.NewInt(10)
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
			lastUnit = big.NewInt(100)
			hasScale = true
		case vwScale:
			g := group
			if pending >= 0 {
				g += pending
			}
			if g == 0 && (total.Sign() == 0 || w.value <= scale) {
				g = 1
			}
			wv := big.NewInt(w.value)
			switch {
			case w.value > scale:
				total.Mul(total.Add(total, new(big.Rat).SetInt64(g)), new(big.Rat).SetInt(wv))
				if prev == vwScale {
					lastUnit = new(big.Int).Mul(lastUnit, wv)
				} else {
					lastUnit = new(big.Int).Set(wv)
				}
				scale = w.value
			default:
				prod := new(big.Int).Mul(big.NewInt(g), wv)
				total.Add(total, new(big.Rat).SetInt(prod))
				lastUnit = new(big.Int).Set(wv)
			}
			group, pending = 0, -1
			hasScale = true
		case vwFiller:

			filler = true
		case vwHalf:
			switch {
			case lastUnit.Cmp(big.NewInt(1000)) >= 0:
				half := new(big.Int).Quo(lastUnit, big.NewInt(2))
				total.Add(total, new(big.Rat).SetInt(half))
			case lastUnit.Cmp(big.NewInt(100)) == 0 || lastUnit.Cmp(big.NewInt(10)) == 0:
				group += lastUnit.Int64() / 2
			case pending >= 0 && implied.Cmp(big.NewInt(1)) > 0:
				part := new(big.Int).Mul(big.NewInt(pending), implied)
				part.Add(part, new(big.Int).Quo(implied, big.NewInt(2)))
				total.Add(total, new(big.Rat).SetInt(part))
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
		part := new(big.Int).Mul(big.NewInt(pending), implied)
		total.Add(total, new(big.Rat).SetInt(part))
		colloquial = colloquial || implied.Cmp(big.NewInt(1)) > 0
	}
	if toks[last].kind == tokWord {
		if w, _ := lookupNumberWord(toks[last].text); w.kind == vwFiller {
			colloquial = true
		}
	}
	total.Add(total, new(big.Rat).SetInt64(group))
	return total, last + 1, hasScale, true, colloquial, core, !core && !filler && (prev == vwScale || prev == vwHundred)
}
