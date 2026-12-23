package memory

import (
	"errors"
	"sync"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func TestSettingsStartWithDefaultsAndKeepNewOptions(t *testing.T) {
	store := openTestStore(t)
	if settings, err := store.Settings(t.Context()); err != nil || settings != domain.DefaultSettings() {
		t.Fatalf("got %+v, %v", settings, err)
	}
	// Saved by an older version that only knew one option.
	if _, err := store.db.Exec(`INSERT INTO settings VALUES (1, '{"max_steps": 20}')`); err != nil {
		t.Fatal(err)
	}
	settings, err := store.Settings(t.Context())
	if err != nil || settings.MaxSteps != 20 || settings.ToolOutputLimit != domain.DefaultSettings().ToolOutputLimit {
		t.Fatalf("got %+v, %v", settings, err)
	}
}

func TestSettingsChangesDoNotUndoEachOther(t *testing.T) {
	store := openTestStore(t)
	var group sync.WaitGroup
	for range 20 {
		group.Go(func() {
			_, err := store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
				settings.MaxSteps++
				return nil
			})
			if err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	refusal := errors.New("não")
	if _, err := store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
		settings.MaxSteps = 1
		return refusal
	}); !errors.Is(err, refusal) {
		t.Fatalf("got %v", err)
	}
	if settings, _ := store.Settings(t.Context()); settings.MaxSteps != domain.DefaultMaxSteps+20 {
		t.Fatalf("got %d", settings.MaxSteps)
	}
}
