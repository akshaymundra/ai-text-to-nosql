package service

import (
	"context"
	"errors"
	"time"

	"github.com/akshaymundra/ai-text-to-nosql/internal/constants"
	"github.com/akshaymundra/ai-text-to-nosql/internal/dynamoschema"
	"github.com/akshaymundra/ai-text-to-nosql/internal/integrations/ollama"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/extraction"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/ir"
)

// A real answer is 50 to 150 tokens. Constrained JSON output can loop (repeating conditions forever); the cap ends
// such an answer with done_reason "length", which becomes EXTRACTION_FAILED instead of a request that hangs.
const maxAnswerTokens = 512

type ExtractResult struct {
	Extraction extraction.Extraction
	Rejection  *ir.Rejection
	LLM        ollama.ChatStats
}

// Extract asks the model for the request's IR. An unusable answer is a rejection, never a retry: retries would
// make results depend on luck and hide prompt problems the eval set should show.
func (e *Extractor) Extract(
	ctx context.Context,
	tables []dynamoschema.Table,
	request string,
	now time.Time,
) (ExtractResult, error) {
	if len(tables) == 0 {
		return ExtractResult{Rejection: &ir.Rejection{Code: constants.RejectCodeNoSchemas}}, nil
	}
	schema, err := extraction.Schema(tables)
	if err != nil {
		return ExtractResult{}, err
	}

	answer, err := e.chat.Chat(ctx, ollama.ChatRequest{
		Model: e.model,
		Messages: []ollama.Message{
			{Role: ollama.RoleSystem, Content: extraction.SystemPrompt(tables, now)},
			{Role: ollama.RoleUser, Content: request},
		},
		Format:  schema,
		Options: ollama.Options{Temperature: 0, Seed: e.seed, NumPredict: maxAnswerTokens},
	})
	if errors.Is(err, ollama.ErrIncompleteAnswer) {
		return ExtractResult{Rejection: &ir.Rejection{Code: constants.RejectCodeExtractionFailed}}, nil
	}
	if err != nil {
		return ExtractResult{}, err
	}

	extracted, err := extraction.Parse(answer.Content)
	if err != nil {
		return ExtractResult{Rejection: &ir.Rejection{Code: constants.RejectCodeExtractionFailed}, LLM: answer.Stats}, nil
	}
	return ExtractResult{Extraction: extracted, LLM: answer.Stats}, nil
}
