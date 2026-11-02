package main

import (
	"context"
	"fmt"

	"github.com/akshaymundra/ai-text-to-nosql/evals"
	"github.com/akshaymundra/ai-text-to-nosql/internal/dynamoschema"
	"github.com/akshaymundra/ai-text-to-nosql/internal/integrations/dynamodb"
	"github.com/akshaymundra/ai-text-to-nosql/internal/model"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/compiler"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/extraction"
)

type rowFetcher struct {
	client *dynamodb.Client
	conn   dynamodb.Connection
	tables []dynamoschema.Table
}

// caseRows runs the case's reference query and the extracted one on DynamoDB Local.
func (f rowFetcher) caseRows(ctx context.Context, c evals.Case, got service.QueryResult) (evals.Rows, error) {
	reference, err := service.BuildQuery(
		extraction.Extraction{Query: c.IR, UnmappedTerms: c.UnmappedTerms},
		f.tables,
		service.DefaultQueryLimit,
	)
	if err != nil {
		return evals.Rows{}, fmt.Errorf("building reference query: %w", err)
	}
	expected, err := f.allRows(ctx, reference)
	if err != nil {
		return evals.Rows{}, fmt.Errorf("reference query: %w", err)
	}
	gotRows, err := f.allRows(ctx, got)
	if err != nil {
		return evals.Rows{}, fmt.Errorf("extracted query: %w", err)
	}
	return evals.Rows{Expected: expected, Got: gotRows}, nil
}

// allRows reads every page: Limit ends a page early, and the score needs every matching row.
func (f rowFetcher) allRows(ctx context.Context, result service.QueryResult) ([]map[string]any, error) {
	if result.Status != model.QueryStatusValid {
		return nil, nil
	}
	var items []map[string]any
	var startKey map[string]compiler.AttributeValue
	for {
		page, err := f.client.Query(ctx, f.conn, *result.Query, startKey)
		if err != nil {
			return nil, err
		}
		items = append(items, page.Items...)
		if page.LastEvaluatedKey == nil {
			return items, nil
		}
		startKey = page.LastEvaluatedKey
	}
}
