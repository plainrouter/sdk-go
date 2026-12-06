//go:build live

package plainrouter

import (
	"context"
	"os"
	"testing"
)

// TestLiveAuthenticatedRead lists events with PLAINROUTER_SMOKE_SECRET and
// skips when the secret is absent. Run it with -tags live.
func TestLiveAuthenticatedRead(t *testing.T) {
	secret := os.Getenv("PLAINROUTER_SMOKE_SECRET")
	if secret == "" {
		t.Skip("PLAINROUTER_SMOKE_SECRET is not set; no live request was made")
	}
	options := []Option{}
	if baseURL := os.Getenv("PLAINROUTER_BASE_URL"); baseURL != "" {
		options = append(options, WithBaseURL(baseURL))
	}

	if _, _, err := New(secret, options...).Operations.ListEvents(context.Background()).PerPage(5).Execute(); err != nil {
		t.Fatal(err)
	}
}
