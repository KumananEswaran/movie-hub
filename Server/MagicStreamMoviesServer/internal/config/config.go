package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	MongoURI         string
	DatabaseName     string
	AccessSecret     string
	RefreshSecret    string
	OpenAIKey        string
	TMDBKey          string
	PromptTemplate   string
	RecommendedLimit int64
	AllowedOrigins   []string
	ProxyHops        int
}

// Load reads .env (if present) and the environment once, at startup.
func Load() (Config, error) {
	_ = godotenv.Load(".env")

	cfg := Config{
		Port:             valueOr("PORT", "8080"),
		MongoURI:         os.Getenv("MONGODB_URI"),
		DatabaseName:     os.Getenv("DATABASE_NAME"),
		AccessSecret:     os.Getenv("SECRET_KEY"),
		RefreshSecret:    os.Getenv("SECRET_REFRESH_KEY"),
		OpenAIKey:        os.Getenv("OPENAI_API_KEY"),
		TMDBKey:          os.Getenv("TMDB_API_KEY"),
		PromptTemplate:   os.Getenv("BASE_PROMPT_TEMPLATE"),
		RecommendedLimit: 5,
	}

	if n, err := strconv.ParseInt(os.Getenv("RECOMMENDED_MOVIE_LIMIT"), 10, 64); err == nil && n > 0 {
		cfg.RecommendedLimit = n
	}

	if n, err := strconv.Atoi(os.Getenv("PROXY_HOPS")); err == nil && n > 0 {
		cfg.ProxyHops = n
	}

	for _, origin := range strings.Split(valueOr("ALLOWED_ORIGINS", "http://localhost:5173"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			cfg.AllowedOrigins = append(cfg.AllowedOrigins, origin)
		}
	}

	required := map[string]string{
		"MONGODB_URI":        cfg.MongoURI,
		"DATABASE_NAME":      cfg.DatabaseName,
		"SECRET_KEY":         cfg.AccessSecret,
		"SECRET_REFRESH_KEY": cfg.RefreshSecret,
	}
	for name, value := range required {
		if value == "" {
			return Config{}, fmt.Errorf("%s must be set", name)
		}
	}

	return cfg, nil
}

func valueOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
