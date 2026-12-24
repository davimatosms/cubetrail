package claudecode

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/davimatosms/cubetrail/internal/llm"
)

const searchTimeout = 90 * time.Second

// CanSearch says whether the plan of the user is ready.
func (c *Client) CanSearch(ctx context.Context) bool {
	status, err := c.Status(ctx)
	return err == nil && status.SignedIn
}

// SearchWeb runs the program once, with its search and nothing else.
func (c *Client) SearchWeb(ctx context.Context, query string) (string, error) {
	program, err := c.find()
	if err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp("", "cubetrail-search-")
	if err != nil {
		return "", fmt.Errorf("prepare the search: %w", err)
	}
	defer os.RemoveAll(dir)
	instructions := filepath.Join(dir, "system.txt")
	if err := os.WriteFile(instructions, []byte(llm.WebSearchInstructions), 0o600); err != nil {
		return "", fmt.Errorf("prepare the search: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, searchTimeout)
	defer cancel()
	command := newCommand(ctx, program, "-p", "--output-format", "json", "--no-session-persistence", "--setting-sources", "", "--strict-mcp-config",
		"--disable-slash-commands", "--tools", "WebSearch", "--allowedTools", "WebSearch", "--max-turns", "4", "--model", "haiku", "--system-prompt-file", instructions)
	command.Dir = dir
	command.Stdin = strings.NewReader(query)
	var errorOutput limitedBuffer
	command.Stderr = &errorOutput
	output, runErr := command.Output()
	if ctx.Err() != nil {
		return "", fmt.Errorf("search the web: %w", ctx.Err())
	}
	var result runResult
	if err := json.Unmarshal(bytes.TrimSpace(output), &result); err != nil {
		return "", fmt.Errorf("search the web: %s", cmpText(errorOutput.String(), errors.Join(runErr, err).Error()))
	}
	return result.Result, result.err()
}
