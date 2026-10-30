package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/akshaymundra/ai-text-to-nosql/internal/apperror"
	"github.com/akshaymundra/ai-text-to-nosql/internal/constants"
	"github.com/akshaymundra/ai-text-to-nosql/internal/dynamoschema"
	"github.com/akshaymundra/ai-text-to-nosql/internal/model"
	"github.com/akshaymundra/ai-text-to-nosql/internal/repo"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/compiler"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/dates"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/extraction"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/ir"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/planner"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/validator"
	"github.com/akshaymundra/ai-text-to-nosql/internal/types"
)

type QueryResult struct {
	Status     model.QueryStatus
	Table      string
	Index      string
	Query      *compiler.QueryInput
	Warnings   []planner.Warning
	Rejections []ir.Rejection
}

const queryListLimit = 50

func (s *QueryService) Create(
	ctx context.Context,
	workspaceID string,
	req types.CreateQueryRequest,
) (types.CreateQueryResponse, error) {
	start := time.Now()
	run, err := s.runner.Run(ctx, workspaceID, req.Query, start.UTC())
	if err != nil {
		return types.CreateQueryResponse{}, err
	}
	latency := time.Since(start)

	q, err := s.queryRecord(ctx, workspaceID, req.Query, run)
	if err != nil {
		return types.CreateQueryResponse{}, err
	}
	q.LatencyMS = int(latency.Milliseconds())

	saveStart := time.Now()
	saved, err := s.queries.Create(ctx, q)
	if err != nil {
		return types.CreateQueryResponse{}, err
	}
	return types.CreateQueryResponse{
		Query:   saved,
		Timings: queryTimings(run.Timings, time.Since(saveStart), time.Since(start)),
	}, nil
}

func (s *QueryService) List(ctx context.Context, workspaceID string) ([]model.Query, error) {
	return s.queries.List(ctx, workspaceID, queryListLimit)
}

func (s *QueryService) Get(ctx context.Context, workspaceID, queryID string) (model.Query, error) {
	q, err := s.queries.Get(ctx, workspaceID, queryID)
	if errors.Is(err, repo.ErrNotFound) {
		return model.Query{}, apperror.NotFound(fmt.Sprintf("query %q not found", queryID))
	}
	return q, err
}

func (s *QueryService) Execute(
	ctx context.Context,
	workspaceID, queryID string,
	req types.ExecuteQueryRequest,
) (types.ExecuteQueryResponse, error) {
	return types.ExecuteQueryResponse{}, apperror.NotImplemented("execute query is not implemented")
}

func (s *QueryService) ListExecutions(ctx context.Context, workspaceID, queryID string) ([]model.QueryExecution, error) {
	return nil, apperror.NotImplemented("list query executions is not implemented")
}

// BuildQuery runs the deterministic stages on an extraction. It does no I/O, so the eval harness calls it directly.
// A term the model could not map to any field rejects the request before any stage runs.
func BuildQuery(ex extraction.Extraction, tables []dynamoschema.Table, limit int32) (QueryResult, error) {
	if len(ex.UnmappedTerms) > 0 {
		return rejected(unknownFields(ex.UnmappedTerms)), nil
	}

	q := ex.Query
	table, rejections := validator.Validate(q, tables)
	if len(rejections) > 0 {
		return rejected(rejections), nil
	}
	q, rejections = dates.Normalize(q, table)
	if len(rejections) > 0 {
		return rejected(rejections), nil
	}
	path, rejection := planner.Plan(q, table)
	if rejection != nil {
		return rejected([]ir.Rejection{*rejection}), nil
	}
	input, err := compiler.Compile(path, limit)
	if err != nil {
		return QueryResult{}, err
	}

	return QueryResult{
		Status:     model.QueryStatusValid,
		Table:      path.Table,
		Index:      path.Index,
		Query:      &input,
		Warnings:   path.Warnings(),
		Rejections: []ir.Rejection{},
	}, nil
}

func unknownFields(terms []string) []ir.Rejection {
	rejections := make([]ir.Rejection, len(terms))
	for i, term := range terms {
		rejections[i] = ir.Rejection{Code: constants.RejectCodeUnknownField, Field: term}
	}
	return rejections
}

func rejected(rejections []ir.Rejection) QueryResult {
	return QueryResult{
		Status:     model.QueryStatusRejected,
		Warnings:   []planner.Warning{},
		Rejections: rejections,
	}
}

// queryRecord maps a run to its row. A valid query also records the schema version it was compiled against, so
// execution can refuse to run it after the table's schema changed.
func (s *QueryService) queryRecord(ctx context.Context, workspaceID, request string, run Run) (model.Query, error) {
	result := run.Result
	q := model.Query{
		WorkspaceID:   workspaceID,
		UserText:      request,
		Retrieved:     run.Retrieved,
		Status:        result.Status,
		Explanation:   "",
		LLMModel:      s.extractionModel,
		PromptVersion: extraction.PromptVersion,
	}

	var err error
	if q.Rejections, err = json.Marshal(result.Rejections); err != nil {
		return model.Query{}, err
	}
	if q.Warnings, err = json.Marshal(result.Warnings); err != nil {
		return model.Query{}, err
	}
	if run.Extraction.Query.Entity != "" {
		if q.IR, err = json.Marshal(run.Extraction.Query); err != nil {
			return model.Query{}, err
		}
	}

	if result.Status == model.QueryStatusRejected {
		first := result.Rejections[0]
		code := string(first.Code)
		q.RejectionCode = &code
		if first.Field != "" {
			q.RejectionField = &first.Field
		}
		return q, nil
	}

	schema, err := s.schemas.Get(ctx, workspaceID, result.Table)
	if err != nil {
		return model.Query{}, fmt.Errorf("loading schema of %q: %w", result.Table, err)
	}
	if q.QueryInput, err = json.Marshal(result.Query); err != nil {
		return model.Query{}, err
	}
	q.TableSchemaID = &schema.ID
	q.SchemaHash = &schema.ContentHash
	q.TableName = &result.Table
	if result.Index != "" {
		q.IndexName = &result.Index
	}
	return q, nil
}

func queryTimings(t RunTimings, save, total time.Duration) types.QueryTimings {
	return types.QueryTimings{
		RetrievalEmbedMS:       milliseconds(t.RetrievalEmbed),
		RetrievalSearchMS:      milliseconds(t.RetrievalSearch),
		ExtractionMS:           milliseconds(t.Extraction),
		ExtractionModelLoadMS:  milliseconds(t.LLM.LoadDuration),
		ExtractionPromptMS:     milliseconds(t.LLM.PromptEvalDuration),
		ExtractionPromptTokens: t.LLM.PromptTokens,
		ExtractionAnswerMS:     milliseconds(t.LLM.EvalDuration),
		ExtractionAnswerTokens: t.LLM.AnswerTokens,
		PipelineMS:             milliseconds(t.Pipeline),
		SuggestionMS:           milliseconds(t.Suggestion),
		SaveMS:                 milliseconds(save),
		TotalMS:                milliseconds(total),
	}
}

// milliseconds keeps one decimal so sub-millisecond steps (the deterministic pipeline) do not read as zero.
func milliseconds(d time.Duration) float64 {
	return math.Round(float64(d.Microseconds())/100) / 10
}
