package service_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

func TestCheckPasswordUsesDummyHashForMissingUserCredentials(t *testing.T) {
	auth := service.NewAuthService(service.AuthConfig{}, nil, nil, nil)

	assert.True(t, auth.CheckPassword("", "harmotrek-dummy-password"), "an empty hash still runs the fixed dummy bcrypt comparison")
	assert.False(t, auth.CheckPassword("", "wrong-password"))
}
