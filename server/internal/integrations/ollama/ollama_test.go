package ollama

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func TestEmbed(t *testing.T) {
	var gotRequest embedRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/embed" {
			t.Errorf("request = %s %s, want POST /api/embed", r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&gotRequest); err != nil {
			t.Errorf("decoding request: %v", err)
		}
		_, _ = w.Write([]byte(`{"model": "m", "embeddings": [[0.1, 0.2], [0.3, 0.4]]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, time.Second, "30m")
	got, err := client.Embed(context.Background(), "qwen3-embedding:0.6b", []string{"first", "second"})
	if err != nil {
		t.Fatalf("embed: %v", err)
	}

	wantRequest := embedRequest{Model: "qwen3-embedding:0.6b", Input: []string{"first", "second"}, KeepAlive: "30m"}
	if diff := cmp.Diff(wantRequest, gotRequest); diff != "" {
		t.Errorf("request mismatch (-want +got):\n%s", diff)
	}
	want := [][]float32{{0.1, 0.2}, {0.3, 0.4}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("embeddings mismatch (-want +got):\n%s", diff)
	}
}

func TestEmbedErrors(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{
			name:    "error status carries ollama's message",
			status:  http.StatusNotFound,
			body:    `{"error": "model \"qwen3-embedding:0.6b\" not found, try pulling it first"}`,
			wantErr: "not found, try pulling it first",
		},
		{
			name:    "fewer embeddings than inputs",
			status:  http.StatusOK,
			body:    `{"embeddings": [[0.1]]}`,
			wantErr: "got 1 embeddings for 2 inputs",
		},
		{
			name:    "invalid json",
			status:  http.StatusOK,
			body:    `not json`,
			wantErr: "decoding POST /api/embed response",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()

			_, err := NewClient(server.URL, time.Second, "").Embed(context.Background(), "m", []string{"a", "b"})
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err = %v, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}

func TestEmbedTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
	}))
	defer server.Close()

	_, err := NewClient(server.URL, 50*time.Millisecond, "").Embed(context.Background(), "m", []string{"a"})
	if err == nil {
		t.Fatal("expected a timeout error, got nil")
	}
}

func TestChat(t *testing.T) {
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/chat" {
			t.Errorf("request = %s %s, want POST /api/chat", r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decoding request: %v", err)
		}
		_, _ = w.Write([]byte(`{"message": {"role": "assistant", "content": "{\"entity\": \"users\"}"}, "done": true, ` +
			`"done_reason": "stop", "load_duration": 7000000, "prompt_eval_duration": 900000000, "prompt_eval_count": 1200, ` +
			`"eval_duration": 300000000, "eval_count": 40}`))
	}))
	defer server.Close()

	got, err := NewClient(server.URL, time.Second, "30m").Chat(context.Background(), ChatRequest{
		Model: "qwen3.5:9b",
		Messages: []Message{
			{Role: RoleSystem, Content: "rules"},
			{Role: RoleUser, Content: "Get active users"},
		},
		Format:  json.RawMessage(`{"type": "object"}`),
		Options: Options{Temperature: 0, Seed: 42, NumPredict: 512},
	})
	if err != nil {
		t.Fatalf("chat: %v", err)
	}

	wantBody := map[string]any{
		"model": "qwen3.5:9b",
		"messages": []any{
			map[string]any{"role": "system", "content": "rules"},
			map[string]any{"role": "user", "content": "Get active users"},
		},
		"format":     map[string]any{"type": "object"},
		"stream":     false,
		"think":      false,
		"options":    map[string]any{"temperature": float64(0), "seed": float64(42), "num_predict": float64(512)},
		"keep_alive": "30m",
	}
	if diff := cmp.Diff(wantBody, gotBody); diff != "" {
		t.Errorf("request body mismatch (-want +got):\n%s", diff)
	}
	want := ChatResult{
		Content: `{"entity": "users"}`,
		Stats: ChatStats{
			LoadDuration:       7 * time.Millisecond,
			PromptEvalDuration: 900 * time.Millisecond,
			PromptTokens:       1200,
			EvalDuration:       300 * time.Millisecond,
			AnswerTokens:       40,
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("chat result mismatch (-want +got):\n%s", diff)
	}
}

func TestChatErrors(t *testing.T) {
	tests := []struct {
		name           string
		status         int
		body           string
		wantErr        string
		wantIncomplete bool
	}{
		{
			name:    "error status carries ollama's message",
			status:  http.StatusNotFound,
			body:    `{"error": "model \"qwen3.5:9b\" not found, try pulling it first"}`,
			wantErr: "not found, try pulling it first",
		},
		{
			name:           "output cut off by the token limit",
			status:         http.StatusOK,
			body:           `{"message": {"role": "assistant", "content": "{\"entity\":"}, "done": true, "done_reason": "length"}`,
			wantErr:        `stopped early: "length"`,
			wantIncomplete: true,
		},
		{
			name:           "empty content",
			status:         http.StatusOK,
			body:           `{"message": {"role": "assistant", "content": ""}, "done": true, "done_reason": "stop"}`,
			wantErr:        "empty response",
			wantIncomplete: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()

			_, err := NewClient(server.URL, time.Second, "").Chat(context.Background(), ChatRequest{Model: "m"})
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err = %v, want it to contain %q", err, tc.wantErr)
			}
			if errors.Is(err, ErrIncompleteAnswer) != tc.wantIncomplete {
				t.Errorf("errors.Is(err, ErrIncompleteAnswer) = %v, want %v", !tc.wantIncomplete, tc.wantIncomplete)
			}
		})
	}
}

func TestWarmUpChat(t *testing.T) {
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			t.Errorf("path = %s, want /api/chat", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decoding request: %v", err)
		}
		_, _ = w.Write([]byte(`{"model": "qwen3.5:9b", "done": true, "done_reason": "length"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, time.Second, "30m")
	if err := client.WarmUpChat(context.Background(), "qwen3.5:9b", "You turn a request into JSON."); err != nil {
		t.Fatalf("warm up: %v", err)
	}

	want := map[string]any{
		"model":      "qwen3.5:9b",
		"messages":   []any{map[string]any{"role": "system", "content": "You turn a request into JSON."}},
		"stream":     false,
		"think":      false,
		"options":    map[string]any{"temperature": 0.0, "seed": 0.0, "num_predict": 1.0},
		"keep_alive": "30m",
	}
	if diff := cmp.Diff(want, gotBody); diff != "" {
		t.Errorf("warm up request mismatch (-want +got):\n%s", diff)
	}
}
