package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/akshaymundra/ai-text-to-nosql/internal/constants"
	"github.com/akshaymundra/ai-text-to-nosql/internal/dynamoschema"
	"github.com/akshaymundra/ai-text-to-nosql/internal/integrations/ollama"
	"github.com/akshaymundra/ai-text-to-nosql/internal/model"
	"github.com/akshaymundra/ai-text-to-nosql/internal/repo"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/compiler"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/extraction"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/ir"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/planner"
	"github.com/akshaymundra/ai-text-to-nosql/internal/types"
)

var usersTables = []dynamoschema.Table{
	{
		Name:         "users",
		PartitionKey: "user_id",
		Attributes: []dynamoschema.Attribute{
			{Name: "user_id", Type: dynamoschema.TypeString},
			{Name: "organization_id", Type: dynamoschema.TypeString},
			{Name: "created_at", Type: dynamoschema.TypeString, Format: dynamoschema.FormatTimestamp},
			{Name: "status", Type: dynamoschema.TypeString},
		},
		Indexes: []dynamoschema.Index{
			{Name: "organization-created-at-index", PartitionKey: "organization_id", SortKey: "created_at"},
		},
	},
}

func TestBuildQuery(t *testing.T) {
	tests := []struct {
		name  string
		query ir.Query
		want  QueryResult
	}{
		{
			name: "valid GSI query with widened dates and a filter",
			query: ir.Query{Entity: "users", Conditions: []ir.Condition{
				{Field: "organization_id", Operator: ir.OpEq, Value: "acme"},
				{Field: "created_at", Operator: ir.OpBetween, Value: []any{"2026-09-01", "2026-09-30"}},
				{Field: "status", Operator: ir.OpEq, Value: "active"},
			}},
			want: QueryResult{
				Status: model.QueryStatusValid,
				Table:  "users",
				Index:  "organization-created-at-index",
				Query: &compiler.QueryInput{
					TableName:              "users",
					IndexName:              "organization-created-at-index",
					KeyConditionExpression: "#n0 = :v0 AND #n1 BETWEEN :v1 AND :v2",
					FilterExpression:       "(#n2 = :v3)",
					ExpressionAttributeNames: map[string]string{
						"#n0": "organization_id",
						"#n1": "created_at",
						"#n2": "status",
					},
					ExpressionAttributeValues: map[string]compiler.AttributeValue{
						":v0": {"S": "acme"},
						":v1": {"S": "2026-09-01T00:00:00Z"},
						":v2": {"S": "2026-09-30T23:59:59Z"},
						":v3": {"S": "active"},
					},
					Limit: 25,
				},
				Warnings: []planner.Warning{
					{Code: constants.WarnCodeFilterExpression, Field: "status"},
					{Code: constants.WarnCodeEventuallyConsistent},
				},
				Rejections: []ir.Rejection{},
				Explanation: `Reads users through index organization-created-at-index where organization_id = "acme" ` +
					`and created_at is between "2026-09-01T00:00:00Z" and "2026-09-30T23:59:59Z". Then keeps only ` +
					`items where status = "active"; every item read before this filter still uses read capacity. ` +
					`Index reads are eventually consistent, so very recent writes may be missing.`,
			},
		},
		{
			name: "rejected by validator",
			query: ir.Query{Entity: "users", Conditions: []ir.Condition{
				{Field: "email", Operator: ir.OpEq, Value: "a@b.c"},
			}},
			want: QueryResult{
				Status:     model.QueryStatusRejected,
				Warnings:   []planner.Warning{},
				Rejections: []ir.Rejection{{Code: constants.RejectCodeUnknownField, Field: "email"}},
			},
		},
		{
			name: "rejected by dates",
			query: ir.Query{Entity: "users", Conditions: []ir.Condition{
				{Field: "organization_id", Operator: ir.OpEq, Value: "acme"},
				{Field: "created_at", Operator: ir.OpGte, Value: "last month"},
			}},
			want: QueryResult{
				Status:     model.QueryStatusRejected,
				Warnings:   []planner.Warning{},
				Rejections: []ir.Rejection{{Code: constants.RejectCodeInvalidDateFormat, Field: "created_at"}},
			},
		},
		{
			name: "rejected by planner",
			query: ir.Query{Entity: "users", Conditions: []ir.Condition{
				{Field: "status", Operator: ir.OpEq, Value: "active"},
			}},
			want: QueryResult{
				Status:     model.QueryStatusRejected,
				Warnings:   []planner.Warning{},
				Rejections: []ir.Rejection{{Code: constants.RejectCodeScanRequired}},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := BuildQuery(extraction.Extraction{Query: tc.query}, usersTables, 25)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("result mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestBuildQueryUnmappedTerms(t *testing.T) {
	ex := extraction.Extraction{
		Query:         ir.Query{Entity: "users", Conditions: []ir.Condition{{Field: "status", Operator: ir.OpEq, Value: "active"}}},
		UnmappedTerms: []string{"phone number", "salary"},
	}

	got, err := BuildQuery(ex, usersTables, 25)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := QueryResult{
		Status:   model.QueryStatusRejected,
		Warnings: []planner.Warning{},
		Rejections: []ir.Rejection{
			{Code: constants.RejectCodeUnknownField, Field: "phone number"},
			{Code: constants.RejectCodeUnknownField, Field: "salary"},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("result mismatch (-want +got):\n%s", diff)
	}
}

type fakeRunner struct {
	run        Run
	err        error
	gotRequest string
}

func (f *fakeRunner) Run(ctx context.Context, workspaceID, request string, now time.Time) (Run, error) {
	f.gotRequest = request
	return f.run, f.err
}

type fakeQueryStore struct {
	created *model.Query
	query   model.Query
	getErr  error
}

func (f *fakeQueryStore) Create(ctx context.Context, q model.Query) (model.Query, error) {
	stored := q
	f.created = &stored
	q.ID = "q-1"
	return q, nil
}

func (f *fakeQueryStore) Get(ctx context.Context, workspaceID, queryID string) (model.Query, error) {
	return f.query, f.getErr
}

func (f *fakeQueryStore) List(ctx context.Context, workspaceID string, limit int) ([]model.Query, error) {
	return []model.Query{}, nil
}

func ptr(s string) *string {
	return &s
}

func TestCreateQueryValid(t *testing.T) {
	input := &compiler.QueryInput{TableName: "users", KeyConditionExpression: "#n0 = :v0", Limit: DefaultQueryLimit}
	runner := &fakeRunner{run: Run{
		Result: QueryResult{
			Status:      model.QueryStatusValid,
			Table:       "users",
			Index:       "organization-created-at-index",
			Query:       input,
			Warnings:    []planner.Warning{{Code: constants.WarnCodeEventuallyConsistent}},
			Rejections:  []ir.Rejection{},
			Explanation: "Reads users through index organization-created-at-index.",
		},
		Extraction: extraction.Extraction{Query: ir.Query{Entity: "users", Conditions: []ir.Condition{}}},
		Retrieved:  []model.RetrievedPattern{{AccessPatternID: "ap-1", Distance: 0.2}},
		Timings: RunTimings{
			RetrievalEmbed: 40 * time.Millisecond,
			Extraction:     1500 * time.Millisecond,
			LLM:            ollama.ChatStats{PromptEvalDuration: 1100 * time.Millisecond, PromptTokens: 1200, AnswerTokens: 40},
			Pipeline:       250 * time.Microsecond,
		},
	}}
	queries := &fakeQueryStore{}
	schemas := &fakeTableSchemaStore{schema: model.TableSchema{ID: "ts-1", ContentHash: "hash-1"}}
	svc := NewQueryService(QueryServiceDeps{Runner: runner, Queries: queries, Schemas: schemas, ExtractionModel: "qwen3.5:9b"})

	saved, err := svc.Create(context.Background(), "ws-1", types.CreateQueryRequest{Query: "acme users"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	want := model.Query{
		WorkspaceID:   "ws-1",
		TableSchemaID: ptr("ts-1"),
		UserText:      "acme users",
		Retrieved:     []model.RetrievedPattern{{AccessPatternID: "ap-1", Distance: 0.2}},
		IR:            json.RawMessage(`{"entity":"users","conditions":[]}`),
		Status:        model.QueryStatusValid,
		Rejections:    json.RawMessage(`[]`),
		TableName:     ptr("users"),
		IndexName:     ptr("organization-created-at-index"),
		SchemaHash:    ptr("hash-1"),
		QueryInput: json.RawMessage(`{"TableName":"users","KeyConditionExpression":"#n0 = :v0",` +
			`"ExpressionAttributeNames":null,"ExpressionAttributeValues":null,"Limit":25}`),
		Warnings:      json.RawMessage(`[{"code":"EVENTUALLY_CONSISTENT"}]`),
		Explanation:   "Reads users through index organization-created-at-index.",
		LLMModel:      "qwen3.5:9b",
		PromptVersion: extraction.PromptVersion,
	}
	got := *queries.created
	got.LatencyMS = 0
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("saved query mismatch (-want +got):\n%s", diff)
	}
	if saved.ID != "q-1" || runner.gotRequest != "acme users" {
		t.Errorf("saved ID %q, runner request %q; want q-1 and the user's text", saved.ID, runner.gotRequest)
	}

	timings := saved.Timings
	timings.SaveMS, timings.TotalMS = 0, 0
	wantTimings := types.QueryTimings{
		RetrievalEmbedMS:       40,
		ExtractionMS:           1500,
		ExtractionPromptMS:     1100,
		ExtractionPromptTokens: 1200,
		ExtractionAnswerTokens: 40,
		PipelineMS:             0.3,
	}
	if diff := cmp.Diff(wantTimings, timings); diff != "" {
		t.Errorf("timings mismatch (-want +got):\n%s", diff)
	}
}

func TestCreateQueryRejected(t *testing.T) {
	runner := &fakeRunner{run: Run{
		Result: QueryResult{
			Status:   model.QueryStatusRejected,
			Warnings: []planner.Warning{},
			Rejections: []ir.Rejection{
				{Code: constants.RejectCodeUnknownField, Field: "first name", Suggestion: "name"},
			},
		},
		Extraction: extraction.Extraction{Query: ir.Query{Entity: "users", Conditions: []ir.Condition{}}},
		Retrieved:  []model.RetrievedPattern{},
	}}
	queries := &fakeQueryStore{}
	schemas := &fakeTableSchemaStore{getErr: errors.New("must not be called for a rejection")}

	_, err := NewQueryService(QueryServiceDeps{Runner: runner, Queries: queries, Schemas: schemas, ExtractionModel: "m"}).
		Create(context.Background(), "ws-1", types.CreateQueryRequest{Query: "users by first name"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	got := queries.created
	if got.RejectionCode == nil || *got.RejectionCode != "UNKNOWN_FIELD" || *got.RejectionField != "first name" {
		t.Errorf("rejection code/field = %v/%v, want UNKNOWN_FIELD/first name", got.RejectionCode, got.RejectionField)
	}
	wantRejections := `[{"code":"UNKNOWN_FIELD","field":"first name","suggestion":"name"}]`
	if string(got.Rejections) != wantRejections {
		t.Errorf("rejections = %s, want %s", got.Rejections, wantRejections)
	}
	if got.QueryInput != nil || got.TableSchemaID != nil || got.TableName != nil {
		t.Error("a rejected query must not record a compiled query, schema or table")
	}
}

func TestCreateQueryRunnerFailure(t *testing.T) {
	failure := errors.New("ollama is down")
	queries := &fakeQueryStore{}

	_, err := NewQueryService(QueryServiceDeps{Runner: &fakeRunner{err: failure}, Queries: queries, Schemas: &fakeTableSchemaStore{}}).
		Create(context.Background(), "ws-1", types.CreateQueryRequest{Query: "x"})

	if !errors.Is(err, failure) || queries.created != nil {
		t.Fatalf("err = %v, saved = %v; want the runner error and nothing saved", err, queries.created)
	}
}

func TestGetQueryNotFound(t *testing.T) {
	svc := NewQueryService(QueryServiceDeps{Queries: &fakeQueryStore{getErr: repo.ErrNotFound}})

	_, err := svc.Get(context.Background(), "ws-1", "q-missing")
	assertAppErrorCode(t, err, constants.ErrCodeNotFound)
}
