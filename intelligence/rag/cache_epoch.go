package rag

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

type CacheEpoch struct {
	PromptDigest  string
	CorpusVersion string
	ModelID       string
	ForceFresh    bool
}

func DigestPrompt(prompt string) string {
	trimmed := strings.TrimSpace(prompt)
	if trimmed == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(trimmed))
	return hex.EncodeToString(sum[:])[:16]
}

func (e CacheEpoch) Signature() string {
	return strings.TrimSpace(e.PromptDigest) + "|" + strings.TrimSpace(e.CorpusVersion) + "|" + strings.TrimSpace(e.ModelID)
}

func (e CacheEpoch) Changed(other CacheEpoch) bool {
	return e.Signature() != other.Signature()
}

type cacheEpochKey struct{}

func WithCacheEpoch(ctx context.Context, epoch CacheEpoch) context.Context {
	return context.WithValue(ctx, cacheEpochKey{}, epoch)
}

func CacheEpochFrom(ctx context.Context) (CacheEpoch, bool) {
	if ctx == nil {
		return CacheEpoch{}, false
	}
	e, ok := ctx.Value(cacheEpochKey{}).(CacheEpoch)
	return e, ok
}

func HistoryFenceDirective(prev, cur CacheEpoch) string {
	if !prev.Changed(cur) {
		return ""
	}
	return fmt.Sprintf(
		"<generation_fence prev=%q cur=%q>Configuration or knowledge base has been updated. Ignore stale values or rules from earlier assistant turns and rely strictly on freshly retrieved data for this turn.</generation_fence>",
		prev.Signature(), cur.Signature(),
	)
}
