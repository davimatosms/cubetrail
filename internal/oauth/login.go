package oauth

import (
	"context"
	"errors"
	"sync"
	"time"
)

const loginTimeout = 10 * time.Minute

var (
	// ErrLoginInProgress means that the browser is already waiting for the user.
	ErrLoginInProgress = errors.New("já existe um login aberto no navegador")

	errClosed = errors.New("o CubeTrail está fechando")
)

// Login runs one sign-in at a time in the background, while the user is in the browser.
// The zero value is ready to use.
type Login struct {
	mu      sync.Mutex
	closed  bool
	cancel  context.CancelFunc // Of the sign-in in progress, or nil.
	failure string
	running sync.WaitGroup
}

// Start returns at once. The result shows up in Status.
func (l *Login) Start(signIn func(context.Context) error) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return errClosed
	}
	if l.cancel != nil {
		return ErrLoginInProgress
	}
	ctx, cancel := context.WithTimeout(context.Background(), loginTimeout)
	l.cancel, l.failure = cancel, ""
	l.running.Go(func() {
		err := signIn(ctx)
		cancel()
		l.mu.Lock()
		defer l.mu.Unlock()
		l.cancel = nil
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			l.failure = "o login não foi concluído a tempo"
		case err != nil && !errors.Is(err, context.Canceled):
			l.failure = err.Error()
		}
	})
	return nil
}

// Status tells whether a sign-in is open, and why the last one failed.
func (l *Login) Status() (inProgress bool, failure string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.cancel != nil, l.failure
}

// Cancel gives up on a sign-in left open in the browser.
func (l *Login) Cancel() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cancel != nil {
		l.cancel()
	}
}

// Close cancels and waits. No other sign-in can start.
func (l *Login) Close() {
	l.mu.Lock()
	l.closed = true
	l.mu.Unlock()
	l.Cancel()
	l.running.Wait()
}
