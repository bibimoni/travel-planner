package service_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

func TestCoverURLMustComeFromUpload(t *testing.T) {
	covers := service.NewCoverService(nil, "/storage", service.AvatarConfig{})
	assert.True(t, covers.Valid(""))
	assert.True(t, covers.Valid("/storage/covers/0b8f6c1e-9d2a-4f57-8a3e-2c9b7d1e4a10.jpg"))
	assert.False(t, covers.Valid("https://example.com/a.jpg"))
	assert.False(t, covers.Valid("/storage/covers/../avatars/a.jpg"))
	assert.False(t, covers.Valid("/storage/avatars/0b8f6c1e-9d2a-4f57-8a3e-2c9b7d1e4a10.jpg"))
}
