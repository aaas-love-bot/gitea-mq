package forge

import (
	"slices"
	"testing"

	"github.com/Mic92/gitea-mq/internal/store/pg"
)

// A finished check can end the entry and close the pending mirrors; pending
// checks of the same snapshot must therefore be mirrored before it.
func TestPendingFirst(t *testing.T) {
	checks := map[string]Check{
		"a lint":  {State: pg.CheckStateFailure},
		"b build": {State: pg.CheckStatePending},
		"c test":  {State: pg.CheckStateSuccess},
		"d trivy": {State: pg.CheckStatePending},
		"e unit":  {State: pg.CheckStateError},
	}
	for range 50 { // map order is random; the result must not be
		got := PendingFirst(checks)
		want := []string{"b build", "d trivy", "a lint", "c test", "e unit"}
		if !slices.Equal(got, want) {
			t.Fatalf("PendingFirst = %v, want %v", got, want)
		}
	}
}
