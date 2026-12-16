package service

import (
	"context"
	"errors"
	"strings"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

var ErrEmbeddingQueueFull = errors.New("embedding queue is full")

// Aliases keep platform adapters dependent on the service contract rather than the model layer.
type EmbeddingJob = model.EmbeddingJob
type EmbeddingDelivery = model.EmbeddingDelivery

const (
	EmbeddingPlace       = model.EmbeddingPlace
	EmbeddingPreference  = model.EmbeddingPreference
	EmbeddingRequirement = model.EmbeddingRequirement
)

// EmbeddingQueue is the post-commit text-processing seam shared by declaration and place writes.
type EmbeddingQueue interface {
	EnqueuePlace(ctx context.Context, placeID string) error
	EnqueuePreference(ctx context.Context, userID string) error
	EnqueueRequirement(ctx context.Context, userID, tripID string) error
}

// EmbeddingJobQueue is the Redis worker side of the same bounded queue.
type EmbeddingJobQueue interface {
	EmbeddingQueue
	Dequeue(ctx context.Context, max int) ([]model.EmbeddingDelivery, error)
	Acknowledge(ctx context.Context, delivery model.EmbeddingDelivery) error
	Release(ctx context.Context, delivery model.EmbeddingDelivery, reason string) error
	Pending(ctx context.Context) (int64, error)
}

// Embedder calls the configured OpenAI-style embeddings endpoint.
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float64, error)
}

// TagInterpreter turns free text into weighted tags from the supplied whitelist.
type TagInterpreter interface {
	Interpret(ctx context.Context, text string, whitelist []string) (map[string]float64, error)
}

type noopEmbeddingQueue struct{}

func (noopEmbeddingQueue) EnqueuePlace(context.Context, string) error               { return nil }
func (noopEmbeddingQueue) EnqueuePreference(context.Context, string) error          { return nil }
func (noopEmbeddingQueue) EnqueueRequirement(context.Context, string, string) error { return nil }

// NoopEmbeddingQueue keeps isolated service tests independent of Redis.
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
