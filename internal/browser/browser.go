// Package browser gives the agents a Chrome window with a profile of its own. The user sees
// it, and can use it at any time.
package browser

import (
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/webpage"

	programs "github.com/davimatosms/cubetrail/internal/process"
)

const (
	startTimeout  = 20 * time.Second
	actionTimeout = 30 * time.Second
	settleTime    = 700 * time.Millisecond
)

//go:embed page.js
var pageScript string

// ErrNotInstalled means that no supported browser was found.
var ErrNotInstalled = errors.New("install Google Chrome to let agents use a browser")

// ErrNoPage means that the conversation has nothing open.
var ErrNoPage = errors.New("no page is open in this conversation, use browser_open first")

// Page is what the agent reads.
type Page struct {
	Title    string   `json:"title"`
	URL      string   `json:"url"`
	Text     string   `json:"text"`
	Elements []string `json:"elements"` // Such as "[3] button: Save".
}

// Element is something the agent can use.
type Element struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
	Host string `json:"host"`
}

// Browser opens the window when it is first needed. Each conversation has its own tab.
type Browser struct {
	profile  string
	onChange func(threadID string)
	dialer   *net.Dialer // Only the tests change it, with headless.
	headless bool

	mu      sync.Mutex
	running *process
	closed  bool
}

type process struct {
	command *exec.Cmd
	pipe    *pipe
	proxy   *guardProxy
	files   []*os.File

	mu   sync.Mutex
	tabs map[string]*tab // By conversation.
}

type tab struct {
	target, session string
	url             string
}

// New keeps the profile in a folder. onChange tells that the page of a conversation changed.
func New(profile string, onChange func(threadID string)) *Browser {
	return &Browser{profile: profile, onChange: onChange, dialer: webpage.PublicDialer()}
}

// ErrNoWindows means that agents have no browser of their own on Windows yet.
var ErrNoWindows = errors.New("the browser of the agents does not work on Windows yet, read the page instead")

func findChrome() (string, error) {
	// shortcut: Go cannot hand the control pipes to a child on Windows, use named pipes if people ask.
	if runtime.GOOS == "windows" {
		return "", ErrNoWindows
	}
	for _, place := range []string{
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", "/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
		"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser", "/Applications/Chromium.app/Contents/MacOS/Chromium",
	} {
		if _, err := os.Stat(place); err == nil {
			return place, nil
		}
	}
	for _, name := range []string{"google-chrome", "chromium", "microsoft-edge"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", ErrNotInstalled
}

func (b *Browser) start(ctx context.Context) (*process, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil, errClosed
	}
	if b.running != nil {
		select {
		case <-b.running.pipe.ended:
			b.running = nil
		default:
			return b.running, nil
		}
	}
	program, err := findChrome()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(b.profile, 0o700); err != nil {
		return nil, fmt.Errorf("prepare the browser: %w", err)
	}
	proxy, err := startProxy(b.dialer)
	if err != nil {
		return nil, fmt.Errorf("prepare the browser: %w", err)
	}
	commandsIn, commandsOut, err := os.Pipe()
	if err != nil {
		proxy.close()
		return nil, err
	}
	answersIn, answersOut, err := os.Pipe()
	if err != nil {
		proxy.close()
		return nil, errors.Join(err, commandsIn.Close(), commandsOut.Close())
	}
	arguments := []string{
		"--remote-debugging-pipe", "--user-data-dir=" + b.profile, "--no-first-run", "--no-default-browser-check", "--disable-sync",
		"--disable-background-networking", "--proxy-server=http://" + proxy.addr,
		// Without these, this computer and direct video connections would skip the proxy.
		"--proxy-bypass-list=<-loopback>", "--force-webrtc-ip-handling-policy=disable_non_proxied_udp",
	}
	if b.headless {
		arguments = append(arguments, "--headless=new")
	}
	command := exec.Command(program, append(arguments, "about:blank")...)
	command.ExtraFiles = []*os.File{commandsIn, answersOut} // They become the files 3 and 4.
	programs.Group(command)
	if err := command.Start(); err != nil {
		proxy.close()
		return nil, errors.Join(fmt.Errorf("open the browser: %w", err), commandsIn.Close(), commandsOut.Close(), answersIn.Close(), answersOut.Close())
	}
	_, _ = commandsIn.Close(), answersOut.Close()
	started := &process{command: command, proxy: proxy, files: []*os.File{commandsOut, answersIn}, tabs: map[string]*tab{}}
	started.pipe = newPipe(answersIn, commandsOut, func(session, method string, params json.RawMessage) { b.handle(started, session, method, params) })
	go func() {
		_ = command.Wait()
		proxy.close()
		<-started.pipe.ended
		started.mu.Lock()
		threads := make([]string, 0, len(started.tabs))
		for thread := range started.tabs {
			threads = append(threads, thread)
		}
		clear(started.tabs)
		started.mu.Unlock()
		for _, thread := range threads {
			b.onChange(thread)
		}
	}()
	ctx, cancel := context.WithTimeout(ctx, startTimeout)
	defer cancel()
	if err := errors.Join(
		started.pipe.call(ctx, "", "Target.setDiscoverTargets", map[string]any{"discover": true}, nil),
		started.pipe.call(ctx, "", "Browser.setDownloadBehavior", map[string]any{"behavior": "deny"}, nil),
	); err != nil {
		started.kill()
		return nil, fmt.Errorf("open the browser: %w", err)
	}
	b.running = started
	return started, nil
}

func (p *process) kill() {
	_ = programs.Kill(p.command)
	for _, file := range p.files {
		_ = file.Close()
	}
}

// handle runs while messages are read, so it must not wait for an answer.
func (b *Browser) handle(p *process, session, method string, params json.RawMessage) {
	switch method {
	case "Page.javascriptDialogOpening": // It would stop the page until someone answers.
		_, _, _ = p.pipe.send(session, "Page.handleJavaScriptDialog", map[string]any{"accept": false})
	case "Target.targetInfoChanged", "Target.targetDestroyed":
		var event struct {
			TargetID   string `json:"targetId"`
			TargetInfo struct {
				TargetID string `json:"targetId"`
				URL      string `json:"url"`
			} `json:"targetInfo"`
		}
		if json.Unmarshal(params, &event) != nil {
			return
		}
		p.mu.Lock()
		var changed string
		for thread, open := range p.tabs {
			if method == "Target.targetDestroyed" && open.target == event.TargetID {
				delete(p.tabs, thread)
				changed = thread
			} else if open.target == event.TargetInfo.TargetID && open.url != event.TargetInfo.URL {
				open.url = event.TargetInfo.URL
				changed = thread
			}
		}
		p.mu.Unlock()
		if changed != "" {
			go b.onChange(changed)
		}
	}
}

// tabOf returns the open tab of a conversation.
func (b *Browser) tabOf(threadID string) (*process, tab, error) {
	b.mu.Lock()
	running := b.running
	b.mu.Unlock()
	if running == nil {
		return nil, tab{}, ErrNoPage
	}
	running.mu.Lock()
	defer running.mu.Unlock()
	open := running.tabs[threadID]
	if open == nil {
		return nil, tab{}, ErrNoPage
	}
	return running, *open, nil
}

// Address returns what the conversation has open, or "".
func (b *Browser) Address(threadID string) string {
	_, open, err := b.tabOf(threadID)
	if err != nil {
		return ""
	}
	return open.url
}

// Open goes to an address, in the tab of the conversation.
func (b *Browser) Open(ctx context.Context, threadID string, address *url.URL) (Page, error) {
	ctx, cancel := context.WithTimeout(ctx, startTimeout+actionTimeout)
	defer cancel()
	running, open, err := b.tabOf(threadID)
	if errors.Is(err, ErrNoPage) {
		if running, open, err = b.newTab(ctx, threadID); err != nil {
			return Page{}, err
		}
	}
	if err != nil {
		return Page{}, err
	}
	var result struct {
		ErrorText string `json:"errorText"`
	}
	if err := running.pipe.call(ctx, open.session, "Page.navigate", map[string]any{"url": address.String()}, &result); err != nil {
		return Page{}, err
	}
	if result.ErrorText != "" {
		return Page{}, fmt.Errorf("the page did not open: %s", result.ErrorText)
	}
	return b.Read(ctx, threadID)
}

func (b *Browser) newTab(ctx context.Context, threadID string) (*process, tab, error) {
	running, err := b.start(ctx)
	if err != nil {
		return nil, tab{}, err
	}
	var target struct {
		TargetID string `json:"targetId"`
	}
	if err := running.pipe.call(ctx, "", "Target.createTarget", map[string]any{"url": "about:blank"}, &target); err != nil {
		return nil, tab{}, err
	}
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	if err := running.pipe.call(ctx, "", "Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}, &attached); err != nil {
		return nil, tab{}, err
	}
	if err := running.pipe.call(ctx, attached.SessionID, "Page.enable", nil, nil); err != nil {
		return nil, tab{}, err
	}
	open := &tab{target: target.TargetID, session: attached.SessionID}
	running.mu.Lock()
	running.tabs[threadID] = open
	running.mu.Unlock()
	return running, *open, nil
}

// evaluate runs an expression where only our script lives. Each document gets a new world, so
// the numbers of the elements of an old page never match the new one.
func (b *Browser) evaluate(ctx context.Context, threadID, expression string, result any) error {
	running, open, err := b.tabOf(threadID)
	if err != nil {
		return err
	}
	var tree struct {
		FrameTree struct {
			Frame struct {
				ID string `json:"id"`
			} `json:"frame"`
		} `json:"frameTree"`
	}
	if err := running.pipe.call(ctx, open.session, "Page.getFrameTree", nil, &tree); err != nil {
		return err
	}
	var world struct {
		ID int `json:"executionContextId"`
	}
	if err := running.pipe.call(ctx, open.session, "Page.createIsolatedWorld", map[string]any{"frameId": tree.FrameTree.Frame.ID, "worldName": "cubetrail"}, &world); err != nil {
		return err
	}
	var answer struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		Exception *struct {
			Text string `json:"text"`
		} `json:"exceptionDetails"`
	}
	script := "globalThis.cubetrail || " + trimScript(pageScript) + ";\n" + expression
	if err := running.pipe.call(ctx, open.session, "Runtime.evaluate", map[string]any{"expression": script, "contextId": world.ID, "returnByValue": true, "awaitPromise": true}, &answer); err != nil {
		return err
	}
	if answer.Exception != nil {
		return errors.New("the page changed, read it again")
	}
	if result == nil || len(answer.Result.Value) == 0 {
		return nil
	}
	return json.Unmarshal(answer.Result.Value, result)
}

// Read waits for the page to settle and returns its text and what can be used in it.
func (b *Browser) Read(ctx context.Context, threadID string) (Page, error) {
	ctx, cancel := context.WithTimeout(ctx, actionTimeout)
	defer cancel()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
		if err := pause(ctx, settleTime); err != nil {
			return Page{}, err
		}
		var state string
		if err := b.evaluate(ctx, threadID, "document.readyState", &state); err != nil && (errors.Is(err, ErrNoPage) || errors.Is(err, errClosed)) {
			return Page{}, err
		}
		if state == "complete" {
			break
		}
	}
	var page Page
	err := b.evaluate(ctx, threadID, "cubetrail.read()", &page)
	return page, err
}

// Find describes an element of the last reading.
func (b *Browser) Find(ctx context.Context, threadID string, number int) (Element, error) {
	ctx, cancel := context.WithTimeout(ctx, actionTimeout)
	defer cancel()
	var found *Element
	if err := b.evaluate(ctx, threadID, fmt.Sprintf("cubetrail.find(%d)", number), &found); err != nil {
		return Element{}, err
	}
	if found == nil {
		return Element{}, fmt.Errorf("there is no element %d now, read the page again", number)
	}
	return *found, nil
}

// same makes sure that the page still has what the user approved.
func (b *Browser) same(ctx context.Context, threadID string, number int, approved Element) error {
	current, err := b.Find(ctx, threadID, number)
	if err != nil {
		return err
	}
	if current != approved {
		return errors.New("the page changed after the approval, read it again")
	}
	return nil
}

// Click uses the mouse, as a person would.
func (b *Browser) Click(ctx context.Context, threadID string, number int, approved Element) (Page, error) {
	ctx, cancel := context.WithTimeout(ctx, actionTimeout)
	defer cancel()
	if err := b.same(ctx, threadID, number, approved); err != nil {
		return Page{}, err
	}
	var target struct {
		X, Y    float64
		Covered bool
	}
	if err := b.evaluate(ctx, threadID, fmt.Sprintf("cubetrail.target(%d)", number), &target); err != nil {
		return Page{}, err
	}
	if target.Covered {
		return Page{}, errors.New("something in the page covers this element")
	}
	running, open, err := b.tabOf(threadID)
	if err != nil {
		return Page{}, err
	}
	for _, kind := range []string{"mousePressed", "mouseReleased"} {
		event := map[string]any{"type": kind, "x": target.X, "y": target.Y, "button": "left", "clickCount": 1}
		if err := running.pipe.call(ctx, open.session, "Input.dispatchMouseEvent", event, nil); err != nil {
			return Page{}, err
		}
	}
	return b.Read(ctx, threadID)
}

// Type replaces the text of a field, or picks an option of a choice.
func (b *Browser) Type(ctx context.Context, threadID string, number int, approved Element, text string) (Page, error) {
	ctx, cancel := context.WithTimeout(ctx, actionTimeout)
	defer cancel()
	if err := b.same(ctx, threadID, number, approved); err != nil {
		return Page{}, err
	}
	if approved.Kind == "choice" {
		encoded, _ := json.Marshal(text)
		var options []string
		if err := b.evaluate(ctx, threadID, fmt.Sprintf("cubetrail.choose(%d, %s)", number, encoded), &options); err != nil {
			return Page{}, err
		}
		if options != nil {
			return Page{}, fmt.Errorf("there is no such option. The options are %q", options)
		}
		return b.Read(ctx, threadID)
	}
	var isReady bool
	if err := b.evaluate(ctx, threadID, fmt.Sprintf("cubetrail.prepareTyping(%d)", number), &isReady); err != nil {
		return Page{}, err
	}
	if !isReady {
		return Page{}, errors.New("this field does not accept typing, click it and read the page again, or let the user do it")
	}
	running, open, err := b.tabOf(threadID)
	if err != nil {
		return Page{}, err
	}
	if err := running.pipe.call(ctx, open.session, "Input.insertText", map[string]any{"text": text}, nil); err != nil {
		return Page{}, err
	}
	return b.Read(ctx, threadID)
}

// Screenshot returns what is visible, as a PNG.
func (b *Browser) Screenshot(ctx context.Context, threadID string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, actionTimeout)
	defer cancel()
	running, open, err := b.tabOf(threadID)
	if err != nil {
		return nil, err
	}
	var picture struct {
		Data string `json:"data"`
	}
	if err := running.pipe.call(ctx, open.session, "Page.captureScreenshot", map[string]any{"format": "png"}, &picture); err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(picture.Data)
}

// Show brings the tab to the front.
func (b *Browser) Show(ctx context.Context, threadID string) error {
	running, open, err := b.tabOf(threadID)
	if err != nil {
		return err
	}
	return running.pipe.call(ctx, open.session, "Page.bringToFront", nil, nil)
}

// CloseTab ends what a conversation has open.
func (b *Browser) CloseTab(ctx context.Context, threadID string) error {
	running, open, err := b.tabOf(threadID)
	if errors.Is(err, ErrNoPage) {
		return nil
	}
	return running.pipe.call(ctx, "", "Target.closeTarget", map[string]any{"targetId": open.target}, nil)
}

// Close ends the browser. The profile keeps the sign-ins for the next time.
func (b *Browser) Close() {
	b.mu.Lock()
	running := b.running
	b.closed, b.running = true, nil
	b.mu.Unlock()
	if running == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if running.pipe.call(ctx, "", "Browser.close", nil, nil) == nil {
		select {
		case <-running.pipe.ended:
		case <-ctx.Done():
		}
	}
	running.kill()
}

func pause(ctx context.Context, duration time.Duration) error {
	select {
	case <-time.After(duration):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// trimScript leaves one expression, without the comment and the last semicolon.
func trimScript(script string) string {
	for index := range script {
		if script[index] == '(' && index > 0 && script[index-1] == '\n' {
			script = script[index:]
			break
		}
	}
	for len(script) > 0 && (script[len(script)-1] == '\n' || script[len(script)-1] == ';') {
		script = script[:len(script)-1]
	}
	return script
}
