package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/ai"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/auth"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/config"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/handler"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/repository"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/service"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/tmdb"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/worker"
)

const reviewWorkers = 3

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	client, err := repository.Connect(ctx, cfg.MongoURI)
	if err != nil {
		return err
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.Disconnect(ctx); err != nil {
			log.Error("disconnect from MongoDB", "error", err)
		}
	}()

	db := client.Database(cfg.DatabaseName)
	if err := repository.EnsureIndexes(ctx, db); err != nil {
		log.Warn("unique indexes not created, check for duplicate documents", "error", err)
	}

	tokens := auth.NewManager(cfg.AccessSecret, cfg.RefreshSecret)
	userRepo := repository.NewUsers(db)
	movieRepo := repository.NewMovies(db)
	importer := service.NewImporter(tmdb.New(cfg.TMDBKey), movieRepo)
	movies := service.NewMovies(movieRepo, userRepo,
		ai.NewOpenAI(cfg.OpenAIKey, cfg.PromptTemplate), cfg.RecommendedLimit)

	reviewRepo := repository.NewReviews(db)
	pool := worker.New(reviewRepo, movies, log, reviewWorkers)
	reviews := service.NewReviews(reviewRepo, movieRepo, userRepo, pool.Wake)

	workersDone := make(chan struct{})
	go func() {
		pool.Run(ctx)
		close(workersDone)
	}()
	// Deferred after Disconnect, so it runs first and workers keep their database.
	defer func() {
		stop()
		<-workersDone
	}()

	router, err := handler.NewRouter(movies, service.NewUsers(userRepo, tokens), reviews, importer, tokens, cfg.AllowedOrigins, cfg.ProxyHops, log)
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      40 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- server.ListenAndServe() }()
	log.Info("listening", "address", server.Addr, "origins", cfg.AllowedOrigins)

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	// Let requests already in progress finish before exiting.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	log.Info("shut down cleanly")
	return nil
}
