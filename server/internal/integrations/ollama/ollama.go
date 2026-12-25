package ollama

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/akshaymundra/ai-text-to-nosql/internal/integrations/httpclient"
)

type Client struct {
	http      *httpclient.Client
	keepAlive string
}

type embedRequest struct {
	Model     string   `json:"model"`
	Input     []string `json:"input"`
	KeepAlive string   `json:"keep_alive,omitempty"`
}

type embedResponse struct {
	Embeddings [][]float32 `json:"embeddings"`
}

// ErrIncompleteAnswer means the model replied but the answer is unusable (cut off or empty), as opposed to
// Ollama being unreachable or failing.
var ErrIncompleteAnswer = errors.New("incomplete answer")

const (
	RoleSystem = "system"
	RoleUser   = "user"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Options struct {
	Temperature float64 `json:"temperature"`
	Seed        int     `json:"seed"`
	NumPredict  int     `json:"num_predict,omitempty"`
}

// ChatRequest asks for one non-streamed answer. Format is a JSON schema the answer must follow.
type ChatRequest struct {
	Model    string
	Messages []Message
	Format   json.RawMessage
	Options  Options
}

type chatRequest struct {
	Model     string          `json:"model"`
	Messages  []Message       `json:"messages"`
	Format    json.RawMessage `json:"format,omitempty"`
	Stream    bool            `json:"stream"`
	Think     bool            `json:"think"`
	Options   Options         `json:"options"`
	KeepAlive string          `json:"keep_alive,omitempty"`
}

type chatResponse struct {
	Message            Message `json:"message"`
	DoneReason         string  `json:"done_reason"`
	LoadDuration       int64   `json:"load_duration"`
	PromptEvalDuration int64   `json:"prompt_eval_duration"`
	PromptEvalCount    int     `json:"prompt_eval_count"`
	EvalDuration       int64   `json:"eval_duration"`
	EvalCount          int     `json:"eval_count"`
}

// ChatStats is Ollama's own account of one answer: loading the model, reading the prompt and writing the answer.
type ChatStats struct {
	LoadDuration       time.Duration
	PromptEvalDuration time.Duration
	PromptTokens       int
	EvalDuration       time.Duration
	AnswerTokens       int
}

type ChatResult struct {
	Content string
	Stats   ChatStats
}

type errorResponse struct {
	Error string `json:"error"`
}

// keepAlive is how long Ollama keeps a model in memory after each request (e.g. "30m"); its own default is 5m,
// after which the next request pays the model load again.
func NewClient(baseURL string, timeout time.Duration, keepAlive string) *Client {
	return &Client{http: httpclient.New(baseURL, timeout), keepAlive: keepAlive}
}

func (c *Client) Embed(ctx context.Context, model string, inputs []string) ([][]float32, error) {
	var resp embedResponse
	if err := c.http.Post(ctx, "/api/embed", embedRequest{Model: model, Input: inputs, KeepAlive: c.keepAlive}, &resp); err != nil {
		return nil, fmt.Errorf("ollama embed: %w", withOllamaMessage(err))
	}
	if len(resp.Embeddings) != len(inputs) {
		return nil, fmt.Errorf("ollama embed: got %d embeddings for %d inputs", len(resp.Embeddings), len(inputs))
	}
	return resp.Embeddings, nil
}

// Chat never enables thinking: extraction wants the structured answer only, and thinking tokens cost seconds.
func (c *Client) Chat(ctx context.Context, req ChatRequest) (ChatResult, error) {
	var resp chatResponse
	err := c.http.Post(ctx, "/api/chat", chatRequest{
		Model:     req.Model,
		Messages:  req.Messages,
		Format:    req.Format,
		Options:   req.Options,
		KeepAlive: c.keepAlive,
	}, &resp)
	if err != nil {
		return ChatResult{}, fmt.Errorf("ollama chat: %w", withOllamaMessage(err))
	}
	if resp.DoneReason != "stop" {
		return ChatResult{}, fmt.Errorf("ollama chat: %w: stopped early: %q", ErrIncompleteAnswer, resp.DoneReason)
	}
	if resp.Message.Content == "" {
		return ChatResult{}, fmt.Errorf("ollama chat: %w: empty response", ErrIncompleteAnswer)
	}
	return ChatResult{
		Content: resp.Message.Content,
		Stats: ChatStats{
			LoadDuration:       time.Duration(resp.LoadDuration),
			PromptEvalDuration: time.Duration(resp.PromptEvalDuration),
			PromptTokens:       resp.PromptEvalCount,
			EvalDuration:       time.Duration(resp.EvalDuration),
			AnswerTokens:       resp.EvalCount,
		},
	}, nil
}

// WarmUpChat loads a chat model and has it read systemPrompt, generating a single token. Ollama keeps the prompt
// it last read in its cache, so the next chat whose system prompt starts with the same text only reads the rest.
func (c *Client) WarmUpChat(ctx context.Context, model, systemPrompt string) error {
	req := chatRequest{
		Model:     model,
		Messages:  []Message{{Role: RoleSystem, Content: systemPrompt}},
		Options:   Options{NumPredict: 1},
		KeepAlive: c.keepAlive,
	}
	if err := c.http.Post(ctx, "/api/chat", req, nil); err != nil {
		return fmt.Errorf("ollama warm up %q: %w", model, withOllamaMessage(err))
	}
	return nil
}

func withOllamaMessage(err error) error {
	var statusErr *httpclient.StatusError
	if !errors.As(err, &statusErr) {
		return err
	}
	var e errorResponse
	if json.Unmarshal(statusErr.Body, &e) != nil || e.Error == "" {
		return err
	}
	return fmt.Errorf("status %d: %s", statusErr.StatusCode, e.Error)
}
