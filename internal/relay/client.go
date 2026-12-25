package relay

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/coder/websocket"
)

const (
	firstRetry   = time.Second
	maxRetry     = time.Minute
	stableAfter  = time.Minute
	helloTimeout = 15 * time.Second
)

// ErrRefused ends the connection of a phone that the computer does not know.
var ErrRefused = errors.New("phone refused")

// CheckAddress accepts only HTTPS, except in the computer itself, where the relay is tested.
func CheckAddress(address string) error {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Host == "" || parsed.User != nil || (parsed.Path != "" && parsed.Path != "/") || parsed.RawQuery != "" || parsed.Fragment != "" {
		return errors.New("enter an address like https://phone.example.com")
	}
	ip := net.ParseIP(parsed.Hostname())
	isLocal := parsed.Hostname() == "localhost" || (ip != nil && ip.IsLoopback())
	if parsed.Scheme != "https" && (parsed.Scheme != "http" || !isLocal) {
		return errors.New("the address must start with https://")
	}
	return nil
}

// Phone is an open connection with a phone, still not proved.
type Phone struct {
	frames chan []byte
	send   func(kind byte, frame []byte) error
	ctx    context.Context
	cancel context.CancelFunc
}

// Handshake runs with the secret of the phone that says it is calling.
func (p *Phone) Handshake(secretOf func(phoneID string) ([]byte, error)) (string, *Channel, error) {
	ctx, cancel := context.WithTimeout(p.ctx, helloTimeout)
	defer cancel()
	var hello []byte
	select {
	case hello = <-p.frames:
	case <-ctx.Done():
		return "", nil, ctx.Err()
	}
	phoneID, _, err := SplitHello(hello)
	if err != nil {
		return "", nil, err
	}
	secret, err := secretOf(phoneID)
	if err != nil {
		return "", nil, err
	}
	channel, reply, err := Accept(hello, secret)
	if err != nil {
		return "", nil, err
	}
	return phoneID, channel, p.send(kindData, reply)
}

// Read returns the next sealed frame.
func (p *Phone) Read(ctx context.Context) ([]byte, error) {
	select {
	case frame := <-p.frames:
		return frame, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-p.ctx.Done():
		return nil, p.ctx.Err()
	}
}

// Write sends a sealed frame.
func (p *Phone) Write(frame []byte) error { return p.send(kindData, frame) }

// Client keeps the computer connected to the relay.
type Client struct {
	Address string
	Secret  string
	// Serve handles a phone until it returns. ErrRefused tells the phone to pair again.
	Serve func(ctx context.Context, phone *Phone) error
	// OnChange says whether the relay is connected.
	OnChange func(isConnected bool)
}

// Run connects, and connects again when the connection falls, until ctx ends.
func (c *Client) Run(ctx context.Context) {
	delay := firstRetry
	for ctx.Err() == nil {
		start := time.Now()
		_ = c.connect(ctx) // The interface shows that there is no connection.
		c.OnChange(false)
		if time.Since(start) > stableAfter {
			delay = firstRetry
		}
		select {
		case <-ctx.Done():
		case <-time.After(delay):
		}
		delay = min(delay*2, maxRetry)
	}
}

func (c *Client) connect(ctx context.Context) error {
	dialCtx, stopDialing := context.WithTimeout(ctx, writeTimeout)
	defer stopDialing()
	address, err := url.JoinPath(c.Address, "relay", "computer")
	if err != nil {
		return err
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	socket, response, err := websocket.Dial(dialCtx, address, &websocket.DialOptions{HTTPClient: client, HTTPHeader: http.Header{"Authorization": {"Bearer " + c.Secret}}})
	if response != nil && response.Body != nil {
		defer response.Body.Close()
	}
	if err != nil {
		return fmt.Errorf("connect to the relay: %w", err)
	}
	defer socket.CloseNow()
	socket.SetReadLimit(maxFrame + headerSize)
	c.OnChange(true)

	ctx, cancel := context.WithCancel(ctx)
	var serving sync.WaitGroup
	defer serving.Wait()
	defer cancel()
	go keepAlive(ctx, socket, cancel)

	phones := map[string]*Phone{}
	for {
		_, frame, err := socket.Read(ctx)
		if err != nil {
			return err
		}
		if len(frame) < headerSize {
			return errors.New("the relay sent an invalid frame")
		}
		connection, content := string(frame[1:headerSize]), frame[headerSize:]
		phone := phones[connection]
		switch {
		case frame[0] == kindOpen && phone == nil && len(phones) < maxPhonesPerRoom:
			phone = newPhone(ctx, socket, connection)
			phones[connection] = phone
			serving.Go(func() {
				defer phone.cancel()
				var reason []byte // Anything here means refused.
				if err := c.Serve(phone.ctx, phone); errors.Is(err, ErrRefused) {
					reason = []byte{1}
				}
				_ = phone.send(kindClose, reason)
			})
		case frame[0] == kindData && phone != nil:
			select {
			case phone.frames <- content:
			default:
				phone.cancel() // It sends more than the computer can read.
			}
		case frame[0] == kindClose && phone != nil:
			phone.cancel()
			delete(phones, connection)
		}
	}
}

func newPhone(ctx context.Context, socket *websocket.Conn, connection string) *Phone {
	ctx, cancel := context.WithCancel(ctx)
	return &Phone{frames: make(chan []byte, queuedFrames), ctx: ctx, cancel: cancel, send: func(kind byte, frame []byte) error {
		// Not the context of the phone: cancelling a write would close the connection of all of them.
		if ctx.Err() != nil && kind != kindClose {
			return ctx.Err()
		}
		return writeFrame(context.WithoutCancel(ctx), socket, append(append([]byte{kind}, connection...), frame...))
	}}
}

func keepAlive(ctx context.Context, socket *websocket.Conn, lost context.CancelFunc) {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if sendPing(ctx, socket) != nil {
				lost()
				return
			}
		}
	}
}
