package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	maxErrorBodyBytes = 64 << 10
	maxEventBytes     = 8 << 20
	maxErrorRunes     = 500
)

// postForStream sends a JSON body and returns the open response body of a successful call.
// secret is removed from any error text, because some providers echo the key back.
func postForStream(ctx context.Context, client *http.Client, url string, headers map[string]string, secret string, body any) (io.ReadCloser, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("montar pedido ao provedor: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("montar pedido ao provedor: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "text/event-stream")
	for name, value := range headers {
		request.Header.Set(name, value)
	}

	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("conectar ao provedor: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		defer response.Body.Close()
		content, _ := io.ReadAll(io.LimitReader(response.Body, maxErrorBodyBytes))
		return nil, NewAPIError(response.StatusCode, content, secret)
	}
	return response.Body, nil
}

// NewHTTPClient returns the client for provider requests. It refuses redirects, because Go
// would resend headers such as X-Api-Key to the new address.
func NewHTTPClient() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

// NewAPIError reads the explanation in the body of a refused request.
func NewAPIError(statusCode int, body []byte, secret string) *APIError {
	return &APIError{StatusCode: statusCode, Message: cleanErrorMessage(errorMessage(body), secret)}
}

// errorMessage reads {"error": {"message": "..."}} and {"error": "..."}, or returns the raw text.
func errorMessage(body []byte) string {
	var envelope struct {
		Error json.RawMessage `json:"error"`
	}
	if json.Unmarshal(body, &envelope) == nil && len(envelope.Error) > 0 {
		var detail struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(envelope.Error, &detail) == nil && detail.Message != "" {
			return detail.Message
		}
		var text string
		if json.Unmarshal(envelope.Error, &text) == nil && text != "" {
			return text
		}
	}
	return string(body)
}

func cleanErrorMessage(message, secret string) string {
	if secret != "" {
		message = strings.ReplaceAll(message, secret, "[oculto]")
	}
	message = strings.TrimSpace(message)
	if runes := []rune(message); len(runes) > maxErrorRunes {
		message = string(runes[:maxErrorRunes]) + "…"
	}
	return message
}

// readServerSentEvents calls onData with the data of each event until the stream ends.
func readServerSentEvents(stream io.Reader, onData func(data []byte) error) error {
	scanner := bufio.NewScanner(stream)
	scanner.Buffer(make([]byte, 0, 64<<10), maxEventBytes)
	var data []byte
	flush := func() error {
		if len(data) == 0 {
			return nil
		}
		event := data
		data = nil
		return onData(event)
	}
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			if err := flush(); err != nil {
				return err
			}
			continue
		}
		if value, ok := bytes.CutPrefix(line, []byte("data:")); ok {
			if data != nil {
				data = append(data, '\n')
			}
			data = append(data, bytes.TrimPrefix(value, []byte(" "))...)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("ler resposta do provedor: %w", err)
	}
	return flush()
}
