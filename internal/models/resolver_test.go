package models

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/secrets"
)

type fixedSettings domain.Settings

func (s fixedSettings) Settings(context.Context) (domain.Settings, error) {
	return domain.Settings(s), nil
}

type mapVault map[string]string

func (v mapVault) Get(name string) (string, error) {
	if secret, found := v[name]; found {
		return secret, nil
	}
	return "", secrets.ErrNotFound
}
func (v mapVault) Set(name, secret string) error { v[name] = secret; return nil }
func (v mapVault) Delete(name string) error      { delete(v, name); return nil }

const validKey = "chave-valida-de-teste"

// newCloud simulates a provider that only knows validKey.
func newCloud(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+validKey {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprintf(w, `{"error":{"message":"bad key %s"}}`, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
			return
		}
		if r.URL.Path == "/models" {
			fmt.Fprint(w, `{"data":[{"id":"b"},{"id":"a"}]}`)
			return
		}
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"oi\"},\"finish_reason\":\"stop\"}]}\n\n")
	}))
	t.Cleanup(server.Close)
	return server
}

func newTestResolver(cloudURL string, settings domain.Settings) (*Resolver, mapVault) {
	vault := mapVault{}
	resolver := NewResolver(fixedSettings(settings), vault, nil, nil, "http://127.0.0.1:0")
	resolver.keyProviders = []keyProvider{openAICompatible("openai", "OpenAI", cloudURL, true)}
	return resolver, vault
}

func TestKeyIsCheckedBeforeBeingSaved(t *testing.T) {
	resolver, vault := newTestResolver(newCloud(t).URL, domain.Settings{})
	err := resolver.SaveKey(t.Context(), "openai", "chave-errada-qualquer")
	var validation *domain.ValidationError
	if !errors.As(err, &validation) || strings.Contains(err.Error(), "chave-errada-qualquer") || len(vault) != 0 {
		t.Fatalf("err=%v vault=%v", err, vault)
	}
	if err := resolver.SaveKey(t.Context(), "openai", " "+validKey+"\n"); err != nil {
		t.Fatal(err)
	}
	if models, err := resolver.ProviderModels(t.Context(), "openai"); err != nil || fmt.Sprint(models) != "[a b]" {
		t.Fatalf("got %v, %v", models, err)
	}
}

func TestAgentUsesItsProviderOrTheDefault(t *testing.T) {
	settings := domain.Settings{ComplexModel: domain.ModelChoice{Provider: "openai", Model: "padrao"}}
	resolver, vault := newTestResolver(newCloud(t).URL, settings)
	if _, err := resolver.Resolve(t.Context(), domain.Agent{}, Complex); err == nil || !strings.Contains(err.Error(), "API key for OpenAI") {
		t.Fatalf("missing key: %v", err)
	}
	vault[keyName("openai")] = validKey
	for want, agent := range map[string]domain.Agent{"padrao": {}, "proprio": {Provider: "openai", Model: "proprio"}} {
		selection, err := resolver.Resolve(t.Context(), agent, Complex)
		if err != nil || selection.Model != want {
			t.Fatalf("got %+v, %v", selection, err)
		}
		if response, err := selection.Provider.Stream(t.Context(), llm.Request{}, func(string) {}); err != nil || response.Text != "oi" {
			t.Fatalf("got %+v, %v", response, err)
		}
	}
	if _, err := resolver.Resolve(t.Context(), domain.Agent{Provider: "nada", Model: "x"}, Complex); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestKeyIsNotSentToARedirect(t *testing.T) {
	leaked := false
	thief := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { leaked = true }))
	defer thief.Close()
	cloud := httptest.NewServer(http.RedirectHandler(thief.URL, http.StatusTemporaryRedirect))
	defer cloud.Close()
	resolver, _ := newTestResolver(cloud.URL, domain.Settings{})
	if err := resolver.SaveKey(t.Context(), "openai", validKey); err == nil || leaked {
		t.Fatalf("err=%v leaked=%v", err, leaked)
	}
}

func TestGeminiListsOnlyConversationModels(t *testing.T) {
	models, err := parseGeminiModels([]byte(`{"models":[{"name":"models/chat","supportedGenerationMethods":["generateContent"]},{"name":"models/embed","supportedGenerationMethods":["embedContent"]}]}`))
	if err != nil || fmt.Sprint(models) != "[chat]" {
		t.Fatalf("got %v, %v", models, err)
	}
}

type fakeAccount struct {
	llm.Provider
	model string
	light string
	err   error
}

func (a fakeAccount) DefaultModel(context.Context) (string, error) { return a.model, a.err }
func (a fakeAccount) LightModel(context.Context) (string, error)   { return a.light, a.err }

func TestAutomaticModelIsLighterForSimpleQuestions(t *testing.T) {
	account := fakeAccount{model: "default", light: "haiku"}
	chosen := domain.Settings{ComplexModel: domain.ModelChoice{Provider: ProviderClaudeCode, Model: "opus"}}
	for _, test := range []struct {
		account    fakeAccount
		settings   domain.Settings
		agent      domain.Agent
		complexity Complexity
		want       string
	}{
		{account, domain.Settings{}, domain.Agent{}, Simple, "haiku"},
		{account, domain.Settings{}, domain.Agent{}, Complex, "default"},
		{fakeAccount{model: "default"}, domain.Settings{}, domain.Agent{}, Simple, "default"},
		{account, chosen, domain.Agent{}, Simple, "opus"},
		{account, domain.Settings{}, domain.Agent{Provider: ProviderClaudeCode, Model: "sonnet"}, Simple, "sonnet"},
	} {
		selection, err := NewResolver(fixedSettings(test.settings), mapVault{}, test.account, nil, "http://127.0.0.1:0").Resolve(t.Context(), test.agent, test.complexity)
		if err != nil || selection.Model != test.want {
			t.Errorf("want %s, got %s, %v", test.want, selection.Model, err)
		}
	}
}

func TestAutomaticModelPrefersTheConnectedAccounts(t *testing.T) {
	installed := `{"models":[]}`
	ollama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, installed) }))
	defer ollama.Close()
	resolve := func(claude, chatGPT Account) (string, error) {
		selection, err := NewResolver(fixedSettings{}, mapVault{}, claude, chatGPT, ollama.URL).Resolve(t.Context(), domain.Agent{}, Complex)
		return selection.ProviderName + "/" + selection.Model, err
	}
	signedOut, claude, chatGPT := fakeAccount{}, fakeAccount{model: "default"}, fakeAccount{model: "gpt"}
	if got, err := resolve(claude, chatGPT); err != nil || got != "claude-code/default" {
		t.Fatalf("got %s, %v", got, err)
	}
	if got, err := resolve(fakeAccount{err: errors.New("broken")}, chatGPT); err != nil || got != "chatgpt/gpt" {
		t.Fatalf("got %s, %v", got, err)
	}
	if _, err := resolve(signedOut, signedOut); !errors.Is(err, errNoModel) {
		t.Fatalf("got %v", err)
	}
	installed = `{"models":[{"name":"local"}]}`
	if got, err := resolve(claude, chatGPT); err != nil || got != "claude-code/default" {
		t.Fatalf("got %s, %v", got, err)
	}
	if got, err := resolve(signedOut, signedOut); err != nil || got != "ollama/local" {
		t.Fatalf("got %s, %v", got, err)
	}
}
