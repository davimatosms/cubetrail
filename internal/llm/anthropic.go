package llm

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"net/http"
	"slices"
	"strings"

	"github.com/davimatosms/cubetrail/internal/domain"
)

const (
	anthropicVersion = "2026-10-21"
	// anthropicMaxTokens is the largest output that every current model accepts.
	anthropicMaxTokens = 64_000
)

// Anthropic talks to the Messages API with an API key.
type Anthropic struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

// NewAnthropic expects a base URL such as "https://api.anthropic.com/v1".
func NewAnthropic(baseURL, apiKey string, client *http.Client) *Anthropic {
	return &Anthropic{baseURL: strings.TrimRight(baseURL, "/"), apiKey: apiKey, client: client}
}

// AnthropicHeaders authenticates any request to the API.
func AnthropicHeaders(apiKey string) map[string]string {
	return map[string]string{"X-Api-Key": apiKey, "Anthropic-Version": anthropicVersion}
}

type anthropicRequest struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	Stream    bool               `json:"stream"`
	System    []anthropicBlock   `json:"system,omitempty"`
	Tools     []anthropicTool    `json:"tools,omitempty"`
	Messages  []anthropicMessage `json:"messages"`
	// CacheControl caches the conversation up to its last block.
	CacheControl *anthropicCacheControl `json:"cache_control"`
}

type anthropicCacheControl struct {
	Type string `json:"type"`
}

type anthropicTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"input_schema"`
}

type anthropicMessage struct {
	Role    Role             `json:"role"`
	Content []anthropicBlock `json:"content"`
}

// anthropicBlock covers every kind of content block we send or receive. The pointers
// distinguish fields that must be present even when empty.
type anthropicBlock struct {
	Type         string                 `json:"type"`
	Text         string                 `json:"text,omitempty"`
	Source       *anthropicSource       `json:"source,omitempty"`
	Thinking     *string                `json:"thinking,omitempty"`
	Signature    string                 `json:"signature,omitempty"`
	Data         string                 `json:"data,omitempty"`
	ID           string                 `json:"id,omitempty"`
	Name         string                 `json:"name,omitempty"`
	Input        json.RawMessage        `json:"input,omitempty"`
	ToolUseID    string                 `json:"tool_use_id,omitempty"`
	Content      *string                `json:"content,omitempty"`
	CacheControl *anthropicCacheControl `json:"cache_control,omitempty"`
}

func (b anthropicBlock) isThinking() bool {
	return b.Type == "thinking" || b.Type == "redacted_thinking"
}

// anthropicState is what a message needs to be sent back exactly as it was produced. The
// API refuses signed thinking after a different conversation, so Prefix identifies the one
// that came before it.
type anthropicState struct {
	Prefix  string           `json:"prefix"`
	Content []anthropicBlock `json:"content"`
}

// newAnthropicRequest also returns the fingerprint of the whole conversation.
func newAnthropicRequest(request Request) (anthropicRequest, string) {
	cache := &anthropicCacheControl{Type: "ephemeral"}
	converted := anthropicRequest{Model: request.Model, MaxTokens: anthropicMaxTokens, Stream: true, Messages: []anthropicMessage{}, CacheControl: cache}
	for _, tool := range request.Tools {
		converted.Tools = append(converted.Tools, anthropicTool{Name: tool.Name, Description: tool.Description, InputSchema: tool.Schema})
	}
	for _, message := range request.Messages {
		if message.Role == RoleSystem {
			converted.System = append(converted.System, anthropicBlock{Type: "text", Text: message.Content, CacheControl: cache})
		}
	}
	fingerprint := sha256.New()
	addToFingerprint(fingerprint, converted.Model, converted.System, converted.Tools)

	for _, message := range request.Messages {
		if message.Role == RoleSystem {
			continue
		}
		role, content := RoleUser, []anthropicBlock(nil)
		switch message.Role {
		case RoleAssistant:
			role, content = RoleAssistant, assistantBlocks(message, hex.EncodeToString(fingerprint.Sum(nil)))
		case RoleTool:
			content = []anthropicBlock{{Type: "tool_result", ToolUseID: anthropicToolID(message.ToolCallID), Content: &message.Content}}
		default:
			content = append(fileBlocks(message.Files), textBlocks(message.Content)...)
		}
		if len(content) == 0 {
			continue
		}
		addToFingerprint(fingerprint, role, content)
		// All the results of one answer must be in a single message.
		if last := len(converted.Messages) - 1; last >= 0 && converted.Messages[last].Role == role {
			converted.Messages[last].Content = append(converted.Messages[last].Content, content...)
		} else {
			converted.Messages = append(converted.Messages, anthropicMessage{Role: role, Content: content})
		}
	}
	return converted, hex.EncodeToString(fingerprint.Sum(nil))
}

func addToFingerprint(fingerprint hash.Hash, values ...any) {
	// Neither encoding these types nor writing to a hash can fail.
	_ = json.NewEncoder(fingerprint).Encode(values)
}

func textBlocks(text string) []anthropicBlock {
	if strings.TrimSpace(text) == "" {
		return nil // The API refuses blank text.
	}
	return []anthropicBlock{{Type: "text", Text: text}}
}

type anthropicSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      []byte `json:"data"` // Encoded as base64.
}

func fileBlocks(files []File) []anthropicBlock {
	var blocks []anthropicBlock
	for _, file := range files {
		kind := "image"
		if file.MediaType == domain.MediaTypePDF {
			kind = "document"
		}
		blocks = append(blocks, anthropicBlock{Type: kind, Source: &anthropicSource{Type: "base64", MediaType: file.MediaType, Data: file.Data}})
	}
	return blocks
}

func assistantBlocks(message Message, prefix string) []anthropicBlock {
	var state anthropicState
	if json.Unmarshal(message.ProviderState, &state) == nil && len(state.Content) > 0 {
		if state.Prefix != prefix {
			// The instructions, the tools or the history changed since then.
			state.Content = slices.DeleteFunc(state.Content, anthropicBlock.isThinking)
		}
		return state.Content
	}
	blocks := textBlocks(message.Content)
	for _, call := range message.ToolCalls {
		blocks = append(blocks, anthropicBlock{Type: "tool_use", ID: anthropicToolID(call.ID), Name: call.Name, Input: argumentsObject(call.Arguments)})
	}
	return blocks
}

// anthropicToolID replaces the characters that the API refuses, for calls that were made
// through another provider.
func anthropicToolID(id string) string {
	return strings.Map(func(char rune) rune {
		if char == '-' || char == '_' || char >= '0' && char <= '9' || char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' {
			return char
		}
		return '_'
	}, id)
}

// argumentsObject wraps arguments that are not an object, which some APIs require.
func argumentsObject(arguments json.RawMessage) json.RawMessage {
	if bytes.HasPrefix(bytes.TrimSpace(arguments), []byte("{")) {
		return arguments
	}
	wrapped, _ := json.Marshal(map[string]json.RawMessage{"invalid": arguments}) // Always valid: see normalizeToolCall.
	return wrapped
}

type anthropicUsage struct {
	InputTokens         int `json:"input_tokens"`
	CacheCreationTokens int `json:"cache_creation_input_tokens"`
	CacheReadTokens     int `json:"cache_read_input_tokens"`
	OutputTokens        int `json:"output_tokens"`
}

type anthropicEvent struct {
	Type    string `json:"type"`
	Index   int    `json:"index"`
	Message struct {
		Model string         `json:"model"`
		Usage anthropicUsage `json:"usage"`
	} `json:"message"`
	ContentBlock anthropicBlock `json:"content_block"`
	Delta        struct {
		Type        string `json:"type"`
		Text        string `json:"text"`
		Thinking    string `json:"thinking"`
		Signature   string `json:"signature"`
		PartialJSON string `json:"partial_json"`
		StopReason  string `json:"stop_reason"`
	} `json:"delta"`
	Usage anthropicUsage `json:"usage"`
}

// anthropicStream rebuilds the answer from its events.
type anthropicStream struct {
	blocks     []anthropicBlock
	inputs     []string // Tool arguments, by block.
	usage      domain.Usage
	model      string
	stopReason string
	finished   bool
}

// Stream implements Provider.
func (p *Anthropic) Stream(ctx context.Context, request Request, onText func(string)) (Response, error) {
	converted, prefix := newAnthropicRequest(request)
	body, err := postForStream(ctx, p.client, p.baseURL+"/messages", AnthropicHeaders(p.apiKey), p.apiKey, converted)
	if err != nil {
		return Response{}, err
	}
	defer body.Close()

	var stream anthropicStream
	err = readServerSentEvents(body, func(data []byte) error {
		var event anthropicEvent
		if err := json.Unmarshal(data, &event); err != nil {
			return fmt.Errorf("unexpected response from the provider: %w", err)
		}
		if event.Type == "error" {
			return &APIError{StatusCode: http.StatusOK, Message: cleanErrorMessage(errorMessage(data), p.apiKey)}
		}
		return stream.add(event, onText)
	})
	if err == nil && !stream.finished {
		err = ErrIncompleteResponse
	}
	if err == nil {
		err = anthropicStopError(stream.stopReason)
	}
	return stream.response(prefix, err)
}

func (s *anthropicStream) add(event anthropicEvent, onText func(string)) error {
	switch event.Type {
	case "message_start":
		s.model = event.Message.Model
		s.addUsage(event.Message.Usage)
	case "content_block_start":
		if event.Index != len(s.blocks) {
			return errors.New("unexpected response from the provider: block out of order")
		}
		s.blocks = append(s.blocks, event.ContentBlock)
		s.inputs = append(s.inputs, "")
		if event.ContentBlock.Text != "" {
			onText(event.ContentBlock.Text)
		}
	case "content_block_delta":
		if event.Index < 0 || event.Index >= len(s.blocks) {
			return errors.New("unexpected response from the provider: unknown block")
		}
		block := &s.blocks[event.Index]
		switch event.Delta.Type {
		case "text_delta":
			block.Text += event.Delta.Text
			onText(event.Delta.Text)
		case "input_json_delta":
			s.inputs[event.Index] += event.Delta.PartialJSON
		case "thinking_delta":
			thinking := event.Delta.Thinking
			if block.Thinking != nil {
				thinking = *block.Thinking + thinking
			}
			block.Thinking = &thinking
		case "signature_delta":
			block.Signature += event.Delta.Signature
		}
	case "message_delta":
		s.addUsage(event.Usage)
		s.stopReason = event.Delta.StopReason
	case "message_stop":
		s.finished = true
	}
	return nil
}

// addUsage keeps the largest values, because each report repeats or updates the previous.
func (s *anthropicStream) addUsage(usage anthropicUsage) {
	s.usage.TokensIn = max(s.usage.TokensIn, usage.InputTokens+usage.CacheCreationTokens+usage.CacheReadTokens)
	s.usage.CachedTokens = max(s.usage.CachedTokens, usage.CacheReadTokens)
	s.usage.TokensOut = max(s.usage.TokensOut, usage.OutputTokens)
}

// response returns the tool calls only on success, because they may be cut in half.
func (s *anthropicStream) response(prefix string, err error) (Response, error) {
	var text strings.Builder
	response := Response{Usage: s.usage, Model: s.model}
	state := anthropicState{Prefix: prefix}
	for index, block := range s.blocks {
		switch block.Type {
		case "text":
			text.WriteString(block.Text)
			if strings.TrimSpace(block.Text) == "" {
				continue
			}
		case "tool_use":
			call := normalizeToolCall(block.ID, block.Name, s.inputs[index])
			response.ToolCalls = append(response.ToolCalls, call)
			block.Input = argumentsObject(call.Arguments)
		case "thinking":
			if block.Thinking == nil {
				block.Thinking = new(string)
			}
		}
		state.Content = append(state.Content, block)
	}
	response.Text = text.String()
	if err != nil {
		response.ToolCalls = nil
		return response, err
	}
	response.ProviderState, err = json.Marshal(state)
	return response, err
}

func anthropicStopError(reason string) error {
	switch reason {
	case "end_turn", "tool_use", "stop_sequence":
		return nil
	case "max_tokens":
		return ErrResponseTooLong
	case "model_context_window_exceeded":
		return errors.New("the conversation became larger than the model accepts")
	case "refusal":
		return ErrRefused
	default:
		return fmt.Errorf("the model stopped before finishing (%s)", reason)
	}
}
