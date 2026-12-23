// Package models decides which model answers for each agent.
package models

import (
	"context"
	"errors"
	"net/http"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/ollama"
)

// ProviderOllama identifies the models that run on this computer.
const (
	ProviderOllama = "ollama"
	// ProviderClaudeCode uses the plan of the user, through the official program.
	ProviderClaudeCode = "claude-code"
	// ProviderChatGPT uses the ChatGPT plan of the user.
	ProviderChatGPT = "chatgpt"
)

var (
	errNoModel = errors.New("nenhum modelo instalado no Ollama")
)

// Selection is a model ready to be called.
type Selection struct {
	Provider     llm.Provider
	ProviderName string
	Model        string
}

// Resolver finds the provider of each agent.
type Resolver struct {
	settings     SettingsReader
	vault        Vault
	ollamaURL    string
	claudeCode   llm.Provider
	chatGPT      llm.Provider
	ollama       *ollama.Client
	client       *http.Client
	keyProviders []keyProvider
}

// SettingsReader gives the current preferences.
type SettingsReader interface {
	Settings(ctx context.Context) (domain.Settings, error)
}

// NewResolver expects the root address of Ollama, such as "http://127.0.0.1:11434".
func NewResolver(settings SettingsReader, vault Vault, claudeCode, chatGPT llm.Provider, ollamaURL string) *Resolver {
	return &Resolver{settings: settings, vault: vault, claudeCode: claudeCode, chatGPT: chatGPT, ollamaURL: ollamaURL, ollama: ollama.NewClient(ollamaURL), client: llm.NewHTTPClient(), keyProviders: keyProviders()}
}

// Resolve returns the agent's model. An agent without one uses the default of the settings
// for that complexity, or the first model installed in Ollama when there is no default.
func (r *Resolver) Resolve(ctx context.Context, agent domain.Agent, complexity Complexity) (Selection, error) {
	provider, model := agent.Provider, agent.Model
	if provider == "" {
		settings, err := r.settings.Settings(ctx)
		if err != nil {
			return Selection{}, err
		}
		preferred, other := settings.ComplexModel, settings.SimpleModel
		if complexity == Simple {
			preferred, other = other, preferred
		}
		if preferred.IsZero() {
			preferred = other
		}
		provider, model = preferred.Provider, preferred.Model
	}
	if provider == "" {
		installed, err := r.firstInstalledModel(ctx)
		if err != nil {
			return Selection{}, err
		}
		provider, model = ProviderOllama, installed
	}
	if provider == ProviderOllama {
		return Selection{Provider: llm.NewOpenAICompatible(r.ollamaURL+"/v1", "", r.client), ProviderName: provider, Model: model}, nil
	}
	if provider == ProviderClaudeCode {
		return Selection{Provider: r.claudeCode, ProviderName: provider, Model: model}, nil
	}
	if provider == ProviderChatGPT {
		return Selection{Provider: r.chatGPT, ProviderName: provider, Model: model}, nil
	}
	cloud, err := r.keyProvider(provider)
	if err != nil {
		return Selection{}, err
	}
	key, err := r.key(cloud)
	if err != nil {
		return Selection{}, err
	}
	return Selection{Provider: cloud.connect(cloud.baseURL, key, r.client), ProviderName: provider, Model: model}, nil
}

func (r *Resolver) firstInstalledModel(ctx context.Context) (string, error) {
	installed, err := r.ollama.Models(ctx)
	if err != nil {
		return "", err
	}
	if len(installed) == 0 {
		return "", errNoModel
	}
	return installed[0].Name, nil
}
