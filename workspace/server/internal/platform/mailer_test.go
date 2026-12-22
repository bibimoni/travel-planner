package platform_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bibimoni/travel-planner/workspace/server/internal/platform"
	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

func TestMemoryMailer(t *testing.T) {
	mailer := platform.NewMemoryMailer()
	message := service.EmailMessage{To: "khach@example.com", Subject: "Mã xác minh", Body: "012345"}
	require.NoError(t, mailer.Send(context.Background(), message))

	messages := mailer.Messages()
	assert.Equal(t, []service.EmailMessage{message}, messages)
	messages[0].Body = "changed"
	assert.Equal(t, "012345", mailer.Messages()[0].Body, "callers cannot mutate captured mail")
}
