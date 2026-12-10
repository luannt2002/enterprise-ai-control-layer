package reports

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"
)

func NormalizeText(s string) string {
	return strings.Join(strings.Fields(norm.NFC.String(s)), " ")
}

func hexSum(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {

		h.Write([]byte(strconv.Itoa(len(p))))
		h.Write([]byte{':'})
		h.Write([]byte(p))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func contentHashOf(raw string) string {
	sum := sha256.Sum256([]byte(NormalizeText(raw)))
	return hex.EncodeToString(sum[:])
}

func fingerprintOf(tenant string, it Item) string {
	text := NormalizeText(it.Raw)
	if !it.SentAt.IsZero() {
		return hexSum("tr2a", tenant, it.Channel, it.SenderID, it.SentAt.UTC().Truncate(time.Second).Format(time.RFC3339), text)
	}
	return hexSum("tr2b", tenant, it.SourceType, it.OccurredOn, it.SourceSeq, text)
}

func MakeUnitKey(origin, sourceID string, line int) string {
	if sourceID != "" {
		return origin + "#" + sourceID
	}
	return origin + "#L" + strconv.Itoa(line)
}
