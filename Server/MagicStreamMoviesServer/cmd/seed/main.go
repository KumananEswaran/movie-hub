// Command seed adds demo movies and accounts to the configured database.
package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"time"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/auth"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/config"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/repository"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/seed"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/service"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/tmdb"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "seed failed:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.TMDBKey == "" {
		return tmdb.ErrNotConfigured
	}

	client, err := repository.Connect(ctx, cfg.MongoURI)
	if err != nil {
		return err
	}
	defer client.Disconnect(context.Background())

	db := client.Database(cfg.DatabaseName)
	if err := repository.EnsureIndexes(ctx, db); err != nil {
		return err
	}

	movies := repository.NewMovies(db)
	users := service.NewUsers(repository.NewUsers(db), auth.NewManager(cfg.AccessSecret, cfg.RefreshSecret))

	fmt.Println("seeding database:", cfg.DatabaseName)
	return seed.Run(ctx, os.Stdout, movies, service.NewImporter(tmdb.New(cfg.TMDBKey), movies), users, repository.NewReviews(db), []seed.Account{
		{Email: "demo.user@example.com", Password: password("DEMO_USER_PASSWORD"), Role: "USER"},
		{Email: "demo.admin@example.com", Password: password("DEMO_ADMIN_PASSWORD"), Role: "ADMIN"},
	})
}

// A random fallback means no admin password is ever published in the code.
func password(envName string) string {
	if value := os.Getenv(envName); len(value) >= 6 {
		return value
	}
	return rand.Text()[:12]
}
