package service

import (
	"context"
	"strings"
)

// EmbeddingQueue is ticket 08's post-commit text-processing seam.
type EmbeddingQueue interface {
	EnqueuePreference(ctx context.Context, userID string) error
	EnqueueRequirement(ctx context.Context, userID, tripID string) error
}

type noopEmbeddingQueue struct{}

func (noopEmbeddingQueue) EnqueuePreference(context.Context, string) error          { return nil }
func (noopEmbeddingQueue) EnqueueRequirement(context.Context, string, string) error { return nil }

// NoopEmbeddingQueue keeps declaration saves independent until ticket 08 supplies Redis.
func NoopEmbeddingQueue() EmbeddingQueue { return noopEmbeddingQueue{} }

// cleanWords trims and de-duplicates free-form keyword lists while keeping their order.
func cleanWords(words []string) []string {
	cleaned := make([]string, 0, len(words))
	seen := map[string]bool{}
	for _, word := range words {
		word = strings.TrimSpace(word)
		if word != "" && !seen[word] {
			seen[word] = true
			cleaned = append(cleaned, word)
		}
	}
	return cleaned
}
