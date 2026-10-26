package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/akshaymundra/ai-text-to-nosql/internal/model"
)

type QueryRepo struct {
	db *pgxpool.Pool
}

func NewQueryRepo(db *pgxpool.Pool) *QueryRepo {
	return &QueryRepo{db: db}
}

func (r *QueryRepo) Create(ctx context.Context, q model.Query) (model.Query, error) {
	rows, err := r.db.Query(ctx,
		`INSERT INTO queries (
			workspace_id, table_schema_id, user_text, retrieved, ir, status, rejection_code, rejection_field,
			rejections, table_name, index_name, schema_hash, query_input, warnings, explanation, llm_model,
			prompt_version, latency_ms
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
		RETURNING *`,
		q.WorkspaceID, q.TableSchemaID, q.UserText, q.Retrieved, q.IR, q.Status, q.RejectionCode, q.RejectionField,
		q.Rejections, q.TableName, q.IndexName, q.SchemaHash, q.QueryInput, q.Warnings, q.Explanation, q.LLMModel,
		q.PromptVersion, q.LatencyMS,
	)
	if err != nil {
		return model.Query{}, fmt.Errorf("inserting query: %w", err)
	}

	created, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.Query])
	if err != nil {
		return model.Query{}, fmt.Errorf("inserting query: %w", err)
	}
	return created, nil
}

func (r *QueryRepo) Get(ctx context.Context, workspaceID, queryID string) (model.Query, error) {
	rows, err := r.db.Query(ctx,
		`SELECT * FROM queries WHERE workspace_id = $1 AND id = $2`,
		workspaceID, queryID,
	)
	if err != nil {
		return model.Query{}, fmt.Errorf("getting query %q: %w", queryID, err)
	}

	q, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.Query])
	if errors.Is(err, pgx.ErrNoRows) || isInvalidInput(err) {
		return model.Query{}, ErrNotFound
	}
	if err != nil {
		return model.Query{}, fmt.Errorf("getting query %q: %w", queryID, err)
	}
	return q, nil
}

func (r *QueryRepo) List(ctx context.Context, workspaceID string, limit int) ([]model.Query, error) {
	rows, err := r.db.Query(ctx,
		`SELECT * FROM queries WHERE workspace_id = $1 ORDER BY created_at DESC LIMIT $2`,
		workspaceID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("listing queries: %w", err)
	}

	queries, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.Query])
	if err != nil {
		return nil, fmt.Errorf("listing queries: %w", err)
	}
	return queries, nil
}
