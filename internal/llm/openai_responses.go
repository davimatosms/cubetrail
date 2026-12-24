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

// toolNamespace groups our tools. The ChatGPT plan only accepts tools inside a namespace.
const toolNamespace = "cubetrail"

// OpenAIResponses talks to the Responses API without storing anything on the server, as
// the ChatGPT plan requires.
type OpenAIResponses struct {
	baseURL string
	token   string
	client  *http.Client
}

// NewOpenAIResponses expects a base URL such as "https://api.openai.com/v1".
func NewOpenAIResponses(baseURL, token string, client *http.Client) *OpenAIResponses {
	return &OpenAIResponses{baseURL: strings.TrimRight(baseURL, "/"), token: token, client: client}
}

type responsesRequest struct {
	Model        string `json:"model"`
	Instructions string `json:"instructions,omitempty"`
	Input        []any  `json:"input"`
	Tools        []any  `json:"tools,omitempty"`
	Store        bool   `json:"store"`
	Stream       bool   `json:"stream"`
}

type responsesNamespace struct {
	Type        string              `json:"type"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Tools       []responsesFunction `json:"tools"`
}

type responsesFunction struct {
	Type        string          `json:"type"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
	Strict      bool            `json:"strict"` // Our schemas have optional fields.
}

type responsesMessage struct {
	Type    string `json:"type"`
	Role    Role   `json:"role"`
	Content any    `json:"content"` // Text, or parts when there are images.
}

type responsesPart struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	ImageURL string `json:"image_url,omitempty"`
}

type responsesCall struct {
	Type      string `json:"type"`
	CallID    string `json:"call_id"`
	Namespace string `json:"namespace,omitempty"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type responsesCallOutput struct {
	Type   string `json:"type"`
	CallID string `json:"call_id"`
	Output string `json:"output"`
}

type responsesError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type responsesEvent struct {
	Type     string          `json:"type"`
	Delta    string          `json:"delta"`
	Item     json.RawMessage `json:"item"`
	Message  string          `json:"message"` // Only on "error".
	Response struct {
		Error             *responsesError `json:"error"`
		IncompleteDetails struct {
			Reason string `json:"reason"`
		} `json:"incomplete_details"`
		Usage struct {
			InputTokens        int `json:"input_tokens"`
			OutputTokens       int `json:"output_tokens"`
			InputTokensDetails struct {
				CachedTokens int `json:"cached_tokens"`
			} `json:"input_tokens_details"`
		} `json:"usage"`
	} `json:"response"`
}

// Stream implements Provider.
func (p *OpenAIResponses) Stream(ctx context.Context, request Request, onText func(string)) (Response, error) {
	headers := map[string]string{"Authorization": "Bearer " + p.token}
	body, err := postForStream(ctx, p.client, p.baseURL+"/responses", headers, p.token, newResponsesRequest(request))
	if err != nil {
		return Response{}, err
	}
	defer body.Close()

	var text strings.Builder
	var items []json.RawMessage
	var response Response
	finished := false
	err = readServerSentEvents(body, func(data []byte) error {
		if string(data) == "[DONE]" {
			return nil
		}
		var event responsesEvent
		if err := json.Unmarshal(data, &event); err != nil {
			return fmt.Errorf("unexpected response from the provider: %w", err)
		}
		if usage := event.Response.Usage; usage.InputTokens > 0 {
			response.Usage = domain.Usage{TokensIn: usage.InputTokens, TokensOut: usage.OutputTokens, CachedTokens: usage.InputTokensDetails.CachedTokens}
		}
		switch event.Type {
		case "response.output_text.delta", "response.refusal.delta": // A refusal explains itself.
			text.WriteString(event.Delta)
			onText(event.Delta)
		case "response.output_item.done":
			items = append(items, event.Item)
		case "response.completed":
			finished = true
		case "response.incomplete":
			return incompleteReason(event.Response.IncompleteDetails.Reason)
		case "response.failed":
			message := "the provider did not explain why"
			if event.Response.Error != nil {
				message = event.Response.Error.Message
			}
			return &APIError{StatusCode: http.StatusOK, Message: cleanErrorMessage(message, p.token)}
		case "error":
			return &APIError{StatusCode: http.StatusOK, Message: cleanErrorMessage(event.Message, p.token)}
		}
		return nil
	})
	if err == nil && !finished {
		err = ErrIncompleteResponse
	}
	response.Text = text.String()
	if err != nil {
		return response, err
	}
	if response.ToolCalls, err = responsesToolCalls(items); err != nil {
		return response, err
	}
	// The items include encrypted reasoning, which the next call needs because nothing is stored.
	if len(items) > 0 {
		response.ProviderState, err = json.Marshal(items)
	}
	return response, err
}

func incompleteReason(reason string) error {
	switch reason {
	case "max_output_tokens":
		return ErrResponseTooLong
	case "content_filter":
		return ErrRefused
	default:
		return errors.Join(ErrIncompleteResponse, errors.New(cleanErrorMessage(reason, "")))
	}
}

func responsesToolCalls(items []json.RawMessage) ([]domain.ToolCall, error) {
	var calls []domain.ToolCall
	for _, item := range items {
		var call responsesCall
		if err := json.Unmarshal(item, &call); err != nil {
			return nil, fmt.Errorf("unexpected response from the provider: %w", err)
		}
		if call.Type == "function_call" {
			calls = append(calls, normalizeToolCall(call.CallID, call.Name, call.Arguments))
		}
	}
	return calls, nil
}

func newResponsesRequest(request Request) responsesRequest {
	converted := responsesRequest{Model: request.Model, Input: []any{}, Stream: true}
	var instructions []string
	for _, message := range request.Messages {
		switch message.Role {
		case RoleSystem:
			instructions = append(instructions, message.Content)
		case RoleTool:
			converted.Input = append(converted.Input, responsesCallOutput{Type: "function_call_output", CallID: message.ToolCallID, Output: message.Content})
		case RoleAssistant:
			converted.Input = append(converted.Input, responsesAnswer(message)...)
		default:
			entry := responsesMessage{Type: "message", Role: message.Role, Content: message.Content}
			if len(message.Files) > 0 {
				parts := []responsesPart{{Type: "input_text", Text: message.Content}}
				for _, file := range message.Files {
					parts = append(parts, responsesPart{Type: "input_image", ImageURL: file.dataURL()})
				}
				entry.Content = parts
			}
			converted.Input = append(converted.Input, entry)
		}
	}
	converted.Instructions = strings.Join(instructions, "\n\n")
	if len(request.Tools) > 0 {
		group := responsesNamespace{Type: "namespace", Name: toolNamespace, Description: "CubeTrail tools for working on the user's project."}
		for _, tool := range request.Tools {
			group.Tools = append(group.Tools, responsesFunction{Type: "function", Name: tool.Name, Description: tool.Description, Parameters: tool.Schema})
		}
		converted.Tools = append(converted.Tools, group)
	}
	if request.SearchesWeb {
		converted.Tools = append(converted.Tools, map[string]string{"type": "web_search"})
	}
	return converted
}

// responsesAnswer repeats the original items, or rebuilds an answer of another provider.
func responsesAnswer(message Message) []any {
	var original []json.RawMessage
	if json.Unmarshal(message.ProviderState, &original) == nil && len(original) > 0 {
		items := make([]any, len(original))
		for index, item := range original {
			items[index] = item
		}
		return items
	}
	var items []any
	if message.Content != "" {
		items = append(items, responsesMessage{Type: "message", Role: RoleAssistant, Content: message.Content})
	}
	for _, call := range message.ToolCalls {
		items = append(items, responsesCall{Type: "function_call", CallID: call.ID, Namespace: toolNamespace, Name: call.Name, Arguments: string(call.Arguments)})
	}
	return items
}
