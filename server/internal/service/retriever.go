package service

import (
	"context"
	"fmt"
	"time"

	"github.com/pgvector/pgvector-go"

	"github.com/akshaymundra/ai-text-to-nosql/internal/dynamoschema"
	"github.com/akshaymundra/ai-text-to-nosql/internal/model"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/retrieval"
)

// Starting values; retune them from the retrieval score over the eval cases.
const (
	retrievalPatternLimit = 5
	RetrievalMaxTables    = 3
)

type Retrieved struct {
	Tables         []dynamoschema.Table
	Patterns       []model.RetrievedPattern
	EmbedDuration  time.Duration
	SearchDuration time.Duration
}

func (r *Retriever) Retrieve(ctx context.Context, workspaceID, request string) (Retrieved, error) {
	embedStart := time.Now()
	vectors, err := r.embedder.Embed(ctx, r.embeddingModel, []string{retrieval.QueryText(request)})
	if err != nil {
		return Retrieved{}, fmt.Errorf("embedding request: %w", err)
	}
	embedDuration := time.Since(embedStart)

	searchStart := time.Now()
	matches, err := r.patterns.Search(
		ctx,
		workspaceID,
		pgvector.NewVector(vectors[0]),
		r.embeddingModel,
		retrievalPatternLimit,
	)
	if err != nil {
		return Retrieved{}, err
	}
	searchDuration := time.Since(searchStart)

	ranked := make([]dynamoschema.Table, len(matches))
	patterns := make([]model.RetrievedPattern, len(matches))
	for i, m := range matches {
		ranked[i] = m.Definition
		patterns[i] = model.RetrievedPattern{AccessPatternID: m.ID, Distance: m.Distance}
	}
	return Retrieved{
		Tables:         retrieval.SelectTables(ranked, RetrievalMaxTables),
		Patterns:       patterns,
		EmbedDuration:  embedDuration,
		SearchDuration: searchDuration,
	}, nil
}
