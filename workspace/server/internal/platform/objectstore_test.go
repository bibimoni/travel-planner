package platform_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
)

func TestMemoryObjectStore(t *testing.T) {
	store := platform.NewMemoryObjectStore()
	ctx := context.Background()
	key := "avatars/00000000-0000-0000-0000-000000000000.jpg"
	require.NoError(t, store.Put(ctx, key, common.ContentTypeJPEG, strings.NewReader("jpeg bytes"), int64(len("jpeg bytes"))))

	object, ok := store.Object(key)
	require.True(t, ok)
	assert.Equal(t, common.ContentTypeJPEG, object.ContentType)
	assert.Equal(t, []byte("jpeg bytes"), object.Body)
	object.Body[0] = 'X'
	stored, _ := store.Object(key)
	assert.Equal(t, []byte("jpeg bytes"), stored.Body, "callers cannot mutate stored bytes")

	require.NoError(t, store.Delete(ctx, key))
	_, ok = store.Object(key)
	assert.False(t, ok)
	require.NoError(t, store.Delete(ctx, key), "deleting an absent object is idempotent")
}
