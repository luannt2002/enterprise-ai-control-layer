package rag

import (
	"context"
	"fmt"
	"strings"
)

const defaultMaxBatchBytes = 8 << 20

type DocumentSplitter func(ctx context.Context, filename string, data []byte, maxBatchBytes int) ([][]byte, error)

type BatchLayoutParser struct {
	Inner         LayoutParser
	MaxBatchBytes int
	Splitter      DocumentSplitter
	OnProgress    func(doneBatches, totalBatches int)
}

func (b *BatchLayoutParser) ParseLayout(ctx context.Context, filename string, data []byte) (string, error) {
	if b == nil || b.Inner == nil {
		return "", fmt.Errorf("batch_layout_parser: inner parser is required")
	}
	if len(data) == 0 {
		return "", fmt.Errorf("batch_layout_parser: empty input")
	}
	limit := b.MaxBatchBytes
	if limit <= 0 {
		limit = defaultMaxBatchBytes
	}
	if len(data) <= limit {
		out, err := b.Inner.ParseLayout(ctx, filename, data)
		if err == nil && b.OnProgress != nil {
			b.OnProgress(1, 1)
		}
		return out, err
	}
	if b.Splitter == nil {
		return "", fmt.Errorf("batch_layout_parser: input %d bytes exceeds batch limit %d bytes without splitter", len(data), limit)
	}
	batches, err := b.Splitter(ctx, filename, data, limit)
	if err != nil {
		return "", fmt.Errorf("batch_layout_parser: split failed: %w", err)
	}
	if len(batches) == 0 {
		return "", fmt.Errorf("batch_layout_parser: splitter returned zero batches")
	}
	parts := make([]string, 0, len(batches))
	for i, chunk := range batches {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if len(chunk) > limit {
			return "", fmt.Errorf("batch_layout_parser: batch %d size %d exceeds limit %d", i+1, len(chunk), limit)
		}
		partName := fmt.Sprintf("%s.part%d", filename, i+1)
		md, err := b.Inner.ParseLayout(ctx, partName, chunk)
		if err != nil {
			return "", fmt.Errorf("batch_layout_parser: batch %d/%d failed: %w", i+1, len(batches), err)
		}
		if trimmed := strings.TrimSpace(md); trimmed != "" {
			parts = append(parts, trimmed)
		}
		if b.OnProgress != nil {
			b.OnProgress(i+1, len(batches))
		}
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("batch_layout_parser: all %d batches produced empty output", len(batches))
	}
	return strings.Join(parts, "\n\n"), nil
}
