package service

import (
	"context"
	"errors"
	"strings"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/repository"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/tmdb"
	"golang.org/x/sync/errgroup"
)

const (
	StatusImported = "imported"
	StatusSkipped  = "skipped"
	StatusFailed   = "failed"

	maxConcurrentFetches = 5
)

type Catalog interface {
	Search(ctx context.Context, query string) ([]tmdb.Result, error)
	Details(ctx context.Context, id int) (tmdb.Details, error)
}

type ImportResult struct {
	TMDBID int    `json:"tmdb_id"`
	ImdbID string `json:"imdb_id,omitempty"`
	Title  string `json:"title,omitempty"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

type Importer struct {
	Catalog
	store MovieStore
}

func NewImporter(catalog Catalog, store MovieStore) *Importer {
	return &Importer{Catalog: catalog, store: store}
}

// Import fetches movies concurrently and saves them, reporting one result per ID.
func (s *Importer) Import(ctx context.Context, ids []int) ([]ImportResult, error) {
	genres, err := s.store.Genres(ctx)
	if err != nil {
		return nil, err
	}
	rankings, err := s.store.Rankings(ctx)
	if err != nil {
		return nil, err
	}

	details := make([]tmdb.Details, len(ids))
	fetchErrs := make([]error, len(ids))

	var group errgroup.Group
	group.SetLimit(maxConcurrentFetches)
	for i, id := range ids {
		group.Go(func() error {
			details[i], fetchErrs[i] = s.Details(ctx, id)
			return nil
		})
	}
	_ = group.Wait()

	// Saving is sequential so two movies can't create the same new genre.
	results := make([]ImportResult, len(ids))
	for i, id := range ids {
		results[i] = ImportResult{TMDBID: id, ImdbID: details[i].ImdbID, Title: details[i].Title}
		if fetchErrs[i] != nil {
			results[i].Status, results[i].Reason = StatusFailed, "could not fetch from TMDB"
			continue
		}
		results[i].Status, results[i].Reason = s.save(ctx, details[i], &genres, unrankedFrom(rankings))
	}
	return results, nil
}

func (s *Importer) save(ctx context.Context, d tmdb.Details, genres *[]models.Genre, ranking models.Ranking) (status, reason string) {
	switch {
	case d.ImdbID == "":
		return StatusFailed, "no IMDb ID"
	case d.PosterPath == "":
		return StatusFailed, "no poster"
	case d.YouTubeID == "":
		return StatusFailed, "no trailer"
	case len(d.Genres) == 0:
		return StatusFailed, "no genre"
	}

	existing, err := s.store.Get(ctx, d.ImdbID)
	if err == nil {
		// Movies saved before wide images were stored get theirs filled in.
		if existing.BackdropPath == "" && d.BackdropPath != "" {
			if err := s.store.Update(ctx, d.ImdbID, models.MovieUpdate{BackdropPath: d.BackdropPath}); err != nil {
				return StatusFailed, "database error"
			}
		}
		return StatusSkipped, "already exists"
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return StatusFailed, "database error"
	}

	movie := models.Movie{
		BackdropPath: d.BackdropPath,
		ImdbID:       d.ImdbID,
		Title:        d.Title,
		PosterPath:   d.PosterPath,
		YouTubeID:    d.YouTubeID,
		Ranking:      ranking,
	}
	for _, name := range d.Genres {
		genre, err := s.genre(ctx, name, genres)
		if err != nil {
			return StatusFailed, "database error"
		}
		movie.Genre = append(movie.Genre, genre)
	}

	_, err = s.store.Insert(ctx, movie)
	if errors.Is(err, repository.ErrDuplicate) {
		return StatusSkipped, "already exists"
	}
	if err != nil {
		return StatusFailed, "database error"
	}
	return StatusImported, ""
}

func (s *Importer) genre(ctx context.Context, name string, genres *[]models.Genre) (models.Genre, error) {
	if name == "Science Fiction" {
		name = "Sci-Fi"
	}

	nextID := 1
	for _, g := range *genres {
		if strings.EqualFold(g.GenreName, name) {
			return g, nil
		}
		nextID = max(nextID, g.GenreID+1)
	}

	genre := models.Genre{GenreID: nextID, GenreName: name}
	if err := s.store.AddGenre(ctx, genre); err != nil {
		return models.Genre{}, err
	}
	*genres = append(*genres, genre)
	return genre, nil
}

func unrankedFrom(rankings []models.Ranking) models.Ranking {
	for _, r := range rankings {
		if r.RankingValue == unranked {
			return r
		}
	}
	return models.Ranking{RankingValue: unranked, RankingName: "Not_Ranked"}
}
