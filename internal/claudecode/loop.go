package claudecode

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
)

const (
	serverName = "cubetrail"
	toolPrefix = "mcp__" + serverName + "__"
	searchTool = "ToolSearch"

	// Measured with 30 tools of apps, where the search already pays off.
	minSearchedChars = 20_000
	maxLineBytes     = 32 << 20
	maxErrorBytes    = 2_000
)

// Stream implements llm.Provider, for answers that need no tools.
func (c *Client) Stream(ctx context.Context, request llm.Request, onText func(string)) (llm.Response, error) {
	request.Tools = nil
	collector := &answerCollector{onText: onText}
	err := c.RunLoop(ctx, request, 1, collector)
	return collector.response, err
}

type answerCollector struct {
	onText   func(string)
	response llm.Response
}

func (a *answerCollector) OnText(chunk string) {
	a.response.Text += chunk
	a.onText(chunk)
}

func (a *answerCollector) OnAnswer(response llm.Response) error {
	a.response = response
	return nil
}

func (a *answerCollector) UseTool(context.Context, domain.ToolCall) (llm.ToolOutput, error) {
	return llm.ToolOutput{}, errors.New("no tools available")
}

// RunLoop implements llm.AgentLoop.
func (c *Client) RunLoop(ctx context.Context, request llm.Request, maxSteps int, handler llm.LoopHandler) error {
	program, err := c.find()
	if err != nil {
		return err
	}
	// An empty folder of its own keeps project settings and hooks out of the run.
	dir, err := os.MkdirTemp("", "cubetrail-claude-")
	if err != nil {
		return fmt.Errorf("prepare Claude Code: %w", err)
	}
	defer os.RemoveAll(dir)

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	server, err := startToolServer(ctx, cancel, request.Tools, handler)
	if err != nil {
		return err
	}
	defer server.close()

	system, conversation, err := splitPrompt(request.Messages)
	if err != nil {
		return err
	}
	search := worthSearching(request.Tools)
	arguments, err := writeRunFiles(dir, server, system, search)
	if err != nil {
		return err
	}
	arguments = append(arguments, "--max-turns", strconv.Itoa(maxSteps))
	if request.Model != "" && request.Model != "default" {
		arguments = append(arguments, "--model", request.Model)
	}

	command := newCommand(ctx, program, arguments...)
	command.Dir = dir
	if search {
		command.Env = append(command.Env, "ENABLE_TOOL_SEARCH=true") // The last value wins.
	}
	command.Stdin = bytes.NewReader(conversation)
	var errorOutput limitedBuffer
	command.Stderr = &errorOutput
	output, err := command.StdoutPipe()
	if err != nil {
		return fmt.Errorf("start Claude Code: %w", err)
	}
	if err := command.Start(); err != nil {
		return fmt.Errorf("start Claude Code: %w", err)
	}
	result, readErr := c.readOutput(output, server, handler)
	if readErr != nil {
		cancel(readErr)
	}
	waitErr := command.Wait()

	switch {
	case ctx.Err() != nil:
		return context.Cause(ctx)
	case result == nil:
		return fmt.Errorf("Claude Code stopped before finishing: %s", cmpText(errorOutput.String(), fmt.Sprint(waitErr)))
	default:
		return result.err()
	}
}

func cmpText(text, fallback string) string {
	if text = strings.TrimSpace(text); text != "" {
		return text
	}
	return fallback
}

// worthSearching tells if the tools on demand are big enough to stay out of the first request.
// The search repeats their names outside the cache at each message, so with few of them it
// spends more than it saves.
func worthSearching(tools []llm.ToolSpec) bool {
	size := 0
	for _, tool := range tools {
		if tool.OnDemand {
			size += len(tool.Description) + len(tool.Schema)
		}
	}
	return size > minSearchedChars
}

// writeRunFiles keeps the token and the instructions out of the arguments, which every
// program on the computer can read.
func writeRunFiles(dir string, server *toolServer, system string, search bool) ([]string, error) {
	config, err := json.Marshal(map[string]any{"mcpServers": map[string]any{serverName: map[string]any{
		"type": "http", "url": server.address, "headers": map[string]string{"Authorization": "Bearer " + server.token},
	}}})
	if err != nil {
		return nil, err
	}
	configFile, systemFile := filepath.Join(dir, "mcp.json"), filepath.Join(dir, "system.txt")
	if err := errors.Join(os.WriteFile(configFile, config, 0o600), os.WriteFile(systemFile, []byte(system), 0o600)); err != nil {
		return nil, fmt.Errorf("prepare Claude Code: %w", err)
	}
	// Of its own, only the search that loads our tools on demand; ours ask for approval themselves.
	ownTools, allowed := "", "mcp__"+serverName
	if search {
		ownTools, allowed = searchTool, allowed+","+searchTool
	}
	return []string{
		"-p", "--input-format", "stream-json", "--output-format", "stream-json", "--verbose", "--include-partial-messages", "--no-session-persistence",
		"--setting-sources", "", "--strict-mcp-config", "--mcp-config", configFile, "--disable-slash-commands",
		"--tools", ownTools, "--allowedTools", allowed,
		"--system-prompt-file", systemFile,
	}, nil
}

// splitPrompt writes the conversation as one JSON object per line, so that no message can
// pass itself off as another participant. A file comes right after the line of its message.
// Each message of the user ends a block, so that the next request repeats the same blocks and
// finds them in the cache. A block that ends with a line break is never found there.
func splitPrompt(messages []llm.Message) (system string, input []byte, err error) {
	var blocks []inputBlock
	var instructions []string
	var lines strings.Builder
	lines.WriteString("Continue the conversation below, with one JSON message per line. \"you\" marks your own earlier answers. Answer the last message, in plain text.\n\n")
	encoder := json.NewEncoder(&lines)
	encoder.SetEscapeHTML(false)
	endBlock := func() {
		if text := strings.TrimRight(lines.String(), "\n"); text != "" { // The program refuses a blank block.
			blocks = append(blocks, inputBlock{Type: "text", Text: text})
		}
		lines.Reset()
		lines.WriteString("\n")
	}
	for _, message := range messages {
		entry := struct {
			From    string            `json:"from"`
			Text    string            `json:"text,omitempty"`
			Actions []domain.ToolCall `json:"actions,omitempty"`
		}{Text: message.Content, Actions: message.ToolCalls}
		switch message.Role {
		case llm.RoleSystem:
			instructions = append(instructions, message.Content)
			continue
		case llm.RoleAssistant:
			entry.From = "you"
		case llm.RoleTool:
			entry.From = "result of " + message.ToolCallID
		default:
			entry.From = "user"
		}
		_ = encoder.Encode(entry) // These types and this writer never fail.
		for _, file := range message.Files {
			kind := "image"
			if file.MediaType == domain.MediaTypePDF {
				kind = "document"
			}
			endBlock()
			blocks = append(blocks, inputBlock{Type: kind, Source: &inputSource{Type: "base64", MediaType: file.MediaType, Data: file.Data}})
		}
		if message.Role == llm.RoleUser {
			endBlock()
		}
	}
	if len(blocks) > 0 && blocks[len(blocks)-1].Type != "text" {
		lines.WriteString("(End of the conversation.)")
	}
	endBlock()
	input, err = json.Marshal(map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": blocks}})
	if err != nil {
		return "", nil, fmt.Errorf("prepare the conversation: %w", err)
	}
	return strings.Join(instructions, "\n\n"), append(input, '\n'), nil
}

// inputBlock is a piece of what the program reads.
type inputBlock struct {
	Type   string       `json:"type"`
	Text   string       `json:"text,omitempty"`
	Source *inputSource `json:"source,omitempty"`
}

type inputSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      []byte `json:"data"` // Encoded as base64.
}

// runResult is the last line of the output.
type runResult struct {
	Subtype string `json:"subtype"`
	IsError bool   `json:"is_error"`
	Result  string `json:"result"`
}

func (r *runResult) err() error {
	switch {
	case r.Subtype == "error_max_turns":
		return llm.ErrStepLimit
	case r.IsError && (strings.Contains(r.Result, "issue with the selected model") || strings.Contains(r.Result, "requires usage credits")):
		return ErrModelUnavailable
	case r.IsError || r.Subtype != "success":
		return fmt.Errorf("Claude Code did not finish: %s", cmpText(r.Result, r.Subtype))
	}
	return nil
}

// readOutput follows the program until it ends. The result is nil when it never arrived.
func (c *Client) readOutput(output io.Reader, server *toolServer, handler llm.LoopHandler) (*runResult, error) {
	var answers llm.AnthropicEvents
	var searched llm.Response
	var result *runResult
	lines := bufio.NewScanner(output)
	lines.Buffer(nil, maxLineBytes)
	for lines.Scan() {
		var line struct {
			Type   string          `json:"type"`
			Event  json.RawMessage `json:"event"`
			Limits json.RawMessage `json:"rate_limit_info"`
			runResult
		}
		if err := json.Unmarshal(lines.Bytes(), &line); err != nil {
			return nil, fmt.Errorf("unexpected response from Claude Code: %w", err)
		}
		switch line.Type {
		case "result":
			result = &line.runResult
		case "rate_limit_event":
			c.recordUsage(line.Limits)
		case "stream_event":
			answer, err := answers.Add(line.Event, handler.OnText)
			if err != nil {
				return nil, err
			}
			if answer == nil {
				continue
			}
			answer.Text = searched.Text + answer.Text
			answer.Usage = answer.Usage.Add(searched.Usage)
			searched = llm.Response{}
			// The program answers its own search. An answer that only searched goes on in the next one.
			asked := len(answer.ToolCalls)
			answer.ToolCalls = slices.DeleteFunc(answer.ToolCalls, func(call domain.ToolCall) bool { return call.Name == searchTool })
			if asked > 0 && len(answer.ToolCalls) == 0 {
				if answer.Text != "" {
					answer.Text += "\n\n"
					handler.OnText("\n\n")
				}
				searched = *answer
				continue
			}
			for index := range answer.ToolCalls {
				answer.ToolCalls[index].Name = strings.TrimPrefix(answer.ToolCalls[index].Name, toolPrefix)
			}
			if err := handler.OnAnswer(*answer); err != nil {
				return nil, err
			}
			server.announce(answer.ToolCalls)
		}
	}
	return result, lines.Err()
}

// limitedBuffer keeps only the beginning of the error output.
type limitedBuffer struct{ bytes.Buffer }

func (b *limitedBuffer) Write(data []byte) (int, error) {
	if room := maxErrorBytes - b.Len(); room > 0 {
		b.Buffer.Write(data[:min(room, len(data))])
	}
	return len(data), nil
}
