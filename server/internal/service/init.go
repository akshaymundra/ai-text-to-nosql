package service

import (
	"context"
	"time"

	"github.com/pgvector/pgvector-go"

	"github.com/akshaymundra/ai-text-to-nosql/internal/integrations/dynamodb"
	"github.com/akshaymundra/ai-text-to-nosql/internal/integrations/ollama"
	"github.com/akshaymundra/ai-text-to-nosql/internal/model"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/compiler"
)

type tableSchemaStore interface {
	Save(ctx context.Context, schema model.TableSchema, patterns []model.AccessPattern) (model.TableSchema, error)
	Get(ctx context.Context, workspaceID, tableName string) (model.TableSchema, error)
	List(ctx context.Context, workspaceID string) ([]model.TableSchema, error)
	Delete(ctx context.Context, workspaceID, tableName string) error
}

type accessPatternSearcher interface {
	Search(
		ctx context.Context,
		workspaceID string,
		embedding pgvector.Vector,
		embeddingModel string,
		limit int,
	) ([]model.AccessPatternMatch, error)
}

type chatter interface {
	Chat(ctx context.Context, req ollama.ChatRequest) (ollama.ChatResult, error)
}

type queryRunner interface {
	Run(ctx context.Context, workspaceID, request string, now time.Time) (Run, error)
}

type queryStore interface {
	Create(ctx context.Context, q model.Query) (model.Query, error)
	Get(ctx context.Context, workspaceID, queryID string) (model.Query, error)
	List(ctx context.Context, workspaceID string, limit int) ([]model.Query, error)
}

type executionStore interface {
	Create(ctx context.Context, e model.QueryExecution) (model.QueryExecution, error)
	ListByQuery(ctx context.Context, workspaceID, queryID string) ([]model.QueryExecution, error)
}

type workspaceReader interface {
	GetByID(ctx context.Context, id string) (model.Workspace, error)
}

type queryExecutor interface {
	QueryUpTo(
		ctx context.Context,
		conn dynamodb.Connection,
		input compiler.QueryInput,
		startKey map[string]compiler.AttributeValue,
		want int,
	) (dynamodb.Page, error)
}

type embedder interface {
	Embed(ctx context.Context, model string, inputs []string) ([][]float32, error)
}

type workspaceStore interface {
	Create(ctx context.Context, ws model.Workspace) (model.Workspace, error)
	GetByName(ctx context.Context, name string) (model.Workspace, error)
}

type AuthService struct {
	workspaces           workspaceStore
	jwtSecret            []byte
	tokenTTL             time.Duration
	allowLocalConnection bool
}

func NewAuthService(
	workspaces workspaceStore,
	jwtSecret string,
	tokenTTL time.Duration,
	allowLocalConnection bool,
) *AuthService {
	return &AuthService{
		workspaces:           workspaces,
		jwtSecret:            []byte(jwtSecret),
		tokenTTL:             tokenTTL,
		allowLocalConnection: allowLocalConnection,
	}
}

type Retriever struct {
	patterns       accessPatternSearcher
	embedder       embedder
	embeddingModel string
}

func NewRetriever(patterns accessPatternSearcher, embedder embedder, embeddingModel string) *Retriever {
	return &Retriever{
		patterns:       patterns,
		embedder:       embedder,
		embeddingModel: embeddingModel,
	}
}

type Extractor struct {
	chat  chatter
	model string
	seed  int
}

func NewExtractor(chat chatter, model string, seed int) *Extractor {
	return &Extractor{chat: chat, model: model, seed: seed}
}

type FieldSuggester struct {
	embedder       embedder
	embeddingModel string
}

func NewFieldSuggester(embedder embedder, embeddingModel string) *FieldSuggester {
	return &FieldSuggester{embedder: embedder, embeddingModel: embeddingModel}
}

type QueryRunner struct {
	retriever *Retriever
	extractor *Extractor
	suggester *FieldSuggester
}

func NewQueryRunner(retriever *Retriever, extractor *Extractor, suggester *FieldSuggester) *QueryRunner {
	return &QueryRunner{retriever: retriever, extractor: extractor, suggester: suggester}
}

type WorkspaceService struct {
	allowLocalConnection bool
}

func NewWorkspaceService(allowLocalConnection bool) *WorkspaceService {
	return &WorkspaceService{allowLocalConnection: allowLocalConnection}
}

type TableSchemaService struct {
	schemas        tableSchemaStore
	embedder       embedder
	embeddingModel string
}

func NewTableSchemaService(schemas tableSchemaStore, embedder embedder, embeddingModel string) *TableSchemaService {
	return &TableSchemaService{
		schemas:        schemas,
		embedder:       embedder,
		embeddingModel: embeddingModel,
	}
}

type QueryService struct {
	runner               queryRunner
	queries              queryStore
	schemas              tableSchemaStore
	executions           executionStore
	workspaces           workspaceReader
	executor             queryExecutor
	extractionModel      string
	allowLocalConnection bool
}

type QueryServiceDeps struct {
	Runner               queryRunner
	Queries              queryStore
	Schemas              tableSchemaStore
	Executions           executionStore
	Workspaces           workspaceReader
	Executor             queryExecutor
	ExtractionModel      string
	AllowLocalConnection bool
}

func NewQueryService(deps QueryServiceDeps) *QueryService {
	return &QueryService{
		runner:               deps.Runner,
		queries:              deps.Queries,
		schemas:              deps.Schemas,
		executions:           deps.Executions,
		workspaces:           deps.Workspaces,
		executor:             deps.Executor,
		extractionModel:      deps.ExtractionModel,
		allowLocalConnection: deps.AllowLocalConnection,
	}
}
