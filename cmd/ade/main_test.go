package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"regexp"
	"sync"
	"testing"
	"time"
)

var startupAddress = regexp.MustCompile(`http://127\.0\.0\.1:\d+/auth\?token=\w+`)

// lockedBuffer lets the test read the output while the server writes it.
type lockedBuffer struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (b *lockedBuffer) Write(data []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Write(data)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.String()
}

func startServer(t *testing.T, ctx context.Context, output io.Writer) <-chan error {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, []string{"-data-dir", t.TempDir(), "-port", "0"}, func(string) string { return "" }, nil, output)
	}()
	return done
}

func waitForStop(t *testing.T, done <-chan error) {
	t.Helper()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("run did not stop")
	}
}

func TestRunServesUntilCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	var output lockedBuffer
	done := startServer(t, ctx, &output)

	var address string
	for deadline := time.Now().Add(10 * time.Second); address == "" && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		address = startupAddress.FindString(output.String())
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Get(address)
	if err != nil {
		t.Fatalf("%v\n%s", err, output.String())
	}
	response.Body.Close()
	if response.StatusCode != http.StatusSeeOther {
		t.Fatalf("startup address answered %d", response.StatusCode)
	}

	cancel()
	waitForStop(t, done)
}

func TestRunStopsWhenCancelledDuringStartup(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	waitForStop(t, startServer(t, ctx, io.Discard))
}

func TestServerStopsWhenTheAppDies(t *testing.T) {
	input, app := io.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- run(t.Context(), []string{"-data-dir", t.TempDir(), "-port", "0", "-stop-with-input"}, func(string) string { return "" }, input, io.Discard)
	}()
	select {
	case err := <-done:
		t.Fatalf("stopped with the app open: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	app.Close()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the server stayed open")
	}
}
