package types

import (
	"encoding/json"

	"github.com/akshaymundra/ai-text-to-nosql/internal/model"
)

type CreateQueryRequest struct {
	Query string `json:"query" validate:"required"`
}

func (r CreateQueryRequest) Validate() error {
	return validateStruct(r)
}

type ExecuteQueryRequest struct {
	StartKey json.RawMessage `json:"start_key,omitempty"`
}

func (r ExecuteQueryRequest) Validate() error {
	return validateStruct(r)
}

type ExecuteQueryResponse struct {
	Execution model.QueryExecution `json:"execution"`
	Items     []map[string]any     `json:"items"`
}

// QueryTimings breaks one POST /queries down by step, in milliseconds. The extraction_* fields come from Ollama:
// model load, reading the prompt and writing the answer, with token counts.
type QueryTimings struct {
	RetrievalEmbedMS       float64 `json:"retrieval_embed_ms"`
	RetrievalSearchMS      float64 `json:"retrieval_search_ms"`
	ExtractionMS           float64 `json:"extraction_ms"`
	ExtractionModelLoadMS  float64 `json:"extraction_model_load_ms"`
	ExtractionPromptMS     float64 `json:"extraction_prompt_ms"`
	ExtractionPromptTokens int     `json:"extraction_prompt_tokens"`
	ExtractionAnswerMS     float64 `json:"extraction_answer_ms"`
	ExtractionAnswerTokens int     `json:"extraction_answer_tokens"`
	PipelineMS             float64 `json:"pipeline_ms"`
	SuggestionMS           float64 `json:"suggestion_ms"`
	SaveMS                 float64 `json:"save_ms"`
	TotalMS                float64 `json:"total_ms"`
}

type CreateQueryResponse struct {
	model.Query
	Timings QueryTimings `json:"timings"`
}
