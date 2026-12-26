package api

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"slices"
	"testing"

	"github.com/zalando/go-keyring"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func TestOnboardingGaps(t *testing.T) {
	choice := func(provider string) domain.ModelChoice { return domain.ModelChoice{Provider: provider, Model: "m"} }
	for name, test := range map[string]struct {
		settings domain.Settings
		project  bool
		ready    []string
		want     []string
	}{
		"nothing done":          {domain.Settings{}, false, nil, []string{"project", "ai"}},
		"ollama needs no model": {domain.Settings{}, true, []string{"ollama"}, []string{}},
		"claude has a default":  {domain.Settings{}, true, []string{"claude-code"}, []string{}},
		"chatgpt has a default": {domain.Settings{}, true, []string{"chatgpt"}, []string{}},
		"a key needs a model":   {domain.Settings{}, true, []string{"gemini"}, []string{"model"}},
		"chosen and ready":      {domain.Settings{ComplexModel: choice("chatgpt")}, true, []string{"chatgpt"}, []string{}},
		"chosen but signed out": {domain.Settings{ComplexModel: choice("chatgpt")}, true, []string{"ollama"}, []string{"model"}},
		"simple is signed out":  {domain.Settings{ComplexModel: choice("ollama"), SimpleModel: choice("chatgpt")}, true, []string{"ollama"}, []string{"model"}},
	} {
		if got := onboardingGaps(test.settings, test.project, test.ready); !slices.Equal(got, test.want) {
			t.Errorf("%s: got %v, want %v", name, got, test.want)
		}
	}
}

func TestOnboardingRoutes(t *testing.T) {
	server, _ := newServerWithStore(t)
	dir := t.TempDir()
	body, _ := json.Marshal(map[string]string{"dir": dir})
	if got := call(t, server, "POST", "/api/onboarding/project", string(body), 200); got["valid"] != true || got["git"] != false {
		t.Fatalf("got %v", got)
	}
	if output, err := exec.Command("git", "-C", dir, "init", "-b", "principal").CombinedOutput(); err != nil {
		t.Fatalf("%s, %v", output, err)
	}
	if got := call(t, server, "POST", "/api/onboarding/project", string(body), 200); got["git"] != true || got["branch"] != "principal" {
		t.Fatalf("got %v", got)
	}
	if got := call(t, server, "POST", "/api/onboarding/project", `{"dir":"/nao/existe"}`, 200); got["valid"] != false || got["reason"] == "" {
		t.Fatalf("got %v", got)
	}
	call(t, server, "POST", "/api/onboarding/complete", "", 409)

	if err := keyring.Set("CubeTrail", "provider/deepseek", "chave"); err != nil {
		t.Fatal(err)
	}
	call(t, server, "PATCH", "/api/settings", fmt.Sprintf(`{"project_dir":%q,"complex_model":{"provider":"deepseek","model":"m"}}`, dir), 200)
	if got := call(t, server, "GET", "/api/onboarding", "", 200); got["done"] != false || len(got["missing"].([]any)) != 0 {
		t.Fatalf("got %v", got)
	}
	if got := call(t, server, "POST", "/api/onboarding/complete", "", 200); got["onboarding_done"] != true {
		t.Fatalf("got %v", got)
	}
}
