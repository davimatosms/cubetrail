// Package models decides which model answers for each agent.
package models

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
)

// ProviderOllama identifies the models that run on this computer.
const ProviderOllama = "ollama"

var (
	errOllamaUnavailable = errors.New("o Ollama não respondeu, confira se ele está aberto")
	errNoModel           = errors.New("nenhum modelo instalado no Ollama")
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
	client       *http.Client
	keyProviders []keyProvider
}

// SettingsReader gives the current preferences.
type SettingsReader interface {
	Settings(ctx context.Context) (domain.Settings, error)
}

// NewResolver expects the root address of Ollama, such as "http://127.0.0.1:11434".
func NewResolver(settings SettingsReader, vault Vault, ollamaURL string) *Resolver {
	return &Resolver{settings: settings, vault: vault, ollamaURL: ollamaURL, client: llm.NewHTTPClient(), keyProviders: keyProviders()}
}

// Resolve returns the agent's model. An agent without one uses the default of the
// settings, or the first model installed in Ollama when there is no default.
func (r *Resolver) Resolve(ctx context.Context, agent domain.Agent) (Selection, error) {
	provider, model := agent.Provider, agent.Model
	if provider == "" {
		settings, err := r.settings.Settings(ctx)
		if err != nil {
			return Selection{}, err
		}
		provider, model = settings.ComplexModel.Provider, settings.ComplexModel.Model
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
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, r.ollamaURL+"/api/tags", nil)
	if err != nil {
		return "", err
	}
	response, err := r.client.Do(request)
	if err != nil {
		return "", errors.Join(errOllamaUnavailable, err)
	}
	defer response.Body.Close()
	var installed struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(response.Body).Decode(&installed); err != nil {
		return "", errors.Join(errOllamaUnavailable, err)
	}
	if len(installed.Models) == 0 {
		return "", errNoModel
	}
	return installed.Models[0].Name, nil
}
