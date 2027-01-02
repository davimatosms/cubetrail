// Package events defines what the server tells the interface and delivers it to every
// connected client.
package events

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/tools"
)

// Type names an event of the WebSocket contract. See ARCHITECTURE.md, section 7.
type Type string

const (
	MessageCreated    Type = "message.created"
	MessageStart      Type = "message.start"
	MessageDelta      Type = "message.delta"
	MessageEnd        Type = "message.end"
	ThreadStatus      Type = "thread.status"
	QueueUpdated      Type = "queue.updated"
	ThreadRewound     Type = "thread.rewound" // Its last messages were removed.
	SubtasksUpdated   Type = "subtasks.updated"
	PlanModeChanged   Type = "plan_mode.changed"
	TodosUpdated      Type = "todos.updated"
	BackgroundUpdated Type = "background.updated"
	BrowserUpdated    Type = "browser.updated"
	ToolCall          Type = "tool.call"
	ToolResult        Type = "tool.result"
	ApprovalRequired  Type = "approval.required"
	ApprovalResolved  Type = "approval.resolved"
	OllamaDownload    Type = "ollama.download"
	ScheduleRun       Type = "schedule.run"
	ScheduleCreated   Type = "schedule.created" // By an agent, after the user confirmed.
	PagesUpdated      Type = "pages.updated"
	SettingsUpdated   Type = "settings.updated"
	AgentsUpdated     Type = "agents.updated"
	AgentError        Type = "agent.error"
	CommandError      Type = "command.error"
)

// Event is the envelope sent to the interface.
type Event struct {
	Type     Type   `json:"type"`
	ThreadID string `json:"thread_id,omitempty"`
	Payload  any    `json:"payload"`
}

// MessageStartPayload announces that an agent began to answer.
type MessageStartPayload struct {
	MessageID string `json:"message_id"`
	AgentID   string `json:"agent_id"`
	AgentSlug string `json:"agent_slug"`
}

// MessageDeltaPayload carries the next piece of a message.
type MessageDeltaPayload struct {
	MessageID string `json:"message_id"`
	Chunk     string `json:"chunk"`
}

// MessageEndPayload closes a message that is already saved.
type MessageEndPayload struct {
	MessageID    string               `json:"message_id"`
	Status       domain.MessageStatus `json:"status"`
	TokensIn     int                  `json:"tokens_in"`
	TokensOut    int                  `json:"tokens_out"`
	CachedTokens int                  `json:"cached_tokens"`
}

// ThreadStatusPayload announces that the agents of a thread started or finished working.
type ThreadStatusPayload struct {
	Busy bool `json:"busy"`
}

// QueueUpdatedPayload carries the whole queue of a thread, in delivery order.
type QueueUpdatedPayload struct {
	Messages []QueuedMessagePayload `json:"messages"`
}

// QueuedMessagePayload is a queued message, in the format shared by REST and events.
type QueuedMessagePayload struct {
	ID          string              `json:"id"`
	Content     string              `json:"content"`
	Attachments []domain.Attachment `json:"attachments,omitempty"`
	Steer       bool                `json:"steer"`
	CreatedAt   time.Time           `json:"created_at"`
}

// NewQueueUpdatedPayload converts a queue.
func NewQueueUpdatedPayload(queued []domain.QueuedMessage) QueueUpdatedPayload {
	payload := QueueUpdatedPayload{Messages: make([]QueuedMessagePayload, len(queued))}
	for index, message := range queued {
		payload.Messages[index] = QueuedMessagePayload{ID: message.ID, Content: message.Content, Attachments: message.Attachments, Steer: message.Steer, CreatedAt: message.CreatedAt}
	}
	return payload
}

// BrowserUpdatedPayload carries the address that a thread has open, or "".
type BrowserUpdatedPayload struct {
	URL string `json:"url"`
}

// BackgroundUpdatedPayload carries every background command of a thread, oldest first.
type BackgroundUpdatedPayload struct {
	Commands []tools.BackgroundCommand `json:"commands"`
}

// SubtasksUpdatedPayload carries the subtasks in progress of a thread. It is empty when they end.
type SubtasksUpdatedPayload struct {
	Subtasks []SubtaskPayload `json:"subtasks"`
}

// SubtaskPayload is a piece of work done at the same time as others.
type SubtaskPayload struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"` // "running", "done" or "failed".
}

// PlanModePayload tells whether the agents of a thread can only read.
type PlanModePayload struct {
	PlanMode bool `json:"plan_mode"`
}

// TodosUpdatedPayload carries every step of the work of a thread.
type TodosUpdatedPayload struct {
	Todos []domain.Todo `json:"todos"`
}

// ToolCallPayload announces that an agent is about to use a tool.
type ToolCallPayload struct {
	ToolCallID string          `json:"tool_call_id"`
	AgentID    string          `json:"agent_id"`
	ToolName   string          `json:"tool_name"`
	Arguments  json.RawMessage `json:"args"`
}

// ToolResultPayload carries the beginning and the end of what a tool returned.
type ToolResultPayload struct {
	ToolCallID string               `json:"tool_call_id"`
	Status     domain.MessageStatus `json:"status"`
	Preview    string               `json:"preview"`
}

// ScheduleRunPayload announces that a scheduled task started or ended.
type ScheduleRunPayload struct {
	TaskID    string           `json:"task_id"`
	RunID     string           `json:"run_id"`
	Status    domain.RunStatus `json:"status"`
	NextRunAt time.Time        `json:"next_run_at"`
}

// AgentErrorPayload explains why an agent could not finish.
type AgentErrorPayload struct {
	AgentID string `json:"agent_id"`
	Reason  string `json:"reason"`
}

// CommandErrorPayload answers a command that was refused.
type CommandErrorPayload struct {
	Command string `json:"command"`
	Message string `json:"message"`
}

// subscriberBuffer is how many events a client may lag behind before being dropped.
const subscriberBuffer = 1024

// Hub delivers events to every subscriber. It never blocks the publisher.
type Hub struct {
	mu          sync.Mutex
	subscribers map[*Subscription]struct{}
	closed      bool
}

// NewHub returns an empty hub.
func NewHub() *Hub { return &Hub{subscribers: map[*Subscription]struct{}{}} }

// Subscription receives encoded events on Events. The channel closes when the hub closes,
// when Cancel is called, or when the subscriber is too slow. A dropped client must
// reconnect and read the thread again, which is safer than silently missing events.
type Subscription struct {
	Events <-chan []byte
	events chan []byte
	hub    *Hub
}

// Subscribe starts receiving events.
func (h *Hub) Subscribe() *Subscription {
	events := make(chan []byte, subscriberBuffer)
	subscription := &Subscription{Events: events, events: events, hub: h}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		close(events)
		return subscription
	}
	h.subscribers[subscription] = struct{}{}
	return subscription
}

// Cancel stops the subscription. It is safe to call more than once.
func (s *Subscription) Cancel() {
	s.hub.mu.Lock()
	defer s.hub.mu.Unlock()
	s.hub.drop(s)
}

// drop must run with the lock held.
func (h *Hub) drop(subscription *Subscription) {
	if _, active := h.subscribers[subscription]; active {
		delete(h.subscribers, subscription)
		close(subscription.events)
	}
}

// Publish sends an event to every subscriber.
func (h *Hub) Publish(event Event) {
	encoded := Encode(event)
	h.mu.Lock()
	defer h.mu.Unlock()
	for subscription := range h.subscribers {
		select {
		case subscription.events <- encoded:
		default:
			h.drop(subscription)
		}
	}
}

// Close ends every subscription.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for subscription := range h.subscribers {
		h.drop(subscription)
	}
}

// Encode turns an event into JSON.
func Encode(event Event) []byte {
	encoded, err := json.Marshal(event)
	if err != nil {
		panic(fmt.Sprintf("events: %s payload is not valid JSON: %v", event.Type, err)) // Programming error.
	}
	return encoded
}
