package memory

import (
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func TestAgentTemplatesAreReadyToUse(t *testing.T) {
	templates, err := AgentTemplates()
	if err != nil || len(templates) != 8 {
		t.Fatalf("got %d templates, %v", len(templates), err)
	}
	for _, template := range templates {
		if template.Instructions == "" || template.Role == "" || template.Group == "" {
			t.Errorf("%s is incomplete", template.ID)
		}
		if _, err := domain.NewAgent(domain.Agent{Name: template.Name, Role: template.Role, Color: template.Color, Accessory: template.Accessory}, time.Now()); err != nil {
			t.Errorf("%s can't become an agent: %v", template.ID, err)
		}
	}
}

func TestInitialTeamOnlyLeavesWhoNeverUsedIt(t *testing.T) {
	count := func(store *Store) int {
		t.Helper()
		if err := store.RemoveUnusedInitialTeam(t.Context()); err != nil {
			t.Fatal(err)
		}
		agents, err := store.Agents(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return len(agents)
	}
	if got := count(openTestStore(t)); got != 0 {
		t.Errorf("a new user has %d agents", got)
	}

	welcomed := openTestStore(t)
	if _, err := welcomed.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
		settings.OnboardingDone = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if got := count(welcomed); got != 4 {
		t.Errorf("who finished the welcome has %d agents", got)
	}

	talking := openTestStore(t)
	thread, err := domain.NewThread("coder", "Oi", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := talking.CreateThread(t.Context(), thread); err != nil {
		t.Fatal(err)
	}
	if got := count(talking); got != 4 {
		t.Errorf("who has a conversation has %d agents", got)
	}
}
