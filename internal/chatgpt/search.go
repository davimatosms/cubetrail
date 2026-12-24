package chatgpt

import (
	"context"
	"errors"

	"github.com/davimatosms/cubetrail/internal/llm"
)

// CanSearch says whether the plan of the user is ready. It does not use the network.
func (c *Client) CanSearch(context.Context) bool {
	status, err := c.Status()
	return err == nil && status.PlanAllowed
}

// SearchWeb asks the first model of the account to search.
func (c *Client) SearchWeb(ctx context.Context, query string) (string, error) {
	available, err := c.Models(ctx)
	if err != nil {
		return "", err
	}
	if len(available) == 0 {
		return "", errors.New("this ChatGPT account has no models")
	}
	response, err := c.Stream(ctx, llm.Request{Model: available[0].Name, SearchesWeb: true, Messages: []llm.Message{
		{Role: llm.RoleSystem, Content: llm.WebSearchInstructions}, {Role: llm.RoleUser, Content: query},
	}}, func(string) {})
	return response.Text, err
}
