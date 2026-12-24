// Package ollama manages the program that runs models on the user's computer.
package ollama

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

const (
	// DownloadPage is the official installer. The user finishes the installation there, so
	// the system checks the signature of what is installed.
	DownloadPage = "https://ollama.com/download"

	statusTimeout = 3 * time.Second
	maxReplyBytes = 8 << 20
)

// ErrUnavailable means that Ollama did not answer.
var ErrUnavailable = errors.New("Ollama is not responding, open Ollama and try again")

// State says whether models can run on this computer.
type State string

const (
	NotInstalled State = "not_installed"
	Stopped      State = "stopped"
	Ready        State = "ready"
)

// Status describes the installation.
type Status struct {
	State   State  `json:"state"`
	Version string `json:"version,omitempty"`
}

// Model is one installed model.
type Model struct {
	Name          string `json:"name"`
	SizeBytes     int64  `json:"size_bytes"`
	ParameterSize string `json:"parameter_size"`
}

// Client talks to the local server.
type Client struct {
	baseURL string
	http    *http.Client
	// isInstalled looks for the program when the server does not answer.
	isInstalled func() bool
}

// NewClient expects a base URL such as "http://127.0.0.1:11434".
func NewClient(baseURL string) *Client {
	return &Client{baseURL: baseURL, http: &http.Client{}, isInstalled: isInstalled}
}

// isInstalled also checks the usual places, because apps started from the Finder do not
// inherit the PATH of the terminal.
func isInstalled() bool {
	if _, err := exec.LookPath("ollama"); err == nil {
		return true
	}
	places := []string{"/opt/homebrew/bin/ollama", "/usr/local/bin/ollama", "/Applications/Ollama.app"}
	if home, err := os.UserHomeDir(); err == nil {
		places = append(places, filepath.Join(home, "Applications", "Ollama.app"))
	}
	for _, place := range places {
		if _, err := os.Stat(place); err == nil {
			return true
		}
	}
	return false
}

// Status never fails: not answering is one of the states.
func (c *Client) Status(ctx context.Context) Status {
	ctx, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()
	var reply struct {
		Version string `json:"version"`
	}
	if err := c.call(ctx, http.MethodGet, "/api/version", nil, &reply); err == nil {
		return Status{State: Ready, Version: reply.Version}
	}
	if c.isInstalled() {
		return Status{State: Stopped}
	}
	return Status{State: NotInstalled}
}

// Models lists what is installed, the most recently changed first.
func (c *Client) Models(ctx context.Context) ([]Model, error) {
	var reply struct {
		Models []struct {
			Name    string `json:"name"`
			Size    int64  `json:"size"`
			Details struct {
				ParameterSize string `json:"parameter_size"`
			} `json:"details"`
		} `json:"models"`
	}
	if err := c.call(ctx, http.MethodGet, "/api/tags", nil, &reply); err != nil {
		return nil, err
	}
	models := []Model{}
	for _, model := range reply.Models {
		models = append(models, Model{Name: model.Name, SizeBytes: model.Size, ParameterSize: model.Details.ParameterSize})
	}
	return models, nil
}

// SeesImages says whether an installed model opens images.
func (c *Client) SeesImages(ctx context.Context, model string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()
	var reply struct {
		Capabilities []string `json:"capabilities"`
	}
	if err := c.call(ctx, http.MethodPost, "/api/show", map[string]string{"model": model}, &reply); err != nil {
		return false, err
	}
	return slices.Contains(reply.Capabilities, "vision"), nil
}

// ContextWindow returns how many tokens fit in a model. Ollama chooses it when loading, by the
// memory of the computer, and it is usually much less than the model supports. What does not
// fit is dropped without an error.
func (c *Client) ContextWindow(ctx context.Context, model string) (int, error) {
	if size, err := c.loadedContext(ctx, model); size > 0 || err != nil {
		return size, err
	}
	// Without a prompt, this only loads the model, which the next call would do anyway.
	if err := c.call(ctx, http.MethodPost, "/api/generate", map[string]any{"model": model, "stream": false}, nil); err != nil {
		return 0, err
	}
	size, err := c.loadedContext(ctx, model)
	if size == 0 && err == nil {
		err = fmt.Errorf("Ollama did not say the context of %s", model)
	}
	return size, err
}

// loadedContext returns 0 when the model is not in memory.
func (c *Client) loadedContext(ctx context.Context, model string) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()
	var reply struct {
		Models []struct {
			Name          string `json:"name"`
			ContextLength int    `json:"context_length"`
		} `json:"models"`
	}
	if err := c.call(ctx, http.MethodGet, "/api/ps", nil, &reply); err != nil {
		return 0, err
	}
	for _, loaded := range reply.Models {
		if loaded.Name == model || loaded.Name == model+":latest" {
			return loaded.ContextLength, nil
		}
	}
	return 0, nil
}

// Delete removes a model from the disk.
func (c *Client) Delete(ctx context.Context, model string) error {
	return c.call(ctx, http.MethodDelete, "/api/delete", map[string]string{"model": model}, nil)
}

// pull downloads a model and reports each step. Ollama resumes a download that was cancelled.
func (c *Client) pull(ctx context.Context, model string, onStep func(pullStep)) error {
	response, err := c.send(ctx, http.MethodPost, "/api/pull", map[string]string{"model": model})
	if err != nil {
		return err
	}
	defer response.Body.Close()
	lines := bufio.NewScanner(response.Body)
	lines.Buffer(nil, maxReplyBytes)
	for lines.Scan() {
		if len(bytes.TrimSpace(lines.Bytes())) == 0 {
			continue
		}
		var step pullStep
		if err := json.Unmarshal(lines.Bytes(), &step); err != nil {
			return fmt.Errorf("unexpected response from Ollama: %w", err)
		}
		switch {
		case step.Error != "":
			return errors.New(step.Error)
		case step.Status == "success":
			return nil
		}
		onStep(step)
	}
	return errors.Join(errors.New("the download was interrupted before the end"), lines.Err())
}

type pullStep struct {
	Status    string `json:"status"`
	Digest    string `json:"digest"`
	Total     int64  `json:"total"`
	Completed int64  `json:"completed"`
	Error     string `json:"error"`
}

func (c *Client) call(ctx context.Context, method, path string, body, reply any) error {
	response, err := c.send(ctx, method, path, body)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if reply == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxReplyBytes)).Decode(reply); err != nil {
		return fmt.Errorf("unexpected response from Ollama: %w", err)
	}
	return nil
}

// send returns only successful responses, whose body the caller must close.
func (c *Client) send(ctx context.Context, method, path string, body any) (*http.Response, error) {
	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		payload = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, payload)
	if err != nil {
		return nil, err
	}
	response, err := c.http.Do(request)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.Join(ErrUnavailable, err)
	}
	if response.StatusCode == http.StatusOK {
		return response, nil
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("Ollama model: %w", domain.ErrNotFound)
	}
	var refusal struct {
		Error string `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(response.Body, maxReplyBytes)).Decode(&refusal) // The status is enough without it.
	return nil, fmt.Errorf("Ollama refused the request (%d): %s", response.StatusCode, refusal.Error)
}
