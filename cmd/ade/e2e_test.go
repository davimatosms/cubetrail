package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// fakeOllama answers as a model that follows a script: it edits a file when asked, and
// never finishes when told to wait.
func fakeOllama(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/version", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `{"version":"1"}`) })
	mux.HandleFunc("GET /api/tags", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `{"models":[{"name":"roteiro"}]}`) })
	mux.HandleFunc("POST /v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Messages []struct{ Role, Content string }
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			return
		}
		last := request.Messages[len(request.Messages)-1]
		w.Header().Set("Content-Type", "text/event-stream")
		send := func(chunk string) {
			fmt.Fprintf(w, "data: %s\n\n", chunk)
			w.(http.Flusher).Flush()
		}
		switch {
		case last.Role == "tool":
			send(`{"choices":[{"delta":{"content":"Pronto."},"finish_reason":"stop"}]}`)
		case strings.Contains(last.Content, "espere"):
			send(`{"choices":[{"delta":{"content":"Pensando"}}]}`)
			<-r.Context().Done()
			return
		default:
			send(`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"c1","type":"function","function":{"name":"fs_edit","arguments":"{\"path\":\"nota.txt\",\"old_text\":\"antes\",\"new_text\":\"depois\"}"}}]},"finish_reason":"tool_calls"}]}`)
		}
		send(`{"choices":[],"usage":{"prompt_tokens":10,"completion_tokens":2}}`)
		send("[DONE]")
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

// app is the real program, running as the user would run it.
type app struct {
	input   io.Closer
	reader  io.Closer // The end of the output that belongs to whoever opened the program.
	drained chan struct{}
	t       *testing.T
	process *exec.Cmd
	output  *lockedBuffer
	address string
	token   string
	socket  *websocket.Conn
}

var sessionAddress = regexp.MustCompile(`(http://127\.0\.0\.1:\d+)/auth\?token=(\w+)`)

func startApp(t *testing.T, binary, dataDir, ollamaURL string) *app {
	t.Helper()
	a := &app{t: t, process: exec.Command(binary, "-data-dir", dataDir, "-port", "0", "-stop-with-input"), output: &lockedBuffer{}, drained: make(chan struct{})}
	a.process.Env = append(os.Environ(), "CUBETRAIL_OLLAMA_URL="+ollamaURL)
	reader, err := a.process.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	a.reader, a.process.Stderr = reader, a.process.Stdout
	input, err := a.process.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	a.input = input
	if err := a.process.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.process.Process.Kill() }) // Does nothing after a normal end.
	go func() {
		defer close(a.drained)
		_, _ = io.Copy(a.output, reader)
	}()
	for deadline := time.Now().Add(10 * time.Second); a.address == ""; time.Sleep(10 * time.Millisecond) {
		if found := sessionAddress.FindStringSubmatch(a.output.String()); found != nil {
			a.address, a.token = found[1], found[2]
		} else if time.Now().After(deadline) {
			t.Fatalf("the program did not start:\n%s", a.output)
		}
	}
	socket, _, err := websocket.Dial(t.Context(), a.address+"/api/ws", &websocket.DialOptions{HTTPHeader: http.Header{"Authorization": {"Bearer " + a.token}}})
	if err != nil {
		t.Fatal(err)
	}
	a.socket = socket
	return a
}

// stop asks the program to quit and checks that it ends well.
func (a *app) stop() {
	a.t.Helper()
	ask := func() error { return a.process.Process.Signal(syscall.SIGTERM) }
	if runtime.GOOS == "windows" {
		ask = a.input.Close // Windows has no such signal.
	}
	if err := ask(); err != nil {
		a.t.Fatal(err)
	}
	a.waitEnd()
}

// waitEnd checks that the program ends well.
func (a *app) waitEnd() {
	a.t.Helper()
	ended := make(chan error, 1)
	go func() {
		<-a.drained
		ended <- a.process.Wait()
	}()
	select {
	case err := <-ended:
		if err != nil {
			a.t.Fatalf("%v\n%s", err, a.output)
		}
	case <-time.After(15 * time.Second):
		a.t.Fatal("the program did not stop")
	}
}

func (a *app) call(method, path, body string) map[string]any {
	a.t.Helper()
	request, err := http.NewRequestWithContext(a.t.Context(), method, a.address+path, strings.NewReader(body))
	if err != nil {
		a.t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+a.token)
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		a.t.Fatal(err)
	}
	defer response.Body.Close()
	content, _ := io.ReadAll(response.Body)
	if response.StatusCode >= 300 {
		a.t.Fatalf("%s %s: %d %s", method, path, response.StatusCode, content)
	}
	var decoded map[string]any
	if len(content) > 0 && json.Unmarshal(content, &decoded) != nil {
		a.t.Fatalf("%s %s: not JSON: %s", method, path, content)
	}
	return decoded
}

func (a *app) send(kind, threadID, payload string) {
	a.t.Helper()
	command := fmt.Sprintf(`{"type":%q,"thread_id":%q,"payload":%s}`, kind, threadID, payload)
	if err := a.socket.Write(a.t.Context(), websocket.MessageText, []byte(command)); err != nil {
		a.t.Fatal(err)
	}
}

// waitFor skips events until one of the kind arrives, and returns its payload.
func (a *app) waitFor(kind string) map[string]any {
	a.t.Helper()
	ctx, cancel := context.WithTimeout(a.t.Context(), 15*time.Second)
	defer cancel()
	for {
		_, encoded, err := a.socket.Read(ctx)
		if err != nil {
			a.t.Fatalf("waiting for %s: %v\n%s", kind, err, a.output)
		}
		var event struct {
			Type    string         `json:"type"`
			Payload map[string]any `json:"payload"`
		}
		if err := json.Unmarshal(encoded, &event); err != nil {
			a.t.Fatal(err)
		}
		if event.Type == kind {
			return event.Payload
		}
		if event.Type == "agent.error" || event.Type == "command.error" {
			a.t.Fatalf("waiting for %s: %s", kind, encoded)
		}
	}
}

// history describes the messages of a thread, such as "user:complete".
func (a *app) history(threadID string) string {
	a.t.Helper()
	var steps []string
	for _, message := range a.call("GET", "/api/threads/"+threadID+"/messages", "")["messages"].([]any) {
		fields := message.(map[string]any)
		steps = append(steps, fmt.Sprintf("%s:%s", fields["role"], fields["status"]))
	}
	return strings.Join(steps, " ")
}

// buildApp compiles the program and returns where it is.
func buildApp(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("compiles the program")
	}
	binary := filepath.Join(t.TempDir(), "ade")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	return binary
}

// TestKeepsTheAnswerWhenTheWindowDies closes the output before the input, as a window that is killed does.
func TestKeepsTheAnswerWhenTheWindowDies(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no SIGPIPE")
	}
	binary, model, dataDir := buildApp(t), fakeOllama(t), t.TempDir()
	a := startApp(t, binary, dataDir, model.URL)
	a.call("PATCH", "/api/settings", fmt.Sprintf(`{"project_dir":%q,"simple_model":{"provider":"ollama","model":"roteiro"},"complex_model":{"provider":"ollama","model":"roteiro"},"notifications":{"needs_approval":false,"failure":false,"schedule_done":false}}`, t.TempDir()))
	coder := a.call("POST", "/api/agents", `{"name":"Coder","role":"Writes code","color":"blue","accessory":"headphones"}`)["id"].(string)
	threadID := a.call("POST", "/api/threads", fmt.Sprintf(`{"agent_id":%q,"title":"Teste"}`, coder))["id"].(string)
	a.send("user.message", threadID, `{"content":"Pense e espere"}`)
	a.waitFor("message.delta")
	for _, end := range []io.Closer{a.reader, a.input} {
		if err := end.Close(); err != nil {
			t.Fatal(err)
		}
	}
	a.waitEnd()

	a = startApp(t, binary, dataDir, model.URL)
	messages := a.call("GET", "/api/threads/"+threadID+"/messages", "")["messages"].([]any)
	last := messages[len(messages)-1].(map[string]any)
	if last["role"] != "agent" || last["status"] != "stopped" || last["content"] != "Pensando" {
		t.Errorf("got %v", last)
	}
	a.stop()
}

func TestWholeProgram(t *testing.T) {
	binary := buildApp(t)
	model, dataDir, project := fakeOllama(t), t.TempDir(), t.TempDir()
	note := filepath.Join(project, "nota.txt")
	reset := func() {
		if err := os.WriteFile(note, []byte("antes\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	reset()
	content := func() string {
		data, err := os.ReadFile(note)
		if err != nil {
			t.Fatal(err)
		}
		return string(bytes.TrimSpace(data))
	}

	a := startApp(t, binary, dataDir, model.URL)
	// The notifications of the test would appear on the screen of the developer, and the automatic
	// model would spend the plan of the developer.
	a.call("PATCH", "/api/settings", fmt.Sprintf(`{"project_dir":%q,"simple_model":{"provider":"ollama","model":"roteiro"},"complex_model":{"provider":"ollama","model":"roteiro"},"notifications":{"needs_approval":false,"failure":false,"schedule_done":false}}`, project))
	if agents := a.call("GET", "/api/agents", "")["agents"].([]any); len(agents) != 0 {
		t.Fatalf("a new user starts with %d agents", len(agents))
	}
	coder := a.call("POST", "/api/agents", `{"name":"Coder","role":"Writes code","color":"blue","accessory":"headphones"}`)["id"].(string)
	newThread := func(title string) string {
		return a.call("POST", "/api/threads", fmt.Sprintf(`{"agent_id":%q,"title":%q}`, coder, title))["id"].(string)
	}
	threadID := newThread("Teste")

	// A tool only changes the file after the approval.
	a.send("user.message", threadID, `{"content":"Altere a nota, por favor"}`)
	approval := a.waitFor("approval.required")
	if content() != "antes" {
		t.Fatal("the file changed before the approval")
	}
	a.send("approval.decision", threadID, fmt.Sprintf(`{"approval_id":%q,"decision":"approved"}`, approval["id"]))
	a.waitFor("tool.result")
	a.waitFor("message.end")
	if content() != "depois" {
		t.Fatalf("the approved change was not made: %q", content())
	}

	// Stopping keeps what was already written.
	stopped := newThread("Parada")
	a.send("user.message", stopped, `{"content":"Pense e espere"}`)
	a.waitFor("message.delta")
	a.send("thread.stop", stopped, `{}`)
	if end := a.waitFor("message.end"); end["status"] != "stopped" {
		t.Fatalf("got %v", end)
	}

	// The program closes with an answer in progress and an approval waiting.
	reset()
	waiting := newThread("Aberta")
	a.send("user.message", waiting, `{"content":"Altere a nota de novo, por favor"}`)
	a.waitFor("approval.required")
	a.stop()
	if content() != "antes" {
		t.Fatal("closing the program made a change nobody approved")
	}

	a = startApp(t, binary, dataDir, model.URL)
	if got := a.history(threadID); got != "user:complete agent:complete tool:complete agent:complete" {
		t.Errorf("history after the restart: %s", got)
	}
	if got := a.history(stopped); got != "user:complete agent:stopped" {
		t.Errorf("stopped history: %s", got)
	}
	if pending := a.call("GET", "/api/approvals", "")["approvals"].([]any); len(pending) != 0 {
		t.Errorf("an old approval still waits: %v", pending)
	}
	// The interrupted thread can continue.
	a.send("user.message", waiting, `{"content":"Pense e espere"}`)
	a.waitFor("message.delta")
	a.stop()
}
