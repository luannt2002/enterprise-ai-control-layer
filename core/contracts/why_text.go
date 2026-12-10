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

func Quote(s string) string {
	s = strings.NewReplacer(QuoteOpen, `"`, QuoteClose, `"`).Replace(s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > maxQuoteRunes {
		s = string(r[:maxQuoteRunes]) + "…"
	}
	return QuoteOpen + s + QuoteClose
}

func Brief(items []string, max int, noun string) string {
	if len(items) <= max {
		return strings.Join(items, ", ")
	}
	return fmt.Sprintf("%s và %d %s khác", strings.Join(items[:max], ", "), len(items)-max, noun)
}
