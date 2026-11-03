package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/akshaymundra/ai-text-to-nosql/internal/constants"
	"github.com/akshaymundra/ai-text-to-nosql/internal/integrations/dynamodb"
	"github.com/akshaymundra/ai-text-to-nosql/internal/model"
	"github.com/akshaymundra/ai-text-to-nosql/internal/repo"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/compiler"
	"github.com/akshaymundra/ai-text-to-nosql/internal/types"
)

type fakeExecutionStore struct {
	created *model.QueryExecution
}

func (f *fakeExecutionStore) Create(ctx context.Context, e model.QueryExecution) (model.QueryExecution, error) {
	stored := e
	f.created = &stored
	e.ID = "ex-1"
	return e, nil
}

func (f *fakeExecutionStore) ListByQuery(ctx context.Context, workspaceID, queryID string) ([]model.QueryExecution, error) {
	return []model.QueryExecution{{ID: "ex-1", QueryID: queryID}}, nil
}

type fakeWorkspaceReader struct {
	workspace model.Workspace
}

func (f *fakeWorkspaceReader) GetByID(ctx context.Context, id string) (model.Workspace, error) {
	return f.workspace, nil
}

type fakeExecutor struct {
	called      bool
	gotConn     dynamodb.Connection
	gotInput    compiler.QueryInput
	gotStartKey map[string]compiler.AttributeValue
	gotWant     int
	page        dynamodb.Page
	err         error
}

func (f *fakeExecutor) QueryUpTo(
	ctx context.Context,
	conn dynamodb.Connection,
	input compiler.QueryInput,
	startKey map[string]compiler.AttributeValue,
	want int,
) (dynamodb.Page, error) {
	f.called = true
	f.gotConn, f.gotInput, f.gotStartKey, f.gotWant = conn, input, startKey, want
	return f.page, f.err
}

var storedInput = compiler.QueryInput{
	TableName:                 "invoices",
	KeyConditionExpression:    "#n0 = :v0",
	ExpressionAttributeNames:  map[string]string{"#n0": "organization_id"},
	ExpressionAttributeValues: map[string]compiler.AttributeValue{":v0": {"S": "acme"}},
	Limit:                     DefaultQueryLimit,
}

func validStoredQuery(t *testing.T) model.Query {
	t.Helper()
	input, err := json.Marshal(storedInput)
	if err != nil {
		t.Fatal(err)
	}
	return model.Query{
		ID:         "q-1",
		Status:     model.QueryStatusValid,
		TableName:  ptr("invoices"),
		SchemaHash: ptr("hash-1"),
		IR:         json.RawMessage(`{"entity":"invoices","conditions":[],"limit":5}`),
		QueryInput: input,
	}
}

type executeFixture struct {
	queries    *fakeQueryStore
	schemas    *fakeTableSchemaStore
	executions *fakeExecutionStore
	workspaces *fakeWorkspaceReader
	executor   *fakeExecutor
	allowLocal bool
}

func newExecuteFixture(t *testing.T) *executeFixture {
	return &executeFixture{
		queries:    &fakeQueryStore{query: validStoredQuery(t)},
		schemas:    &fakeTableSchemaStore{schema: model.TableSchema{ID: "ts-1", ContentHash: "hash-1"}},
		executions: &fakeExecutionStore{},
		workspaces: &fakeWorkspaceReader{workspace: model.Workspace{
			ID:             "ws-1",
			ConnectionType: model.ConnectionTypeLocal,
			AWSRegion:      "ap-south-1",
			EndpointURL:    ptr("http://localhost:8081"),
		}},
		executor:   &fakeExecutor{},
		allowLocal: true,
	}
}

func (f *executeFixture) service() *QueryService {
	return NewQueryService(QueryServiceDeps{
		Queries:              f.queries,
		Schemas:              f.schemas,
		Executions:           f.executions,
		Workspaces:           f.workspaces,
		Executor:             f.executor,
		AllowLocalConnection: f.allowLocal,
	})
}

func TestExecute(t *testing.T) {
	f := newExecuteFixture(t)
	capacity := 0.5
	f.executor.page = dynamodb.Page{
		Items:            []map[string]any{{"invoice_id": "inv_003"}},
		LastEvaluatedKey: map[string]compiler.AttributeValue{"organization_id": {"S": "acme"}, "issued_at": {"S": "2026-09-01T00:00:00Z"}},
		Count:            1,
		ScannedCount:     2,
		ConsumedCapacity: &capacity,
	}
	req := types.ExecuteQueryRequest{StartKey: json.RawMessage(`{"organization_id": {"S": "acme"}, "issued_at": {"S": "2026-08-01T00:00:00Z"}}`)}

	got, err := f.service().Execute(context.Background(), "ws-1", "q-1", req)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}

	if diff := cmp.Diff(dynamodb.Connection{Region: "ap-south-1", EndpointURL: "http://localhost:8081"}, f.executor.gotConn); diff != "" {
		t.Errorf("connection mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(storedInput, f.executor.gotInput); diff != "" {
		t.Errorf("executed query mismatch (-want +got):\n%s", diff)
	}
	wantStartKey := map[string]compiler.AttributeValue{"organization_id": {"S": "acme"}, "issued_at": {"S": "2026-08-01T00:00:00Z"}}
	if diff := cmp.Diff(wantStartKey, f.executor.gotStartKey); diff != "" {
		t.Errorf("start key mismatch (-want +got):\n%s", diff)
	}

	saved := *f.executions.created
	saved.DurationMS = 0
	wantSaved := model.QueryExecution{
		QueryID:          "q-1",
		StartKey:         json.RawMessage(`{"issued_at":{"S":"2026-08-01T00:00:00Z"},"organization_id":{"S":"acme"}}`),
		LastEvaluatedKey: json.RawMessage(`{"issued_at":{"S":"2026-09-01T00:00:00Z"},"organization_id":{"S":"acme"}}`),
		ItemCount:        1,
		ScannedCount:     2,
		ConsumedCapacity: &capacity,
	}
	if diff := cmp.Diff(wantSaved, saved); diff != "" {
		t.Errorf("saved execution mismatch (-want +got):\n%s", diff)
	}
	if f.executor.gotWant != 5 {
		t.Errorf("executor asked for %d items, want the request's limit 5", f.executor.gotWant)
	}
	if got.Execution.ID != "ex-1" || len(got.Items) != 1 {
		t.Errorf("response execution %q with %d items; want ex-1 with 1 item", got.Execution.ID, len(got.Items))
	}
}

func TestExecuteRefuses(t *testing.T) {
	tests := []struct {
		name     string
		mutate   func(f *executeFixture)
		startKey string
		wantCode constants.QueryErrCode
	}{
		{
			name:     "unknown query",
			mutate:   func(f *executeFixture) { f.queries.getErr = repo.ErrNotFound },
			wantCode: constants.ErrCodeNotFound,
		},
		{
			name:     "rejected query",
			mutate:   func(f *executeFixture) { f.queries.query.Status = model.QueryStatusRejected },
			wantCode: constants.ErrCodeBadRequest,
		},
		{
			name:     "schema changed since the query was created",
			mutate:   func(f *executeFixture) { f.schemas.schema.ContentHash = "hash-2" },
			wantCode: constants.ErrCodeSchemaChanged,
		},
		{
			name:     "schema deleted since the query was created",
			mutate:   func(f *executeFixture) { f.schemas.getErr = repo.ErrNotFound },
			wantCode: constants.ErrCodeSchemaChanged,
		},
		{
			name:     "local connection outside development",
			mutate:   func(f *executeFixture) { f.allowLocal = false },
			wantCode: constants.ErrCodeBadRequest,
		},
		{
			name: "temporary credentials connection",
			mutate: func(f *executeFixture) {
				f.workspaces.workspace.ConnectionType = model.ConnectionTypeTemporaryCredentials
			},
			wantCode: constants.ErrCodeNotImplemented,
		},
		{
			name:     "malformed start key",
			mutate:   func(f *executeFixture) {},
			startKey: `"page-2"`,
			wantCode: constants.ErrCodeBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newExecuteFixture(t)
			tc.mutate(f)

			_, err := f.service().Execute(context.Background(), "ws-1", "q-1",
				types.ExecuteQueryRequest{StartKey: json.RawMessage(tc.startKey)})

			assertAppErrorCode(t, err, tc.wantCode)
			if f.executor.called || f.executions.created != nil {
				t.Error("a refused execution must not reach DynamoDB or be recorded")
			}
		})
	}
}

func TestExecuteRecordsFailures(t *testing.T) {
	tests := []struct {
		name     string
		execErr  error
		wantCode constants.QueryErrCode
	}{
		{
			name:     "dynamodb rejects the start key",
			execErr:  fmt.Errorf("%w: The provided starting key is invalid", dynamodb.ErrInvalidRequest),
			wantCode: constants.ErrCodeBadRequest,
		},
		{name: "dynamodb unreachable", execErr: errors.New("connection refused")},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newExecuteFixture(t)
			f.executor.err = tc.execErr

			_, err := f.service().Execute(context.Background(), "ws-1", "q-1", types.ExecuteQueryRequest{})

			if tc.wantCode != "" {
				assertAppErrorCode(t, err, tc.wantCode)
			} else if !errors.Is(err, tc.execErr) {
				t.Fatalf("err = %v, want it to wrap %v", err, tc.execErr)
			}
			if f.executions.created == nil || f.executions.created.Error == nil {
				t.Fatal("the failed attempt was not recorded with its error")
			}
		})
	}
}

func TestListExecutionsOfUnknownQuery(t *testing.T) {
	f := newExecuteFixture(t)
	f.queries.getErr = repo.ErrNotFound

	_, err := f.service().ListExecutions(context.Background(), "ws-1", "q-missing")
	assertAppErrorCode(t, err, constants.ErrCodeNotFound)
}
