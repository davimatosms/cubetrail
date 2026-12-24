package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// geminiUnsignedCall is the value Google documents for calls that Gemini did not make, such
// as those of another provider earlier in the conversation.
const geminiUnsignedCall = "skip_thought_signature_validator"

// Gemini talks to the Gemini API with an API key.
type Gemini struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

// NewGemini expects a base URL such as "https://generativelanguage.googleapis.com/v1beta".
func NewGemini(baseURL, apiKey string, client *http.Client) *Gemini {
	return &Gemini{baseURL: strings.TrimRight(baseURL, "/"), apiKey: apiKey, client: client}
}

// GeminiHeaders authenticates any request. The key never goes in the URL, which is logged.
func GeminiHeaders(apiKey string) map[string]string {
	return map[string]string{"X-Goog-Api-Key": apiKey}
}

type geminiRequest struct {
	SystemInstruction *geminiContent  `json:"systemInstruction,omitempty"`
	Contents          []geminiContent `json:"contents"`
	Tools             []geminiTools   `json:"tools,omitempty"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text             string                  `json:"text,omitempty"`
	InlineData       *geminiInlineData       `json:"inlineData,omitempty"`
	Thought          bool                    `json:"thought,omitempty"`
	ThoughtSignature string                  `json:"thoughtSignature,omitempty"`
	FunctionCall     *geminiFunctionCall     `json:"functionCall,omitempty"`
	FunctionResponse *geminiFunctionResponse `json:"functionResponse,omitempty"`
}

func (p geminiPart) isPlainText() bool {
	return p.Text != "" && !p.Thought && p.ThoughtSignature == "" && p.FunctionCall == nil && p.FunctionResponse == nil
}

type geminiInlineData struct {
	MimeType string `json:"mimeType"`
	Data     []byte `json:"data"` // Encoded as base64.
}

type geminiFunctionCall struct {
	ID   string          `json:"id,omitempty"`
	Name string          `json:"name"`
	Args json.RawMessage `json:"args,omitempty"`
}

type geminiFunctionResponse struct {
	ID       string            `json:"id,omitempty"`
	Name     string            `json:"name"`
	Response map[string]string `json:"response"`
}

type geminiTools struct {
	FunctionDeclarations []geminiFunction `json:"functionDeclarations"`
}

type geminiFunction struct {
	Name                 string          `json:"name"`
	Description          string          `json:"description"`
	ParametersJSONSchema json.RawMessage `json:"parametersJsonSchema"`
}

func newGeminiRequest(request Request) geminiRequest {
	var converted geminiRequest
	calls := map[string]geminiFunctionCall{} // By our ID, to answer them.
	previous := RoleSystem
	for _, message := range request.Messages {
		switch message.Role {
		case RoleSystem:
			if converted.SystemInstruction == nil {
				converted.SystemInstruction = &geminiContent{}
			}
			converted.SystemInstruction.Parts = append(converted.SystemInstruction.Parts, geminiPart{Text: message.Content})
		case RoleAssistant:
			if parts := geminiAssistantParts(message, calls); len(parts) > 0 {
				converted.Contents = append(converted.Contents, geminiContent{Role: "model", Parts: parts})
			}
		case RoleTool:
			call := calls[message.ToolCallID]
			part := geminiPart{FunctionResponse: &geminiFunctionResponse{ID: call.ID, Name: call.Name, Response: map[string]string{"output": message.Content}}}
			// All the results of one answer must be in a single message.
			if last := len(converted.Contents) - 1; previous == RoleTool {
				converted.Contents[last].Parts = append(converted.Contents[last].Parts, part)
			} else {
				converted.Contents = append(converted.Contents, geminiContent{Role: "user", Parts: []geminiPart{part}})
			}
		default:
			converted.Contents = append(converted.Contents, geminiContent{Role: "user", Parts: geminiUserParts(message)})
		}
		previous = message.Role
	}
	if len(request.Tools) > 0 {
		var functions []geminiFunction
		for _, tool := range request.Tools {
			functions = append(functions, geminiFunction{Name: tool.Name, Description: tool.Description, ParametersJSONSchema: tool.Schema})
		}
		converted.Tools = []geminiTools{{FunctionDeclarations: functions}}
	}
	return converted
}

// geminiAssistantParts prefers the original parts, whose signatures Gemini requires back.
// It also records the calls, so that their results can refer to them.
func geminiUserParts(message Message) []geminiPart {
	var parts []geminiPart
	for _, file := range message.Files {
		parts = append(parts, geminiPart{InlineData: &geminiInlineData{MimeType: file.MediaType, Data: file.Data}})
	}
	return append(parts, geminiPart{Text: message.Content})
}

func geminiAssistantParts(message Message, calls map[string]geminiFunctionCall) []geminiPart {
	var parts []geminiPart
	if json.Unmarshal(message.ProviderState, &parts) == nil && len(parts) > 0 {
		position := 0
		for _, part := range parts {
			if part.FunctionCall != nil && position < len(message.ToolCalls) {
				calls[message.ToolCalls[position].ID] = *part.FunctionCall
				position++
			}
		}
		return parts
	}
	if message.Content != "" {
		parts = append(parts, geminiPart{Text: message.Content})
	}
	for index, call := range message.ToolCalls {
		converted := geminiFunctionCall{Name: call.Name, Args: argumentsObject(call.Arguments)}
		calls[call.ID] = converted
		part := geminiPart{FunctionCall: &converted}
		if index == 0 { // Only the first of parallel calls carries a signature.
			part.ThoughtSignature = geminiUnsignedCall
		}
		parts = append(parts, part)
	}
	return parts
}

type geminiChunk struct {
	Candidates []struct {
		Content      geminiContent `json:"content"`
		FinishReason string        `json:"finishReason"`
	} `json:"candidates"`
	PromptFeedback struct {
		BlockReason string `json:"blockReason"`
	} `json:"promptFeedback"`
	Usage *struct {
		Prompt     int `json:"promptTokenCount"`
		ToolPrompt int `json:"toolUsePromptTokenCount"`
		Cached     int `json:"cachedContentTokenCount"`
		Candidates int `json:"candidatesTokenCount"`
		Thoughts   int `json:"thoughtsTokenCount"`
	} `json:"usageMetadata"`
	Error json.RawMessage `json:"error"`
}

// Stream implements Provider.
func (p *Gemini) Stream(ctx context.Context, request Request, onText func(string)) (Response, error) {
	address := p.baseURL + "/models/" + url.PathEscape(request.Model) + ":streamGenerateContent?alt=sse"
	body, err := postForStream(ctx, p.client, address, GeminiHeaders(p.apiKey), p.apiKey, newGeminiRequest(request))
	if err != nil {
		return Response{}, err
	}
	defer body.Close()

	var text strings.Builder
	var parts []geminiPart
	var usage domain.Usage
	finishReason := ""
	err = readServerSentEvents(body, func(data []byte) error {
		var chunk geminiChunk
		if err := json.Unmarshal(data, &chunk); err != nil {
			return fmt.Errorf("unexpected response from the provider: %w", err)
		}
		if len(chunk.Error) > 0 {
			return &APIError{StatusCode: http.StatusOK, Message: cleanErrorMessage(errorMessage(data), p.apiKey)}
		}
		if chunk.PromptFeedback.BlockReason != "" {
			return ErrRefused
		}
		if chunk.Usage != nil {
			usage = domain.Usage{
				TokensIn: chunk.Usage.Prompt + chunk.Usage.ToolPrompt, TokensOut: chunk.Usage.Candidates + chunk.Usage.Thoughts,
				CachedTokens: chunk.Usage.Cached,
			}
		}
		if len(chunk.Candidates) == 0 {
			return nil
		}
		candidate := chunk.Candidates[0] // Only one is ever requested.
		for _, part := range candidate.Content.Parts {
			if part.Text != "" && !part.Thought {
				text.WriteString(part.Text)
				onText(part.Text)
			}
			if last := len(parts) - 1; last >= 0 && part.isPlainText() && parts[last].isPlainText() {
				parts[last].Text += part.Text
			} else {
				parts = append(parts, part)
			}
		}
		if candidate.FinishReason != "" {
			finishReason = candidate.FinishReason
		}
		return nil
	})
	response := Response{Text: text.String(), Usage: usage}
	if err == nil {
		err = geminiFinishError(finishReason)
	}
	if err != nil {
		return response, err
	}
	for _, part := range parts {
		if call := part.FunctionCall; call != nil {
			response.ToolCalls = append(response.ToolCalls, normalizeToolCall(call.ID, call.Name, string(call.Args)))
		}
	}
	response.ProviderState, err = json.Marshal(parts)
	return response, err
}

func geminiFinishError(reason string) error {
	switch reason {
	case "STOP":
		return nil
	case "":
		return ErrIncompleteResponse
	case "MAX_TOKENS":
		return ErrResponseTooLong
	case "SAFETY", "PROHIBITED_CONTENT", "BLOCKLIST", "SPII", "RECITATION":
		return ErrRefused
	case "MALFORMED_FUNCTION_CALL", "UNEXPECTED_TOOL_CALL":
		return errors.New("the model asked for a tool in an invalid way, try again")
	default:
		return fmt.Errorf("the model stopped before finishing (%s)", reason)
	}
}
