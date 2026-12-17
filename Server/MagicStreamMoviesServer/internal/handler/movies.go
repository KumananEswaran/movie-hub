package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/middleware"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/repository"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

const (
	dbTimeout   = 10 * time.Second
	totalHeader = "X-Total-Count"
)

var validate = validator.New()

// requestContext is cancelled when the client disconnects or the timeout passes.
func requestContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), dbTimeout)
}

func (h *Handler) listMovies(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()

	page := queryInt(c, "page", 1, 10000)
	limit := queryInt(c, "limit", 12, 100)
	movies, total, err := h.movies.List(ctx, strings.TrimSpace(c.Query("q")), page, limit)
	if err != nil {
		h.fail(c, http.StatusInternalServerError, "Failed to fetch movies.", err)
		return
	}
	c.Header(totalHeader, strconv.FormatInt(total, 10))
	c.JSON(http.StatusOK, movies)
}

func (h *Handler) getMovie(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()

	movie, err := h.movies.Get(ctx, c.Param("imdb_id"))
	if errors.Is(err, repository.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Movie not found"})
		return
	}
	if err != nil {
		h.fail(c, http.StatusInternalServerError, "Failed to fetch movie", err)
		return
	}
	c.JSON(http.StatusOK, movie)
}

func (h *Handler) addMovie(c *gin.Context) {
	var movie models.Movie
	if err := c.ShouldBindJSON(&movie); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if err := validate.Struct(movie); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed", "details": err.Error()})
		return
	}

	movie.AudienceCount = 0
	ctx, cancel := requestContext(c)
	defer cancel()

	id, err := h.movies.Insert(ctx, movie)
	if errors.Is(err, repository.ErrDuplicate) {
		c.JSON(http.StatusConflict, gin.H{"error": "Movie already exists"})
		return
	}
	if err != nil {
		h.fail(c, http.StatusInternalServerError, "Failed to add movie", err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"InsertedID": id})
}

func (h *Handler) updateReview(c *gin.Context) {
	var req struct {
		AdminReview string `json:"admin_review"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.AdminReview) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	// No dbTimeout here: the model call is slower and has its own limit.
	ranking, err := h.movies.Review(c.Request.Context(), c.Param("imdb_id"), req.AdminReview)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Movie not found"})
	case errors.Is(err, service.ErrUnknownRanking):
		h.fail(c, http.StatusBadGateway, "Could not rank this review, please try again", err)
	case err != nil:
		h.fail(c, http.StatusInternalServerError, "Error updating review", err)
	default:
		c.JSON(http.StatusOK, gin.H{"ranking_name": ranking.RankingName, "admin_review": req.AdminReview})
	}
}

func (h *Handler) recommendedMovies(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()

	movies, err := h.movies.Recommended(ctx, c.GetString(middleware.UserIDKey))
	if err != nil {
		h.fail(c, http.StatusInternalServerError, "Error fetching recommended movies", err)
		return
	}
	c.JSON(http.StatusOK, movies)
}

func (h *Handler) listGenres(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()

	genres, err := h.movies.Genres(ctx)
	if err != nil {
		h.fail(c, http.StatusInternalServerError, "Error fetching movie genres", err)
		return
	}
	c.JSON(http.StatusOK, genres)
}

func (h *Handler) editMovie(c *gin.Context) {
	var changes models.MovieUpdate
	if err := c.ShouldBindJSON(&changes); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if err := validate.Struct(changes); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed", "details": err.Error()})
		return
	}
	if changes.Title == "" && changes.PosterPath == "" && changes.YouTubeID == "" && changes.BackdropPath == "" && len(changes.Genre) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nothing to update"})
		return
	}

	ctx, cancel := requestContext(c)
	defer cancel()

	h.respondToChange(c, h.movies.Update(ctx, c.Param("imdb_id"), changes), "Failed to update movie")
}

func (h *Handler) deleteMovie(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()

	h.respondToChange(c, h.movies.Delete(ctx, c.Param("imdb_id")), "Failed to delete movie")
}

func (h *Handler) respondToChange(c *gin.Context, err error, message string) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Movie not found"})
	case err != nil:
		h.fail(c, http.StatusInternalServerError, message, err)
	default:
		c.Status(http.StatusNoContent)
	}
}

func queryInt(c *gin.Context, name string, fallback, highest int64) int64 {
	n, err := strconv.ParseInt(c.Query(name), 10, 64)
	if err != nil || n < 1 {
		return fallback
	}
	return min(n, highest)
}
