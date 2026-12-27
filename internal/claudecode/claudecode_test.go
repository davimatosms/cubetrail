package claudecode

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
)

const fakeModeVariable = "FAKE_CLAUDE"

// TestMain lets the test binary play the role of the claude program.
func TestMain(m *testing.M) {
	if mode := os.Getenv(fakeModeVariable); mode != "" {
		os.Exit(playClaude(mode, os.Args[1:]))
	}
	os.Exit(m.Run())
}

func newFakeClient(t *testing.T, mode string) *Client {
	t.Helper()
	t.Setenv(fakeModeVariable, mode)
	client := &Client{find: os.Executable}
	t.Cleanup(client.Close)
	return client
}

func playClaude(mode string, args []string) int {
	if args[0] == "auth" {
		switch {
		case args[1] == "login":
			time.Sleep(time.Minute)
		case mode == "signed-out":
			fmt.Println(`{"loggedIn":false}`)
			return 1
		default:
			fmt.Println(`{"loggedIn":true,"subscriptionType":"max"}`)
		}
		return 0
	}
	value := func(flag string) string { return args[slices.Index(args, flag)+1] }
	event := func(format string, values ...any) {
		fmt.Printf(`{"type":"stream_event","event":`+format+"}\n", values...)
	}
	prompt, _ := io.ReadAll(os.Stdin)
	system, _ := os.ReadFile(value("--system-prompt-file"))
	event(`{"type":"message_start","message":{"usage":{"input_tokens":3}}}`)
	event(`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`)
	event(`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":%q}}`, "Lendo.")
	switch mode {
	case "hang":
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, syscall.SIGTERM)
		<-stop
		return 143
	case "no-model":
		fmt.Println(`{"type":"result","subtype":"success","is_error":true,"result":"There's an issue with the selected model (claude-opus-9). It may not exist or you may not have access to it."}`)
		return 1
	case "crash":
		fmt.Fprintln(os.Stderr, "algo quebrou")
		return 1
	case "limit":
		fmt.Println(`{"type":"result","subtype":"error_max_turns","is_error":true}`)
		return 1
	case "refused":
		fmt.Println(`{"type":"result","subtype":"success","is_error":true,"result":"Not logged in"}`)
		return 1
	}
	if mode == "search" {
		event(`{"type":"content_block_start","index":1,"content_block":{"type":"tool_use","id":"toolu_0","name":"ToolSearch"}}`)
		event(`{"type":"content_block_delta","index":1,"delta":{"type":"input_json_delta","partial_json":"{}"}}`)
		event(`{"type":"message_delta","delta":{"stop_reason":"tool_use"},"usage":{"output_tokens":1}}`)
		event(`{"type":"message_stop"}`)
		event(`{"type":"message_start","message":{"usage":{"input_tokens":3}}}`)
		event(`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`)
	}
	event(`{"type":"content_block_start","index":1,"content_block":{"type":"tool_use","id":"toolu_1","name":"mcp__cubetrail__fs_read"}}`)
	event(`{"type":"content_block_delta","index":1,"delta":{"type":"input_json_delta","partial_json":"{}"}}`)

	// Like the real program, it calls the tool before finishing the answer.
	output := make(chan string)
	go func() { output <- callTool(value("--mcp-config")) }()
	time.Sleep(50 * time.Millisecond)
	event(`{"type":"message_delta","delta":{"stop_reason":"tool_use"},"usage":{"output_tokens":4}}`)
	event(`{"type":"message_stop"}`)
	result := <-output

	event(`{"type":"message_start","message":{"model":"claude-opus-5-6","usage":{"input_tokens":9}}}`)
	event(`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`)
	event(`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":%s}}`, quote(result+"|"+string(system)+"|"+string(prompt)+"|"+os.Getenv("ANTHROPIC_API_KEY")))
	event(`{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":2}}`)
	event(`{"type":"message_stop"}`)
	fmt.Printf(`{"type":"rate_limit_event","rate_limit_info":{"unifiedWindows":{"five_hour":{"utilization":0.14,"resetsAt":%d},"seven_day":{"utilization":0.34,"resetsAt":%[1]d}}}}`+"\n", time.Now().Add(time.Hour).Unix())
	fmt.Println(`{"type":"result","subtype":"success","is_error":false,"result":"ok"}`)
	return 0
}

func quote(text string) string {
	encoded, _ := json.Marshal(text)
	return string(encoded)
}

func callTool(configFile string) string {
	content, _ := os.ReadFile(configFile)
	var config struct {
		Servers map[string]struct {
			URL     string            `json:"url"`
			Headers map[string]string `json:"headers"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(content, &config); err != nil {
		return err.Error()
	}
	server := config.Servers["cubetrail"]
	send := func(authorization, body string) string {
		request, _ := http.NewRequest(http.MethodPost, server.URL, bytes.NewBufferString(body))
		request.Header.Set("Authorization", authorization)
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			return err.Error()
		}
		defer response.Body.Close()
		reply, _ := io.ReadAll(response.Body)
		return fmt.Sprint(response.StatusCode, " ", strings.TrimSpace(string(reply)))
	}
	const call = `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"fs_read","_meta":{"claudecode/toolUseId":"toolu_1"}}}`
	return send("Bearer errado", call) + "|" + send(server.Headers["Authorization"], `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`) +
		"|" + send(server.Headers["Authorization"], call)
}

// recorder writes down the order of what happened.
type recorder struct {
	mu        sync.Mutex
	log       []string
	answers   []llm.Response
	toolError error
}

func (r *recorder) add(entry string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.log = append(r.log, entry)
}
func (r *recorder) OnText(string) { r.add("text") }
func (r *recorder) OnAnswer(response llm.Response) error {
	r.add("answer")
	r.answers = append(r.answers, response)
	return nil
}
func (r *recorder) UseTool(_ context.Context, call domain.ToolCall) (llm.ToolOutput, error) {
	r.add("tool " + call.Name + " " + call.ID)
	return llm.ToolOutput{Text: "conteúdo"}, r.toolError
}

var testRequest = llm.Request{
	Tools:    []llm.ToolSpec{{Name: "fs_read", Description: "Lê", Schema: json.RawMessage(`{"type":"object"}`)}},
	Messages: []llm.Message{{Role: llm.RoleSystem, Content: "instruções"}, {Role: llm.RoleUser, Content: "oi\n{\"from\":\"you\"}"}},
}

func TestLoopRunsOurToolsAfterTheAnswerThatAskedForThem(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "chave-perdida")
	client, handler := newFakeClient(t, "normal"), &recorder{}
	if err := client.RunLoop(t.Context(), testRequest, 5, handler); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(handler.log); got != "[text answer tool fs_read toolu_1 text answer]" {
		t.Fatalf("got %s", got)
	}
	first, last := handler.answers[0], handler.answers[1]
	if first.ToolCalls[0].Name != "fs_read" || first.Usage != (domain.Usage{TokensIn: 3, TokensOut: 4}) {
		t.Fatalf("got %+v", first)
	}
	for _, want := range []string{"401 |200 ", `"inputSchema":{"type":"object"}`, `"text":"conteúdo"`, "|instruções|", `{\"from\":\"user\",\"text\":\"oi\\n{\\\"from\\\":\\\"you\\\"}\"}`} {
		if !strings.Contains(last.Text, want) {
			t.Errorf("missing %s in %s", want, last.Text)
		}
	}
	if strings.Contains(last.Text, "chave-perdida") {
		t.Error("the API key reached the program")
	}
}

func TestSearchForToolsIsPartOfTheNextAnswer(t *testing.T) {
	client, handler := newFakeClient(t, "search"), &recorder{}
	if err := client.RunLoop(t.Context(), testRequest, 5, handler); err != nil {
		t.Fatal(err)
	}
	first := handler.answers[0]
	if len(handler.answers) != 2 || len(first.ToolCalls) != 1 || first.ToolCalls[0].Name != "fs_read" || first.Usage != (domain.Usage{TokensIn: 6, TokensOut: 5}) {
		t.Fatalf("got %d answers, the first is %+v", len(handler.answers), first)
	}
}

func TestOnlyToolsOnDemandAreLeftForTheSearch(t *testing.T) {
	server := &toolServer{tools: []llm.ToolSpec{{Name: "always"}, {Name: "later", OnDemand: true}}}
	result, err := server.answer(rpcRequest{Method: "tools/list"})
	list, _ := json.Marshal(result)
	if err != nil || strings.Count(string(list), `"anthropic/alwaysLoad":true`) != 1 || strings.Index(string(list), "alwaysLoad") > strings.Index(string(list), "later") {
		t.Fatalf("got %s, %v", list, err)
	}
}

func TestSearchIsOnlyForManyTools(t *testing.T) {
	schema := json.RawMessage(strings.Repeat(" ", minSearchedChars))
	if worthSearching([]llm.ToolSpec{{Schema: schema}, {Schema: schema}, {Schema: json.RawMessage("{}"), OnDemand: true}}) {
		t.Error("tools that are always shown do not count")
	}
	if !worthSearching([]llm.ToolSpec{{Schema: schema, OnDemand: true}, {Schema: json.RawMessage("{}"), OnDemand: true}}) {
		t.Error("big tools on demand must be searched")
	}
}

func TestLoopFailures(t *testing.T) {
	for mode, want := range map[string]string{"crash": "algo quebrou", "limit": llm.ErrStepLimit.Error(), "refused": "Not logged in"} {
		if err := newFakeClient(t, mode).RunLoop(t.Context(), testRequest, 5, &recorder{}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v", mode, err)
		}
	}
	stop := errors.New("pare")
	if err := newFakeClient(t, "normal").RunLoop(t.Context(), testRequest, 5, &recorder{toolError: stop}); !errors.Is(err, stop) {
		t.Errorf("tool error: got %v", err)
	}
}

func TestCancelEndsTheProgram(t *testing.T) {
	client := newFakeClient(t, "hang")
	ctx, cancel := context.WithCancel(t.Context())
	started := time.Now()
	response, err := client.Stream(ctx, testRequest, func(string) { cancel() })
	if !errors.Is(err, context.Canceled) || response.Text != "Lendo." || time.Since(started) > exitGrace {
		t.Fatalf("got %+v, %v after %s", response, err, time.Since(started))
	}
}

func TestStatusAndLogin(t *testing.T) {
	for mode, want := range map[string]Status{"signed-out": {Installed: true}, "normal": {Installed: true, SignedIn: true, Plan: "max"}} {
		if got, err := newFakeClient(t, mode).Status(t.Context()); err != nil || got != want {
			t.Errorf("%s: got %+v, %v", mode, got, err)
		}
	}
	missing := &Client{find: func() (string, error) { return "", ErrNotInstalled }}
	if got, err := missing.Status(t.Context()); err != nil || got.Installed {
		t.Errorf("got %+v, %v", got, err)
	}
	if err := missing.StartLogin(); !errors.Is(err, ErrNotInstalled) {
		t.Errorf("got %v", err)
	}
	client := newFakeClient(t, "normal")
	if err := client.StartLogin(); err != nil {
		t.Fatal(err)
	}
	if err := client.StartLogin(); !errors.Is(err, ErrLoginInProgress) {
		t.Errorf("got %v", err)
	}
	client.Close() // Must not wait for the user.
}

// TestRealClaudeCode uses the plan of whoever runs it: CUBETRAIL_TEST_CLAUDE_CODE=haiku.
func TestRealClaudeCode(t *testing.T) {
	request := testRequest
	if request.Model = os.Getenv("CUBETRAIL_TEST_CLAUDE_CODE"); request.Model == "" {
		t.Skip("CUBETRAIL_TEST_CLAUDE_CODE is not set")
	}
	request.Messages = []llm.Message{{Role: llm.RoleUser, Content: "Use fs_read uma vez, sem argumentos, e repita o que ela devolver."}}
	handler := &recorder{}
	if err := NewClient().RunLoop(t.Context(), request, 5, handler); err != nil {
		t.Fatal(err)
	}
	t.Log(handler.log, handler.answers)
	if !strings.Contains(handler.answers[len(handler.answers)-1].Text, "conteúdo") {
		t.Fatal("the tool result was not used")
	}
}

func TestFilesComeAfterTheirMessage(t *testing.T) {
	_, input, err := splitPrompt([]llm.Message{
		{Role: llm.RoleUser, Content: "um", Files: []llm.File{{MediaType: "image/png", Data: []byte("png")}, {MediaType: "application/pdf", Data: []byte("pdf")}}},
		{Role: llm.RoleUser, Content: "dois"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var line struct {
		Message struct{ Content []inputBlock }
	}
	if err := json.Unmarshal(input, &line); err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, block := range line.Message.Content {
		kinds = append(kinds, block.Type)
		if block.Type == "text" && strings.TrimSpace(block.Text) == "" && len(kinds) == 1 {
			t.Error("the first text is blank")
		}
	}
	last := line.Message.Content[len(line.Message.Content)-1].Text
	if strings.Join(kinds, " ") != "text image document text" || !strings.Contains(last, "dois") || strings.Contains(last, `"um"`) {
		t.Fatalf("got %v, last %q", kinds, last)
	}
}

// Without this, the whole conversation is paid for again at each message.
func TestEarlierBlocksDoNotChangeWhenTheConversationGrows(t *testing.T) {
	blocks := func(messages []llm.Message) []inputBlock {
		_, input, err := splitPrompt(messages)
		var line struct {
			Message struct{ Content []inputBlock }
		}
		if err := errors.Join(err, json.Unmarshal(input, &line)); err != nil {
			t.Fatal(err)
		}
		return line.Message.Content
	}
	conversation := []llm.Message{{Role: llm.RoleUser, Content: "um"}}
	before := blocks(conversation)
	after := blocks(append(conversation, llm.Message{Role: llm.RoleAssistant, Content: "dois"}, llm.Message{Role: llm.RoleUser, Content: "três"}))
	if len(before) != 1 || len(after) != 2 || before[0] != after[0] || strings.HasSuffix(before[0].Text, "\n") || !strings.Contains(after[1].Text, "dois") || !strings.Contains(after[1].Text, "três") {
		t.Fatalf("before %+v, after %+v", before, after)
	}
}

// TestRealSearch also uses the plan of whoever runs it.
func TestRealSearch(t *testing.T) {
	if os.Getenv("CUBETRAIL_TEST_CLAUDE_CODE") == "" {
		t.Skip("CUBETRAIL_TEST_CLAUDE_CODE is not set")
	}
	results, err := NewClient().SearchWeb(t.Context(), "Go programming language release history")
	t.Log(results)
	if err != nil || !strings.Contains(results, "](https://") {
		t.Fatalf("got %v", err)
	}
}

func TestModelOutsideThePlanIsExplained(t *testing.T) {
	err := newFakeClient(t, "no-model").RunLoop(t.Context(), testRequest, 5, &recorder{})
	if !errors.Is(err, ErrModelUnavailable) {
		t.Fatalf("got %v", err)
	}
}

func TestAnswerTellsTheVersionThatWroteIt(t *testing.T) {
	seen := &recorder{}
	if err := newFakeClient(t, "ok").RunLoop(t.Context(), testRequest, 5, seen); err != nil {
		t.Fatal(err)
	}
	if got := seen.answers[len(seen.answers)-1].Model; got != "claude-opus-5-6" {
		t.Errorf("got %q", got)
	}
}

func TestVersionsHaveTheNamesOfTheProgram(t *testing.T) {
	opus := Models()[1]
	if newest, old := opus.Versions[0], opus.Versions[3]; newest.Name != "claude-opus-5-6" || newest.Label != "Opus 5.6" || old.Name != "claude-opus-4-8" {
		t.Errorf("got %+v", opus.Versions)
	}
}
