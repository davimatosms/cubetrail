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
	errNoModel = errors.New("no model available: install one in Ollama or connect an account in Settings")
)

// Selection is a model ready to be called.
type Selection struct {
	Provider     llm.Provider
	ProviderName string
	Model        string
	SeesImages   bool
	ReadsPDFs    bool
	// ContextWindow returns how many tokens fit in one request. It may load a local model.
	ContextWindow func(ctx context.Context) int
}

// shortcut: safe minimums, because most providers do not inform the size of each model. Read
// it from the provider when a longer history is worth its price.
const (
	defaultContextWindow = 128_000
	claudeContextWindow  = 200_000
	// smallestOllamaContext is what Ollama uses in computers with less memory.
	smallestOllamaContext = 4_096
)

func fixedContext(tokens int) func(context.Context) int {
	return func(context.Context) int { return tokens }
}

// Resolver finds the provider of each agent.
type Resolver struct {
	settings     SettingsReader
	vault        Vault
	ollamaURL    string
	claudeCode   Account
	chatGPT      Account
	ollama       *ollama.Client
	client       *http.Client
	keyProviders []keyProvider
}

// Account is a plan of the user that answers for agents.
type Account interface {
	llm.Provider
	// DefaultModel returns an empty name when the account is not connected.
	DefaultModel(ctx context.Context) (string, error)
	// LightModel returns a cheaper model for simple questions. It is only used while connected.
	LightModel(ctx context.Context) (string, error)
}

// SettingsReader gives the current preferences.
type SettingsReader interface {
	Settings(ctx context.Context) (domain.Settings, error)
}

// NewResolver expects the root address of Ollama, such as "http://127.0.0.1:11434".
func NewResolver(settings SettingsReader, vault Vault, claudeCode, chatGPT Account, ollamaURL string) *Resolver {
	return &Resolver{settings: settings, vault: vault, claudeCode: claudeCode, chatGPT: chatGPT, ollamaURL: ollamaURL, ollama: ollama.NewClient(ollamaURL), client: llm.NewHTTPClient(), keyProviders: keyProviders()}
}

// Resolve returns the agent's model. An agent without one uses the default of the settings
// for that complexity. Without a default, it takes the connected accounts, with a lighter model
// for what is simple, and then the first model installed in Ollama.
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
		var err error
		if provider, model, err = r.automaticModel(ctx, complexity); err != nil {
			return Selection{}, err
		}
	}
	if provider == ProviderOllama {
		// Without an answer, the files stay out: the call that follows explains the failure.
		seesImages, _ := r.ollama.SeesImages(ctx, model)
		return Selection{Provider: llm.NewOpenAICompatible(r.ollamaURL+"/v1", "", r.client), ProviderName: provider, Model: model, SeesImages: seesImages, ContextWindow: func(ctx context.Context) int {
			size, err := r.ollama.ContextWindow(ctx, model)
			if err != nil {
				return smallestOllamaContext
			}
			return size
		}}, nil
	}
	if provider == ProviderClaudeCode {
		return Selection{Provider: r.claudeCode, ProviderName: provider, Model: model, SeesImages: true, ReadsPDFs: true, ContextWindow: fixedContext(claudeContextWindow)}, nil
	}
	if provider == ProviderChatGPT {
		return Selection{Provider: r.chatGPT, ProviderName: provider, Model: model, SeesImages: true, ContextWindow: fixedContext(defaultContextWindow)}, nil
	}
	cloud, err := r.keyProvider(provider)
	if err != nil {
		return Selection{}, err
	}
	key, err := r.key(cloud)
	if err != nil {
		return Selection{}, err
	}
	return Selection{Provider: cloud.connect(cloud.baseURL, key, r.client), ProviderName: provider, Model: model, SeesImages: cloud.seesImages, ReadsPDFs: cloud.readsPDFs, ContextWindow: fixedContext(cloud.contextWindow)}, nil
}

// ResolveWeakestVision returns, between the models that may answer for the agent, the one that
// opens fewer types of file.
func (r *Resolver) ResolveWeakestVision(ctx context.Context, agent domain.Agent) (Selection, error) {
	simple, err := r.Resolve(ctx, agent, Simple)
	if err != nil {
		return Selection{}, err
	}
	complex, err := r.Resolve(ctx, agent, Complex)
	if err != nil {
		return Selection{}, err
	}
	if !simple.SeesImages || complex.SeesImages && !simple.ReadsPDFs {
		return simple, nil
	}
	return complex, nil
}

// automaticModel prefers the accounts of the user. Ollama only answers when none is connected.
func (r *Resolver) automaticModel(ctx context.Context, complexity Complexity) (provider, model string, err error) {
	for _, option := range []struct {
		provider string
		account  Account
	}{{ProviderClaudeCode, r.claudeCode}, {ProviderChatGPT, r.chatGPT}} {
		if option.account == nil {
			continue
		}
		model, failure := option.account.DefaultModel(ctx)
		if failure != nil {
			err = errors.Join(err, failure)
		} else if model != "" {
			if complexity == Simple {
				// Without a lighter model, the default one still answers.
				if light, failure := option.account.LightModel(ctx); failure == nil && light != "" {
					model = light
				}
			}
			return option.provider, model, nil
		}
	}
	model, failure := r.firstInstalledModel(ctx)
	if failure != nil {
		return "", "", errors.Join(err, failure)
	}
	return ProviderOllama, model, nil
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
