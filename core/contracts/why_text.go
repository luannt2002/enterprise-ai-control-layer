package contracts

import (
	"fmt"
	"strings"
)

const (
	QuoteOpen  = "“"
	QuoteClose = "”"

	maxQuoteRunes = 120
)

var quoteReplacer = strings.NewReplacer(QuoteOpen, `"`, QuoteClose, `"`)

func Quote(s string) string {
	s = quoteReplacer.Replace(s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > maxQuoteRunes {
		s = string(r[:maxQuoteRunes]) + "…"
	}
	return QuoteOpen + s + QuoteClose
}

func Brief(items []string, max int, noun string) string {
	if max < 0 {
		max = 0
	}
	if len(items) <= max {
		return strings.Join(items, ", ")
	}
	return fmt.Sprintf("%s và %d %s khác", strings.Join(items[:max], ", "), len(items)-max, noun)
}
