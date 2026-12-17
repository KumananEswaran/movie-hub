package handler

import (
	"errors"
	"net/http"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/middleware"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/repository"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/service"
	"github.com/gin-gonic/gin"
)

// Comfortably above the longest review, so huge bodies are never read in full.
const maxReviewBody = 8 << 10

type reviewRequest struct {
	Text string `json:"text"`
}

func (h *Handler) listReviews(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()

	reviews, err := h.reviews.List(ctx, c.Param("imdb_id"))
	if err != nil {
		h.reviewError(c, err, "Movie not found", "Failed to fetch reviews")
		return
	}
	c.JSON(http.StatusOK, reviews)
}

func (h *Handler) createReview(c *gin.Context) {
	req, ok := bindReview(c)
	if !ok {
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()

	review, err := h.reviews.Create(ctx, c.Param("imdb_id"), c.GetString(middleware.UserIDKey), req.Text)
	if err != nil {
		h.reviewError(c, err, "Movie not found", "Failed to save review")
		return
	}
	// 202: the review is saved, but its ranking comes later.
	c.JSON(http.StatusAccepted, review)
}

func (h *Handler) editReview(c *gin.Context) {
	req, ok := bindReview(c)
	if !ok {
		return
	}
	ctx, cancel := requestContext(c)
	defer cancel()

	review, err := h.reviews.Edit(ctx, c.Param("id"), c.GetString(middleware.UserIDKey), req.Text)
	if err != nil {
		h.reviewError(c, err, "Review not found", "Failed to save review")
		return
	}
	c.JSON(http.StatusAccepted, review)
}

func (h *Handler) deleteReview(c *gin.Context) {
	ctx, cancel := requestContext(c)
	defer cancel()

	err := h.reviews.Delete(ctx, c.Param("id"), c.GetString(middleware.UserIDKey), c.GetString(middleware.RoleKey))
	if err != nil {
		h.reviewError(c, err, "Review not found", "Failed to delete review")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) reviewError(c *gin.Context, err error, notFound, failed string) {
	switch {
	case errors.Is(err, service.ErrReviewText):
		c.JSON(http.StatusBadRequest, gin.H{"error": "Write between 1 and 1000 characters"})
	case errors.Is(err, service.ErrNotOwner):
		c.JSON(http.StatusForbidden, gin.H{"error": "You can only change your own review"})
	case errors.Is(err, repository.ErrDuplicate):
		c.JSON(http.StatusConflict, gin.H{"error": "You have already reviewed this movie"})
	case errors.Is(err, repository.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": notFound})
	default:
		h.fail(c, http.StatusInternalServerError, failed, err)
	}
}

func bindReview(c *gin.Context) (reviewRequest, bool) {
	var req reviewRequest
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxReviewBody)
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return req, false
	}
	return req, true
}
