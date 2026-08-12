// helpers_test.go
package gollama

import (
	"context"
	"testing"
)

func TestClientIsModelAvailable(t *testing.T) {
	server := setupMockServer()
	defer server.Close()

	client, err := createTestClient(server.URL)
	assertNoError(t, err)

	ctx := context.Background()

	tests := []struct {
		name            string
		modelName       string
		expectAvailable bool
		expectError     bool
	}{
		{
			name:            "Existing model",
			modelName:       "llama2",
			expectAvailable: true,
			expectError:     false,
		},
		{
			name:            "Non-existing model",
			modelName:       "nonexistent-model",
			expectAvailable: false,
			expectError:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			available, err := client.IsModelAvailable(ctx, tt.modelName)
			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}
			assertNoError(t, err)
			if available != tt.expectAvailable {
				t.Errorf("IsModelAvailable() = %v, want %v", available, tt.expectAvailable)
			}
		})
	}
}

func TestClientPullIfNotExists(t *testing.T) {
	server := setupMockServer()
	defer server.Close()

	client, err := createTestClient(server.URL)
	assertNoError(t, err)

	ctx := context.Background()

	tests := []struct {
		name        string
		modelName   string
		expectError bool
	}{
		{
			name:        "Existing model",
			modelName:   "llama2",
			expectError: false,
		},
		{
			name:        "Non-existing model",
			modelName:   "new-model",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := client.PullIfNotExists(ctx, tt.modelName, func(progress PullProgress) {
				// Handle progress updates
			})
			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}
			assertNoError(t, err)
		})
	}
}

func TestClientChatWithSinglePrompt(t *testing.T) {
	server := setupMockServer()
	defer server.Close()

	client, err := createTestClient(server.URL)
	assertNoError(t, err)

	ctx := context.Background()

	response, err := client.ChatWithSinglePrompt(ctx, "llama2", "Hello")
	assertNoError(t, err)

	if response == nil {
		t.Fatal("Response should not be nil")
	}

	if response.Model != "llama2" {
		t.Errorf("Expected model llama2, got %s", response.Model)
	}

	if response.Message.Role != "assistant" {
		t.Errorf("Expected assistant role, got %s", response.Message.Role)
	}

	if response.Message.Content == "" {
		t.Errorf("Expected non-empty content")
	}
}
