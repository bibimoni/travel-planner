package service

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

func TestDefaultDisplayName(t *testing.T) {
	overLong := strings.Repeat("á", model.DisplayNameMaxLength) + "🙂"
	for _, tc := range []struct {
		name  string
		email string
		want  string
	}{
		{name: "local part", email: "a.b@example.com", want: "a.b"},
		{name: "quoted local part contains at", email: `"a@b"@example.com`, want: `"a@b"`},
		{name: "rune safe truncation", email: overLong + "@example.com", want: strings.Repeat("á", model.DisplayNameMaxLength)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := defaultDisplayName(tc.email)
			assert.Equal(t, tc.want, got)
			assert.True(t, utf8.ValidString(got))
			assert.LessOrEqual(t, utf8.RuneCountInString(got), model.DisplayNameMaxLength)
		})
	}
}
