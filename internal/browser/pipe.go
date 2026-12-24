package browser

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
)

var errClosed = errors.New("the browser was closed")

// pipe speaks the DevTools protocol through two private files, so that no other program of the
// computer can control the browser, as it could through a port.
type pipe struct {
	output  io.WriteCloser
	onEvent func(session, method string, params json.RawMessage)

	writing sync.Mutex
	mu      sync.Mutex
	next    int
	waiting map[int]chan reply
	ended   chan struct{}
}

type reply struct {
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func newPipe(input io.Reader, output io.WriteCloser, onEvent func(session, method string, params json.RawMessage)) *pipe {
	p := &pipe{output: output, onEvent: onEvent, waiting: map[int]chan reply{}, ended: make(chan struct{})}
	go p.read(input)
	return p
}

func (p *pipe) read(input io.Reader) {
	defer close(p.ended)
	reader := bufio.NewReaderSize(input, 1<<16)
	for {
		data, err := reader.ReadBytes(0)
		if err != nil {
			return
		}
		var message struct {
			reply
			ID      int             `json:"id"`
			Session string          `json:"sessionId"`
			Method  string          `json:"method"`
			Params  json.RawMessage `json:"params"`
		}
		if json.Unmarshal(data[:len(data)-1], &message) != nil {
			continue
		}
		if message.ID == 0 {
			p.onEvent(message.Session, message.Method, message.Params)
			continue
		}
		p.mu.Lock()
		waiting := p.waiting[message.ID]
		delete(p.waiting, message.ID)
		p.mu.Unlock()
		if waiting != nil {
			waiting <- message.reply
		}
	}
}

// send does not wait for the answer. It is safe inside onEvent.
func (p *pipe) send(session, method string, params any) (int, chan reply, error) {
	answer := make(chan reply, 1)
	p.mu.Lock()
	p.next++
	id := p.next
	p.waiting[id] = answer
	p.mu.Unlock()
	data, err := json.Marshal(struct {
		ID      int    `json:"id"`
		Session string `json:"sessionId,omitempty"`
		Method  string `json:"method"`
		Params  any    `json:"params,omitempty"`
	}{id, session, method, params})
	if err != nil {
		return 0, nil, err
	}
	p.writing.Lock()
	defer p.writing.Unlock()
	if _, err := p.output.Write(append(data, 0)); err != nil {
		return 0, nil, errClosed
	}
	return id, answer, nil
}

func (p *pipe) call(ctx context.Context, session, method string, params, result any) error {
	id, answer, err := p.send(session, method, params)
	if err != nil {
		return err
	}
	select {
	case got := <-answer:
		if got.Error != nil {
			return errors.New("browser: " + got.Error.Message)
		}
		if result == nil {
			return nil
		}
		return json.Unmarshal(got.Result, result)
	case <-p.ended:
		return errClosed
	case <-ctx.Done():
		p.mu.Lock()
		delete(p.waiting, id)
		p.mu.Unlock()
		return ctx.Err()
	}
}
