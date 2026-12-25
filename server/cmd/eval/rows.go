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

// caseRows runs the case's reference query and the extracted one on DynamoDB Local, each for the item count its
// own request asked for.
func (f rowFetcher) caseRows(ctx context.Context, c evals.Case, run service.Run) (evals.Rows, error) {
	reference, err := service.BuildQuery(
		extraction.Extraction{Query: c.IR, UnmappedTerms: c.UnmappedTerms},
		f.tables,
		service.DefaultQueryLimit,
	)
	if err != nil {
		return evals.Rows{}, fmt.Errorf("building reference query: %w", err)
	}
	expected, err := f.allRows(ctx, reference, c.IR.Limit)
	if err != nil {
		return evals.Rows{}, fmt.Errorf("reference query: %w", err)
	}
	gotRows, err := f.allRows(ctx, run.Result, run.Extraction.Query.Limit)
	if err != nil {
		return evals.Rows{}, fmt.Errorf("extracted query: %w", err)
	}
	return evals.Rows{Expected: expected, Got: gotRows}, nil
}

// allRows reads every page, since Limit ends a page early and the score needs every matching row, or only the
// first want items when the request asked for a count.
func (f rowFetcher) allRows(ctx context.Context, result service.QueryResult, want int) ([]map[string]any, error) {
	if result.Status != model.QueryStatusValid {
		return nil, nil
	}
	var items []map[string]any
	var startKey map[string]compiler.AttributeValue
	for {
		page, err := f.client.QueryUpTo(ctx, f.conn, *result.Query, startKey, want)
		if err != nil {
			return nil, err
		}
		items = append(items, page.Items...)
		if want > 0 && len(items) >= want {
			return items[:want], nil
		}
		if page.LastEvaluatedKey == nil {
			return items, nil
		}
		startKey = page.LastEvaluatedKey
	}
}
