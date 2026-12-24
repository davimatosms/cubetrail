package llm

import (
	"encoding/json"
	"fmt"
)

// AnthropicEvents rebuilds consecutive answers from the events of the Messages API, for
// programs that repeat them in their own output.
type AnthropicEvents struct{ stream anthropicStream }

// Add reads one event. It returns the answer when the event completes it, and nil otherwise.
func (e *AnthropicEvents) Add(data []byte, onText func(string)) (*Response, error) {
	var event anthropicEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return nil, fmt.Errorf("unexpected response from the provider: %w", err)
	}
	if event.Type == "message_start" {
		e.stream = anthropicStream{}
	}
	if err := e.stream.add(event, onText); err != nil || !e.stream.finished {
		return nil, err
	}
	response, err := e.stream.response("", anthropicStopError(e.stream.stopReason))
	// The program that owns the conversation also keeps its state.
	response.ProviderState = nil
	return &response, err
}
