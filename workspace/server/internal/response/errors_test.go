package response

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCatalogOrderAndUniqueCodes(t *testing.T) {
	seen := map[Code]bool{}
	for _, e := range catalog {
		assert.Equal(t, e.out, lookup(fmt.Errorf("wrapped: %w", e.err)), "%v is shadowed by an earlier, more general entry", e.err)
		assert.False(t, seen[e.out.code], "duplicate code %s", e.out.code)
		seen[e.out.code] = true
	}
	assert.Equal(t, internalError, lookup(errors.New("db down")))
}
