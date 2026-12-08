package platform_test

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
)

func TestRedisEventJournalOrdersConcurrentBatchesAndClosesOnce(t *testing.T) {
	client := redisClient(t)
	journal := platform.NewRedisEventJournal(client, time.Minute)
	ctx := context.Background()
	runID := uuid.NewString()
	subscription := client.Subscribe(ctx, "run:"+runID+":events")
	_, err := subscription.Receive(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { _ = subscription.Close() })
	messages := subscription.Channel()

	const batches = 8
	start := make(chan struct{})
	errors := make(chan error, batches*2)
	var wg sync.WaitGroup
	for i := range batches {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			accepted, history, err := journal.Append(ctx, runID,
				[][]byte{[]byte(fmt.Sprintf(`{"type":"TEXT_MESSAGE_CONTENT","delta":"%d"}`, i))}, false)
			if err != nil {
				errors <- err
				return
			}
			if !accepted || len(history) != 0 {
				errors <- fmt.Errorf("nonterminal batch %d was not accepted once", i)
			}
		}()
	}
	close(start)
	wg.Wait()
	for len(errors) > 0 {
		require.NoError(t, <-errors)
	}

	published := make([][]byte, 0, batches)
	for range batches {
		select {
		case message := <-messages:
			var event struct {
				Event []byte `json:"event"`
			}
			require.NoError(t, json.Unmarshal([]byte(message.Payload), &event))
			published = append(published, event.Event)
		case <-time.After(time.Second):
			t.Fatal("an accepted nonterminal batch was not published")
		}
	}

	type terminalResult struct {
		accepted bool
		history  [][]byte
	}
	results := make(chan terminalResult, batches)
	for range batches {
		wg.Add(1)
		go func() {
			defer wg.Done()
			accepted, events, err := journal.Append(ctx, runID, [][]byte{[]byte(`{"type":"RUN_FINISHED"}`)}, true)
			if err != nil {
				errors <- err
				return
			}
			results <- terminalResult{accepted: accepted, history: events}
		}()
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		require.NoError(t, err)
	}
	close(results)
	acceptedTerminals := 0
	var history [][]byte
	for result := range results {
		if result.accepted {
			acceptedTerminals++
			history = result.history
		}
	}
	assert.Equal(t, 1, acceptedTerminals, "only one concurrent terminal batch owns the answer")
	require.Len(t, history, batches+1)
	assert.Equal(t, published, history[:batches], "fanout and aggregation use the same Redis order")
	assert.JSONEq(t, `{"type":"RUN_FINISHED"}`, string(history[batches]))

	owned, _, err := journal.Close(ctx, runID)
	require.NoError(t, err)
	assert.False(t, owned, "a timeout cannot finish a run whose terminal batch already won")
}
