package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// ErrIncompleteResponse means the connection closed before the model finished.
var ErrIncompleteResponse = errors.New("the provider's answer was cut off before the end")

var (
	// ErrResponseTooLong means that the model reached its output limit.
	ErrResponseTooLong = errors.New("the answer passed the model's maximum size and was cut")
	// ErrRefused means that the provider's safety rules blocked the answer.
	ErrRefused = errors.New("the provider refused this request because of safety rules")
)

// OpenAICompatible talks to any server with the OpenAI chat completions API,
// such as Ollama, OpenAI, xAI and DeepSeek.
type OpenAICompatible struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

// NewOpenAICompatible expects a base URL such as "http://localhost:11434/v1".
// apiKey is empty for local servers.
func NewOpenAICompatible(baseURL, apiKey string, client *http.Client) *OpenAICompatible {
	return &OpenAICompatible{baseURL: strings.TrimRight(baseURL, "/"), apiKey: apiKey, client: client}
}

type openAIRequest struct {
	Model         string              `json:"model"`
	Messages      []openAIMessage     `json:"messages"`
	Tools         []openAITool        `json:"tools,omitempty"`
	Stream        bool                `json:"stream"`
	StreamOptions openAIStreamOptions `json:"stream_options"`
}

type openAIStreamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

type openAIMessage struct {
	Role       Role             `json:"role"`
	Content    any              `json:"content"` // Text, or parts when there are images.
	ToolCalls  []openAIToolCall `json:"tool_calls,omitempty"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
}

type openAIPart struct {
	Type     string          `json:"type"`
	Text     string          `json:"text,omitempty"`
	ImageURL *openAIImageURL `json:"image_url,omitempty"`
}

type openAIImageURL struct {
	URL string `json:"url"`
}

type openAITool struct {
	Type     string         `json:"type"`
	Function openAIFunction `json:"function"`
}

type openAIFunction struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

type openAIToolCall struct {
	Index    int    `json:"index"`
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type openAIChunk struct {
	Choices []struct {
		Delta struct {
			Content   string           `json:"content"`
			ToolCalls []openAIToolCall `json:"tool_calls"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens        int `json:"prompt_tokens"`
		CompletionTokens    int `json:"completion_tokens"`
		PromptTokensDetails struct {
			CachedTokens int `json:"cached_tokens"`
		} `json:"prompt_tokens_details"`
		PromptCacheHitTokens int `json:"prompt_cache_hit_tokens"` // DeepSeek's own field.
	} `json:"usage"`
	Error json.RawMessage `json:"error"`
}

// Stream implements Provider.
func (p *OpenAICompatible) Stream(ctx context.Context, request Request, onText func(string)) (Response, error) {
	headers := map[string]string{}
	if p.apiKey != "" {
		headers["Authorization"] = "Bearer " + p.apiKey
	}
	body, err := postForStream(ctx, p.client, p.baseURL+"/chat/completions", headers, p.apiKey, newOpenAIRequest(request))
	if err != nil {
		return Response{}, err
	}
	defer body.Close()

	var text strings.Builder
	var toolCalls []openAIToolCall
	var usage domain.Usage
	finished := false

	err = readServerSentEvents(body, func(data []byte) error {
		if string(data) == "[DONE]" {
			finished = true
			return nil
		}
		var chunk openAIChunk
		if err := json.Unmarshal(data, &chunk); err != nil {
			return fmt.Errorf("unexpected response from the provider: %w", err)
		}
		if len(chunk.Error) > 0 && string(chunk.Error) != "null" {
			return &APIError{StatusCode: http.StatusOK, Message: cleanErrorMessage(errorMessage(data), p.apiKey)}
		}
		if chunk.Usage != nil {
			usage = domain.Usage{
				TokensIn:     chunk.Usage.PromptTokens,
				TokensOut:    chunk.Usage.CompletionTokens,
				CachedTokens: max(chunk.Usage.PromptTokensDetails.CachedTokens, chunk.Usage.PromptCacheHitTokens),
			}
		}
		for _, choice := range chunk.Choices {
			if choice.Delta.Content != "" {
				text.WriteString(choice.Delta.Content)
				onText(choice.Delta.Content)
			}
			for _, fragment := range choice.Delta.ToolCalls {
				toolCalls = mergeToolCallFragment(toolCalls, fragment)
			}
			finished = finished || choice.FinishReason != ""
		}
		return nil
	})
	if err == nil && !finished {
		err = ErrIncompleteResponse
	}
	response := Response{Text: text.String(), Usage: usage}
	if err != nil {
		// Tool calls may be cut in half, so they are only returned on success.
		return response, err
	}
	for _, call := range toolCalls {
		response.ToolCalls = append(response.ToolCalls, normalizeToolCall(call.ID, call.Function.Name, call.Function.Arguments))
	}
	return response, nil
}

// mergeToolCallFragment joins pieces of the same call. A new ID on a known index is a new
// call, because some servers send every complete call with index 0.
func mergeToolCallFragment(calls []openAIToolCall, fragment openAIToolCall) []openAIToolCall {
	for position := len(calls) - 1; position >= 0; position-- {
		call := &calls[position]
		if call.Index != fragment.Index {
			continue
		}
		if fragment.ID != "" && call.ID != "" && fragment.ID != call.ID {
			break
		}
		call.ID = max(call.ID, fragment.ID)
		call.Function.Name += fragment.Function.Name
		call.Function.Arguments += fragment.Function.Arguments
		return calls
	}
	return append(calls, fragment)
}

func newOpenAIRequest(request Request) openAIRequest {
	converted := openAIRequest{Model: request.Model, Stream: true, StreamOptions: openAIStreamOptions{IncludeUsage: true}}
	for _, message := range request.Messages {
		entry := openAIMessage{Role: message.Role, Content: message.Content, ToolCallID: message.ToolCallID}
		if len(message.Files) > 0 {
			parts := []openAIPart{{Type: "text", Text: message.Content}}
			for _, file := range message.Files {
				parts = append(parts, openAIPart{Type: "image_url", ImageURL: &openAIImageURL{URL: file.dataURL()}})
			}
			entry.Content = parts
		}
		for index, call := range message.ToolCalls {
			toolCall := openAIToolCall{Index: index, ID: call.ID, Type: "function"}
			toolCall.Function.Name = call.Name
			toolCall.Function.Arguments = string(call.Arguments)
			entry.ToolCalls = append(entry.ToolCalls, toolCall)
		}
		converted.Messages = append(converted.Messages, entry)
	}
	for _, tool := range request.Tools {
		converted.Tools = append(converted.Tools, openAITool{Type: "function", Function: openAIFunction{Name: tool.Name, Description: tool.Description, Parameters: tool.Schema}})
	}
	return converted
}
