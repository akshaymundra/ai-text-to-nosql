package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/akshaymundra/ai-text-to-nosql/internal/config"
	"github.com/akshaymundra/ai-text-to-nosql/internal/integrations/ollama"
	"github.com/akshaymundra/ai-text-to-nosql/internal/postgres"
	"github.com/akshaymundra/ai-text-to-nosql/internal/routes"
	"github.com/akshaymundra/ai-text-to-nosql/internal/service/extraction"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type App struct {
	config *config.Config
	router http.Handler
	logger *zap.Logger
	db     *pgxpool.Pool
}

func NewApp(ctx context.Context, cfg *config.Config) (*App, error) {
	logger, _ := zap.NewProduction()

	db, err := postgres.NewPool(ctx, cfg.DatabaseURL, cfg.DBPingTimeout)
	if err != nil {
		return nil, err
	}

	app := &App{
		config: cfg,
		logger: logger,
		db:     db,
	}

	ollamaClient := ollama.NewClient(cfg.OllamaURL, cfg.OllamaTimeout, cfg.OllamaKeepAlive)
	app.router = routes.NewRoutes(logger, db, ollamaClient, cfg)
	go warmUpModels(ctx, ollamaClient, cfg, logger)

	return app, nil
}

// warmUpModels loads both models while the server starts, and has the extraction model read today's static prompt
// (rules and date, no tables), so the first request pays neither the model load nor reading the rules. It runs in
// the background: the server serves immediately, and a failure only costs that speed-up.
func warmUpModels(ctx context.Context, client *ollama.Client, cfg *config.Config, logger *zap.Logger) {
	start := time.Now()
	if _, err := client.Embed(ctx, cfg.EmbeddingModel, []string{"warm up"}); err != nil {
		logger.Warn("loading embedding model", zap.String("model", cfg.EmbeddingModel), zap.Error(err))
	}
	if err := client.WarmUpChat(ctx, cfg.ExtractionModel, extraction.SystemPrompt(nil, time.Now())); err != nil {
		logger.Warn("loading extraction model", zap.String("model", cfg.ExtractionModel), zap.Error(err))
	}
	logger.Info("models loaded",
		zap.String("embedding_model", cfg.EmbeddingModel),
		zap.String("extraction_model", cfg.ExtractionModel),
		zap.Duration("took", time.Since(start)),
	)
}

func (a *App) Close() {
	a.db.Close()
}

func (a *App) Start(ctx context.Context) error {
	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", a.config.ServerPort),
		Handler:      a.router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	a.logger.Info("starting server", zap.String("port", a.config.ServerPort))

	ch := make(chan error, 1)
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			ch <- fmt.Errorf("server error: %w", err)
		}
		close(ch)
	}()

	select {
	case err := <-ch:
		return err
	case <-ctx.Done():
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(ctx)
	}
}
