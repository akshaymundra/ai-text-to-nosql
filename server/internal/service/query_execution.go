package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/akshaymundra/ai-text-to-nosql/internal/apperror"
	"github.com/akshaymundra/ai-text-to-nosql/internal/integrations/dynamodb"
	"github.com/akshaymundra/ai-text-to-nosql/internal/model"
	"github.com/akshaymundra/ai-text-to-nosql/internal/repo"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/compiler"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/ir"
	"github.com/akshaymundra/ai-text-to-nosql/internal/types"
)

// Execute runs one page of a saved, valid query on the workspace's own DynamoDB; a query with a requested limit
// keeps reading pages until that many items matched. The client sends only the query ID and an optional cursor,
// never a query body, so nothing the validator did not check can run. Every attempt, failed or not, is recorded
// as an execution.
func (s *QueryService) Execute(
	ctx context.Context,
	workspaceID, queryID string,
	req types.ExecuteQueryRequest,
) (types.ExecuteQueryResponse, error) {
	q, err := s.Get(ctx, workspaceID, queryID)
	if err != nil {
		return types.ExecuteQueryResponse{}, err
	}
	if q.Status != model.QueryStatusValid {
		return types.ExecuteQueryResponse{}, apperror.BadRequest("only valid queries can be executed; this one was rejected")
	}
	if err := s.checkSchemaUnchanged(ctx, workspaceID, q); err != nil {
		return types.ExecuteQueryResponse{}, err
	}
	conn, err := s.connection(ctx, workspaceID)
	if err != nil {
		return types.ExecuteQueryResponse{}, err
	}
	input, startKey, err := decodeExecution(q, req.StartKey)
	if err != nil {
		return types.ExecuteQueryResponse{}, err
	}
	want, err := requestedLimit(q)
	if err != nil {
		return types.ExecuteQueryResponse{}, err
	}

	start := time.Now()
	page, execErr := s.executor.QueryUpTo(ctx, conn, input, startKey, want)
	record, err := executionRecord(q.ID, startKey, page, execErr, time.Since(start))
	if err != nil {
		return types.ExecuteQueryResponse{}, err
	}
	execution, err := s.executions.Create(ctx, record)
	if err != nil {
		return types.ExecuteQueryResponse{}, err
	}

	if errors.Is(execErr, dynamodb.ErrInvalidRequest) {
		return types.ExecuteQueryResponse{}, apperror.BadRequest(
			"DynamoDB rejected the request; start_key must be the last_evaluated_key of a previous execution",
		)
	}
	if execErr != nil {
		return types.ExecuteQueryResponse{}, execErr
	}
	return types.ExecuteQueryResponse{Execution: execution, Items: page.Items}, nil
}

func (s *QueryService) ListExecutions(ctx context.Context, workspaceID, queryID string) ([]model.QueryExecution, error) {
	if _, err := s.Get(ctx, workspaceID, queryID); err != nil {
		return nil, err
	}
	return s.executions.ListByQuery(ctx, workspaceID, queryID)
}

// checkSchemaUnchanged refuses a query compiled against an older version of its table's schema: an index or key it
// relies on may be gone, so the request has to be run again.
func (s *QueryService) checkSchemaUnchanged(ctx context.Context, workspaceID string, q model.Query) error {
	schema, err := s.schemas.Get(ctx, workspaceID, *q.TableName)
	changed := errors.Is(err, repo.ErrNotFound) || err == nil && schema.ContentHash != *q.SchemaHash
	if changed {
		return apperror.SchemaChanged(fmt.Sprintf(
			"the schema of table %q changed after this query was created; send the request again", *q.TableName,
		))
	}
	return err
}

func (s *QueryService) connection(ctx context.Context, workspaceID string) (dynamodb.Connection, error) {
	ws, err := s.workspaces.GetByID(ctx, workspaceID)
	if err != nil {
		return dynamodb.Connection{}, err
	}
	if err := checkConnectionType(ws.ConnectionType, s.allowLocalConnection); err != nil {
		return dynamodb.Connection{}, err
	}
	if ws.ConnectionType != model.ConnectionTypeLocal {
		return dynamodb.Connection{}, apperror.NotImplemented("executing with temporary AWS credentials is not built yet")
	}
	return dynamodb.Connection{Region: ws.AWSRegion, EndpointURL: *ws.EndpointURL}, nil
}

// requestedLimit is the item count the request asked for ("top 5"), or 0 when it asked for none.
func requestedLimit(q model.Query) (int, error) {
	var request ir.Query
	if err := json.Unmarshal(q.IR, &request); err != nil {
		return 0, fmt.Errorf("decoding stored IR of query %q: %w", q.ID, err)
	}
	return request.Limit, nil
}

func decodeExecution(
	q model.Query,
	rawStartKey json.RawMessage,
) (compiler.QueryInput, map[string]compiler.AttributeValue, error) {
	var input compiler.QueryInput
	if err := json.Unmarshal(q.QueryInput, &input); err != nil {
		return compiler.QueryInput{}, nil, fmt.Errorf("decoding stored query %q: %w", q.ID, err)
	}
	if len(rawStartKey) == 0 || string(rawStartKey) == "null" {
		return input, nil, nil
	}

	var startKey map[string]compiler.AttributeValue
	if err := json.Unmarshal(rawStartKey, &startKey); err != nil {
		return compiler.QueryInput{}, nil, apperror.BadRequest(
			`start_key must be the last_evaluated_key of a previous execution, e.g. {"organization_id": {"S": "acme"}}`,
		)
	}
	return input, startKey, nil
}

func executionRecord(
	queryID string,
	startKey map[string]compiler.AttributeValue,
	page dynamodb.Page,
	execErr error,
	took time.Duration,
) (model.QueryExecution, error) {
	record := model.QueryExecution{
		QueryID:          queryID,
		ItemCount:        page.Count,
		ScannedCount:     page.ScannedCount,
		ConsumedCapacity: page.ConsumedCapacity,
		DurationMS:       int(took.Milliseconds()),
	}
	var err error
	if startKey != nil {
		if record.StartKey, err = json.Marshal(startKey); err != nil {
			return model.QueryExecution{}, err
		}
	}
	if page.LastEvaluatedKey != nil {
		if record.LastEvaluatedKey, err = json.Marshal(page.LastEvaluatedKey); err != nil {
			return model.QueryExecution{}, err
		}
	}
	if execErr != nil {
		message := execErr.Error()
		record.Error = &message
	}
	return record, nil
}
