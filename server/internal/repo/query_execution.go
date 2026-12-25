package repo

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/akshaymundra/ai-text-to-nosql/internal/model"
)

type QueryExecutionRepo struct {
	db *pgxpool.Pool
}

func NewQueryExecutionRepo(db *pgxpool.Pool) *QueryExecutionRepo {
	return &QueryExecutionRepo{db: db}
}

func (r *QueryExecutionRepo) Create(ctx context.Context, e model.QueryExecution) (model.QueryExecution, error) {
	rows, err := r.db.Query(ctx,
		`INSERT INTO query_executions (
			query_id, start_key, last_evaluated_key, item_count, scanned_count, consumed_capacity, error, duration_ms
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING *`,
		e.QueryID, e.StartKey, e.LastEvaluatedKey, e.ItemCount, e.ScannedCount, e.ConsumedCapacity, e.Error,
		e.DurationMS,
	)
	if err != nil {
		return model.QueryExecution{}, fmt.Errorf("inserting execution of query %q: %w", e.QueryID, err)
	}

	created, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.QueryExecution])
	if err != nil {
		return model.QueryExecution{}, fmt.Errorf("inserting execution of query %q: %w", e.QueryID, err)
	}
	return created, nil
}

// ListByQuery joins queries so a caller only ever sees executions of its own workspace's queries.
func (r *QueryExecutionRepo) ListByQuery(
	ctx context.Context,
	workspaceID, queryID string,
) ([]model.QueryExecution, error) {
	rows, err := r.db.Query(ctx,
		`SELECT qe.* FROM query_executions qe
		JOIN queries q ON q.id = qe.query_id
		WHERE q.workspace_id = $1 AND qe.query_id = $2
		ORDER BY qe.created_at DESC`,
		workspaceID, queryID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing executions of query %q: %w", queryID, err)
	}

	executions, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.QueryExecution])
	if isInvalidInput(err) {
		return []model.QueryExecution{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("listing executions of query %q: %w", queryID, err)
	}
	return executions, nil
}
