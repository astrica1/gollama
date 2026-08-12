// helpers.go
package gollama

import (
	"context"
)

// IsModelAvailable checks if a model with the given name exists on the Ollama server.
// It returns true if the model is found, false otherwise.
func (c *Client) IsModelAvailable(ctx context.Context, modelName string) (bool, error) {
	models, err := c.List(ctx)
	if err != nil {
		return false, err
	}
	for _, m := range models.Models {
		if m.Name == modelName {
			return true, nil
		}
	}
	return false, nil
}

// PullIfNotExists checks if a model exists locally. If it does not, it pulls the model
// from the registry. The progressFn is called with pull progress updates if a pull occurs.
func (c *Client) PullIfNotExists(ctx context.Context, modelName string, progressFn func(PullProgress)) error {
	available, err := c.IsModelAvailable(ctx, modelName)
	if err != nil {
		return err
	}
	if !available {
		return c.Pull(ctx, modelName, progressFn)
	}
	return nil
}

// ChatWithSinglePrompt sends a single user prompt to the specified model and returns the assistant's response.
// This is a convenience method for simple, one-off chat interactions without manually constructing the request.
func (c *Client) ChatWithSinglePrompt(ctx context.Context, modelName, prompt string) (*ChatResponse, error) {
	req := &ChatRequest{
		Model: modelName,
		Messages: []Message{
			{Role: "user", Content: prompt},
		},
	}
	return c.Chat(ctx, req)
}
