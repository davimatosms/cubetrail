package models

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"unicode"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/secrets"
)

const maxModelListBytes = 8 << 20

// keyProvider is a cloud provider reached with an API key, which is charged by use.
type keyProvider struct {
	id      string
	name    string
	baseURL string
	connect func(baseURL, key string, client *http.Client) llm.Provider
	// authenticate adds the key to a plain request.
	authenticate func(request *http.Request, key string)
	modelsPath   string
	// parseModels reads the answer of modelsPath.
	parseModels func(body []byte) ([]string, error)
	// What the models of the provider open. The rare older ones that do not refuse the request.
	seesImages, readsPDFs bool
	contextWindow         int
}

func openAICompatible(id, name, baseURL string, seesImages bool) keyProvider {
	return keyProvider{
		seesImages: seesImages, contextWindow: defaultContextWindow, id: id, name: name, baseURL: baseURL, modelsPath: "/models", parseModels: parseDataList,
		connect: func(baseURL, key string, client *http.Client) llm.Provider {
			return llm.NewOpenAICompatible(baseURL, key, client)
		},
		authenticate: func(request *http.Request, key string) { request.Header.Set("Authorization", "Bearer "+key) },
	}
}

func anthropic() keyProvider {
	return keyProvider{
		seesImages: true, readsPDFs: true, contextWindow: claudeContextWindow, id: "anthropic", name: "Anthropic", baseURL: "https://api.anthropic.com/v1", modelsPath: "/models?limit=1000", parseModels: parseDataList,
		connect: func(baseURL, key string, client *http.Client) llm.Provider {
			return llm.NewAnthropic(baseURL, key, client)
		},
		authenticate: func(request *http.Request, key string) { setHeaders(request, llm.AnthropicHeaders(key)) },
	}
}

func gemini() keyProvider {
	return keyProvider{
		seesImages: true, readsPDFs: true, contextWindow: defaultContextWindow, id: "gemini", name: "Google Gemini", baseURL: "https://generativelanguage.googleapis.com/v1beta", modelsPath: "/models?pageSize=1000",
		parseModels: parseGeminiModels,
		connect: func(baseURL, key string, client *http.Client) llm.Provider {
			return llm.NewGemini(baseURL, key, client)
		},
		authenticate: func(request *http.Request, key string) { setHeaders(request, llm.GeminiHeaders(key)) },
	}
}

func setHeaders(request *http.Request, headers map[string]string) {
	for name, value := range headers {
		request.Header.Set(name, value)
	}
}

// keyProviders returns a new list each time, so that no caller can change it for others.
func keyProviders() []keyProvider {
	return []keyProvider{
		openAICompatible("openai", "OpenAI", "https://api.openai.com/v1", true),
		anthropic(),
		gemini(),
		openAICompatible("xai", "xAI", "https://api.x.ai/v1", true),
		openAICompatible("deepseek", "DeepSeek", "https://api.deepseek.com/v1", false),
	}
}

// parseDataList reads {"data": [{"id": "..."}]}.
func parseDataList(body []byte) ([]string, error) {
	var list struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, err
	}
	var models []string
	for _, model := range list.Data {
		models = append(models, model.ID)
	}
	return models, nil
}

// parseGeminiModels keeps only the models that can hold a conversation.
func parseGeminiModels(body []byte) ([]string, error) {
	var list struct {
		Models []struct {
			Name    string   `json:"name"`
			Methods []string `json:"supportedGenerationMethods"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, err
	}
	var models []string
	for _, model := range list.Models {
		if slices.Contains(model.Methods, "generateContent") {
			models = append(models, strings.TrimPrefix(model.Name, "models/"))
		}
	}
	return models, nil
}

func (p keyProvider) listModels(ctx context.Context, client *http.Client, key string) ([]string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+p.modelsPath, nil)
	if err != nil {
		return nil, err
	}
	p.authenticate(request, key)
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("connect to %s: %w", p.name, err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxModelListBytes))
	if err != nil {
		return nil, fmt.Errorf("read response from %s: %w", p.name, err)
	}
	if response.StatusCode != http.StatusOK {
		return nil, llm.NewAPIError(response.StatusCode, body, key)
	}
	models, err := p.parseModels(body)
	if err != nil {
		return nil, fmt.Errorf("unexpected response from %s: %w", p.name, err)
	}
	slices.Sort(models)
	return models, nil
}

// Vault keeps the API keys.
type Vault interface {
	Get(name string) (string, error)
	Set(name, secret string) error
	Delete(name string) error
}

func keyName(providerID string) string { return "provider/" + providerID }

func (r *Resolver) keyProvider(id string) (keyProvider, error) {
	for _, provider := range r.keyProviders {
		if provider.id == id {
			return provider, nil
		}
	}
	return keyProvider{}, fmt.Errorf("provider %q: %w", id, domain.ErrNotFound)
}

func (r *Resolver) key(provider keyProvider) (string, error) {
	key, err := r.vault.Get(keyName(provider.id))
	if errors.Is(err, secrets.ErrNotFound) {
		return "", &domain.ValidationError{Field: "provider", Message: "missing the API key for " + provider.name + ", add it in Settings"}
	}
	return key, err
}

// ProviderStatus tells the user which keys are saved, without revealing them.
type ProviderStatus struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Connected bool   `json:"connected"`
	KeyHint   string `json:"key_hint,omitempty"` // Last characters of the key.
}

// KeyProviders lists the providers that work with an API key.
func (r *Resolver) KeyProviders() ([]ProviderStatus, error) {
	var statuses []ProviderStatus
	for _, provider := range r.keyProviders {
		key, err := r.vault.Get(keyName(provider.id))
		if err != nil && !errors.Is(err, secrets.ErrNotFound) {
			return nil, err
		}
		statuses = append(statuses, ProviderStatus{ID: provider.id, Name: provider.name, Connected: err == nil, KeyHint: secrets.Hint(key)})
	}
	return statuses, nil
}

// SaveKey checks the key with the provider and only then saves it.
func (r *Resolver) SaveKey(ctx context.Context, providerID, key string) error {
	provider, err := r.keyProvider(providerID)
	if err != nil {
		return err
	}
	key = strings.TrimSpace(key)
	if key == "" || strings.ContainsFunc(key, unicode.IsSpace) || strings.ContainsFunc(key, unicode.IsControl) {
		return &domain.ValidationError{Field: "key", Message: "the key is empty or has spaces"}
	}
	if _, err := provider.listModels(ctx, r.client, key); err != nil {
		return asKeyError(err)
	}
	return r.vault.Set(keyName(providerID), key)
}

// asKeyError turns a refusal of the provider into a message the user can act on.
func asKeyError(err error) error {
	var refusal *llm.APIError
	if errors.As(err, &refusal) {
		return &domain.ValidationError{Field: "key", Message: refusal.Error()}
	}
	return err
}

// DeleteKey forgets the key of a provider.
func (r *Resolver) DeleteKey(providerID string) error {
	if _, err := r.keyProvider(providerID); err != nil {
		return err
	}
	return r.vault.Delete(keyName(providerID))
}

// ProviderModels lists the models the saved key can use.
func (r *Resolver) ProviderModels(ctx context.Context, providerID string) ([]string, error) {
	provider, err := r.keyProvider(providerID)
	if err != nil {
		return nil, err
	}
	key, err := r.key(provider)
	if err != nil {
		return nil, err
	}
	models, err := provider.listModels(ctx, r.client, key)
	if err != nil {
		return nil, asKeyError(err)
	}
	return models, nil
}
