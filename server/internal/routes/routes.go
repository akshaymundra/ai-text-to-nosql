package routes

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/akshaymundra/ai-text-to-nosql/internal/config"
	"github.com/akshaymundra/ai-text-to-nosql/internal/integrations/dynamodb"
	"github.com/akshaymundra/ai-text-to-nosql/internal/integrations/ollama"
	appmiddleware "github.com/akshaymundra/ai-text-to-nosql/internal/middleware"
	"github.com/akshaymundra/ai-text-to-nosql/internal/repo"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service"
	"github.com/akshaymundra/ai-text-to-nosql/internal/utils"
)

func NewRoutes(logger *zap.Logger, db *pgxpool.Pool, ollamaClient *ollama.Client, cfg *config.Config) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RequestSize(utils.MaxBodyBytes))
	r.Use(utils.RequestLogger(logger))

	r.Use(cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-Id"},
		AllowCredentials: true,
		MaxAge:           300,
	}).Handler)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	r.Get("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ready"})
	})

	r.Route("/api/v1", registerRoutes(logger, db, ollamaClient, cfg))

	return r
}

func registerRoutes(
	logger *zap.Logger,
	db *pgxpool.Pool,
	ollamaClient *ollama.Client,
	cfg *config.Config,
) func(router chi.Router) {
	allowLocalConnection := cfg.AppEnv == config.EnvDevelopment
	authService := service.NewAuthService(
		repo.NewWorkspaceRepo(db),
		cfg.JWTSecret,
		cfg.JWTTTL,
		allowLocalConnection,
	)
	tableSchemaRepo := repo.NewTableSchemaRepo(db)
	tableSchemaService := service.NewTableSchemaService(tableSchemaRepo, ollamaClient, cfg.EmbeddingModel)
	queryRunner := service.NewQueryRunner(
		service.NewRetriever(repo.NewAccessPatternRepo(db), ollamaClient, cfg.EmbeddingModel),
		service.NewExtractor(ollamaClient, cfg.ExtractionModel, cfg.ExtractionSeed),
		service.NewFieldSuggester(ollamaClient, cfg.EmbeddingModel),
	)
	queryService := service.NewQueryService(service.QueryServiceDeps{
		Runner:               queryRunner,
		Queries:              repo.NewQueryRepo(db),
		Schemas:              tableSchemaRepo,
		Executions:           repo.NewQueryExecutionRepo(db),
		Workspaces:           repo.NewWorkspaceRepo(db),
		Executor:             dynamodb.NewClient(cfg.DynamoDBTimeout),
		ExtractionModel:      cfg.ExtractionModel,
		AllowLocalConnection: allowLocalConnection,
	})

	return func(r chi.Router) {
		r.Route("/auth", AuthRoutes(authService, logger))

		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.Authenticate(authService, logger))
			r.Route("/workspace", WorkspaceRoutes(logger, allowLocalConnection))
			r.Route("/schemas", TableSchemaRoutes(tableSchemaService, logger))
			r.Route("/queries", QueryRoutes(queryService, logger))
		})
	}
}
