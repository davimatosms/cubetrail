package apps

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func TestCatalogCanBeConnected(t *testing.T) {
	names := map[string]bool{}
	for _, app := range Catalog() {
		connection, err := domain.NewConnection(app.Name, app.URL, false, time.Now())
		if err != nil || connection.URL != app.URL {
			t.Errorf("%s: %q, %v", app.Name, connection.URL, err)
		}
		if names[connection.Slug] || len(app.Access) == 0 || !strings.HasPrefix(app.Docs, "https://") {
			t.Errorf("incomplete or repeated: %+v", app)
		}
		if slices.Contains(app.Access, AccessOwnClient) && app.Note == "" {
			t.Errorf("%s does not say how to create the client", app.Name)
		}
		names[connection.Slug] = true
	}
}

func TestLoginAsksOnlyForTheScopesOfTheCatalog(t *testing.T) {
	everything := []string{"https://mail.google.com/"}
	if got := loginScopes("https://gmailmcp.googleapis.com/mcp/v1", everything); slices.Contains(got, everything[0]) || len(got) == 0 {
		t.Errorf("got %v", got)
	}
	if got := loginScopes("https://exemplo.com/mcp", everything); !slices.Equal(got, everything) {
		t.Errorf("got %v", got)
	}
}
