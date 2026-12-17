package handler

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/tmdb"
	"github.com/gin-gonic/gin"
)

const importTimeout = 30 * time.Second

func (h *Handler) searchTMDB(c *gin.Context) {
	query := strings.TrimSpace(c.Query("q"))
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Search text is required"})
		return
	}

	ctx, cancel := requestContext(c)
	defer cancel()

	results, err := h.importer.Search(ctx, query)
	if err != nil {
		h.failTMDB(c, "TMDB search failed", err)
		return
	}
	c.JSON(http.StatusOK, results)
}

func (h *Handler) importTMDB(c *gin.Context) {
	var req struct {
		IDs []int `json:"ids" binding:"required,min=1,max=20,dive,gt=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Select between 1 and 20 movies"})
		return
	}
	slices.Sort(req.IDs)

	ctx, cancel := context.WithTimeout(c.Request.Context(), importTimeout)
	defer cancel()

	results, err := h.importer.Import(ctx, slices.Compact(req.IDs))
	if err != nil {
		h.failTMDB(c, "Import failed", err)
		return
	}
	c.JSON(http.StatusOK, results)
}

func (h *Handler) failTMDB(c *gin.Context, message string, err error) {
	if errors.Is(err, tmdb.ErrNotConfigured) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "TMDB is not configured on the server"})
		return
	}
	h.fail(c, http.StatusBadGateway, message, err)
}
