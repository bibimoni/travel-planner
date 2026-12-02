package platform_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/common"
	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
)

func TestS3ObjectStoreCreatesMissingBucket(t *testing.T) {
	endpoint := os.Getenv("TEST_S3_ENDPOINT")
	if endpoint == "" {
		t.Skip("TEST_S3_ENDPOINT not set")
	}
	bucket := "t08-" + strings.ReplaceAll(uuid.NewString(), "-", "")
	store, err := platform.NewS3ObjectStore(platform.S3Config{
		Endpoint: endpoint, AccessKey: os.Getenv("TEST_S3_ACCESS_KEY"), SecretKey: os.Getenv("TEST_S3_SECRET_KEY"),
		Bucket: bucket, StartupTimeout: 10 * time.Second, RetryInterval: 50 * time.Millisecond,
	})
	require.NoError(t, err)
	key := "avatars/" + uuid.NewString() + ".jpg"
	body := "avatar bytes"
	require.NoError(t, store.Put(context.Background(), key, common.ContentTypeJPEG, strings.NewReader(body), int64(len(body))))
	require.NoError(t, store.Delete(context.Background(), key))
}
