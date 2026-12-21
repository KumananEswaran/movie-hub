package handler

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/auth"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/middleware"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/service"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	movies   *service.Movies
	users    *service.Users
	reviews  *service.Reviews
	importer *service.Importer
	log      *slog.Logger
}

func NewRouter(movies *service.Movies, users *service.Users, reviews *service.Reviews, importer *service.Importer, tokens *auth.Manager, origins []string, proxyHops int, log *slog.Logger) (*gin.Engine, error) {
	h := &Handler{movies: movies, users: users, reviews: reviews, importer: importer, log: log}

	router := gin.New()
	// Forwarded headers are read only through ClientIP, with a set number of trusted hops.
	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, err
	}

	// CORS also rejects unknown origins with 403, which blocks cross-site form posts.
	router.Use(middleware.Logger(log, proxyHops), gin.Recovery(), cors.New(cors.Config{
		AllowOrigins:     origins,
		AllowMethods:     []string{"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length", totalHeader},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.GET("/hello", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello, MagicStreamMovies")
	})
	router.GET("/movies", h.listMovies)
	router.GET("/movie/:imdb_id", h.getMovie)
	router.GET("/movie/:imdb_id/reviews", h.listReviews)
	router.GET("/genres", h.listGenres)
	router.POST("/register", h.register)
	router.POST("/login", middleware.RateLimit(12*time.Second, 5, middleware.ByIP(proxyHops)), h.login)
	router.POST("/logout", h.logout)
	router.POST("/refresh", h.refresh)

	protected := router.Group("/", middleware.Auth(tokens))
	protected.GET("/recommendedmovies", h.recommendedMovies)
	reviewLimit := middleware.RateLimit(20*time.Second, 5, middleware.ByUser)
	protected.POST("/movie/:imdb_id/reviews", reviewLimit, h.createReview)
	protected.PATCH("/reviews/:id", reviewLimit, h.editReview)
	protected.DELETE("/reviews/:id", h.deleteReview)

	admin := protected.Group("/", middleware.RequireAdmin())
	admin.POST("/addmovie", h.addMovie)
	admin.PATCH("/updatereview/:imdb_id", h.updateReview)
	admin.PATCH("/movie/:imdb_id", h.editMovie)
	admin.DELETE("/movie/:imdb_id", h.deleteMovie)
	admin.GET("/admin/tmdb/search", h.searchTMDB)
	admin.POST("/admin/tmdb/import", h.importTMDB)

	return router, nil
}

// fail logs the cause and sends the client only a safe message.
func (h *Handler) fail(c *gin.Context, status int, message string, err error) {
	h.log.Error(message, "path", c.Request.URL.Path, "error", err)
	c.JSON(status, gin.H{"error": message})
}
