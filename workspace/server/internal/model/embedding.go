package model

// EmbeddingKind identifies the three text aggregates processed by the embedding job.
type EmbeddingKind string

const (
	EmbeddingPlace       EmbeddingKind = "place"
	EmbeddingPreference  EmbeddingKind = "preference"
	EmbeddingRequirement EmbeddingKind = "requirement"
)

// EmbeddingJob names one source row; the worker reads its latest text when it runs.
type EmbeddingJob struct {
	ID      string        `json:"id"`
	Kind    EmbeddingKind `json:"kind"`
	PlaceID string        `json:"place_id,omitempty"`
	UserID  string        `json:"user_id,omitempty"`
	TripID  string        `json:"trip_id,omitempty"`
}

// EmbeddingDelivery is a leased Redis entry, including its previous failed attempts.
type EmbeddingDelivery struct {
	Job      EmbeddingJob
	Attempts int
	Token    string
}
