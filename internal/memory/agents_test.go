package memory

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func newTestAgent(t *testing.T, name string) domain.Agent {
	t.Helper()
	agent, err := domain.NewAgent(domain.Agent{Name: name, Color: "lime", Accessory: "gradcap"}, time.Now().UTC().Truncate(time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	return agent
}

func TestInitialTeamIsValidAndNeverComesBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ade.db")
	store, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	agents, err := store.Agents(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var slugs []string
	for _, agent := range agents {
		slugs = append(slugs, agent.Slug)
		if err := agent.Validate(); err != nil {
			t.Errorf("%s: %v", agent.Slug, err)
		}
		if !reflect.DeepEqual(agent.Permissions, domain.DefaultPermissions()) {
			t.Errorf("%s permissions: %v", agent.Slug, agent.Permissions)
		}
	}
	if want := []string{"architect", "coder", "reviewer", "devops"}; !reflect.DeepEqual(slugs, want) {
		t.Fatalf("got %v, want %v", slugs, want)
	}

	if err := store.DeleteAgent(t.Context(), "devops"); err != nil {
		t.Fatal(err)
	}
	store.Close()
	store, err = Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.Agent(t.Context(), "devops"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("deleted agent came back: %v", err)
	}
}

func TestAgentRoundTripAndUpdate(t *testing.T) {
	store := openTestStore(t)
	agent := newTestAgent(t, "Pesquisador")
	if err := store.CreateAgent(t.Context(), agent); err != nil {
		t.Fatal(err)
	}
	agent.Name, agent.Provider, agent.Model = "Pesquisa", "ollama", "qwen3:8b"
	agent.Permissions[domain.ActionWriteFiles], agent.FullAccess = domain.PolicyAllow, true
	agent.Look = &domain.Look{Head: "cap", Face: "round", Neck: "tie", Outfit: "suit", Hand: "none", Tints: map[string]string{"neck": "#e5484d"}}
	if err := store.UpdateAgent(t.Context(), agent); err != nil {
		t.Fatal(err)
	}
	saved, err := store.Agent(t.Context(), agent.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(saved, agent) {
		t.Fatalf("got  %+v\nwant %+v", saved, agent)
	}
}

func TestAgentErrorsAreRecognizable(t *testing.T) {
	store := openTestStore(t)
	if err := store.CreateAgent(t.Context(), newTestAgent(t, "coder")); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("duplicate slug: %v", err)
	}
	ghost := newTestAgent(t, "Fantasma")
	if err := store.UpdateAgent(t.Context(), ghost); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("update missing: %v", err)
	}
	if err := store.DeleteAgent(t.Context(), ghost.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("delete missing: %v", err)
	}
}
