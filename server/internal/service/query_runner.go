package service

import (
	"context"
	"time"

	"github.com/akshaymundra/ai-text-to-nosql/internal/dynamoschema"
	"github.com/akshaymundra/ai-text-to-nosql/internal/integrations/ollama"
	"github.com/akshaymundra/ai-text-to-nosql/internal/model"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/explain"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/extraction"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/ir"
)

// DefaultQueryLimit caps the items one compiled Query evaluates; callers page with the returned cursor.
const DefaultQueryLimit int32 = 25

// Run is everything one request produced, kept so it can be stored and so evals can tell an extraction mistake
// from a pipeline bug.
type Run struct {
	Result     QueryResult
	Extraction extraction.Extraction
	Retrieved  []model.RetrievedPattern
	Timings    RunTimings
}

// RunTimings records where a request spent its time, step by step, so slow steps can be found and optimised.
type RunTimings struct {
	RetrievalEmbed  time.Duration
	RetrievalSearch time.Duration
	Extraction      time.Duration
	LLM             ollama.ChatStats
	Pipeline        time.Duration
	Suggestion      time.Duration
}

// Run turns a request into a compiled query or a rejection: retrieve tables, extract the IR, run the
// deterministic stages, then suggest fields for any unknown ones.
func (r *QueryRunner) Run(ctx context.Context, workspaceID, request string, now time.Time) (Run, error) {
	retrieved, err := r.retriever.Retrieve(ctx, workspaceID, request)
	if err != nil {
		return Run{}, err
	}
	timings := RunTimings{RetrievalEmbed: retrieved.EmbedDuration, RetrievalSearch: retrieved.SearchDuration}

	extractStart := time.Now()
	extracted, err := r.extractor.Extract(ctx, retrieved.Tables, request, now)
	if err != nil {
		return Run{}, err
	}
	timings.Extraction = time.Since(extractStart)
	timings.LLM = extracted.LLM
	if extracted.Rejection != nil {
		result := rejected([]ir.Rejection{*extracted.Rejection})
		result.Explanation = explain.Rejected(result.Rejections, dynamoschema.Table{})
		return Run{
			Result:    result,
			Retrieved: retrieved.Patterns,
			Timings:   timings,
		}, nil
	}

	pipelineStart := time.Now()
	result, err := BuildQuery(extracted.Extraction, retrieved.Tables, DefaultQueryLimit)
	if err != nil {
		return Run{}, err
	}
	timings.Pipeline = time.Since(pipelineStart)

	suggestStart := time.Now()
	table, found := dynamoschema.FindTable(retrieved.Tables, extracted.Extraction.Query.Entity)
	if found {
		result.Rejections, err = r.suggester.Suggest(ctx, result.Rejections, table)
		if err != nil {
			return Run{}, err
		}
	}
	timings.Suggestion = time.Since(suggestStart)
	if result.Status == model.QueryStatusRejected {
		result.Explanation = explain.Rejected(result.Rejections, table)
	}

	return Run{
		Result:     result,
		Extraction: extracted.Extraction,
		Retrieved:  retrieved.Patterns,
		Timings:    timings,
	}, nil
}
