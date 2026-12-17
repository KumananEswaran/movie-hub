package service

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/repository"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/tmdb"
)

type fakeCatalog struct {
	Catalog
	running, peak atomic.Int32
}

func (f *fakeCatalog) Details(_ context.Context, id int) (tmdb.Details, error) {
	now := f.running.Add(1)
	defer f.running.Add(-1)
	for {
		peak := f.peak.Load()
		if now <= peak || f.peak.CompareAndSwap(peak, now) {
			break
		}
	}
	time.Sleep(10 * time.Millisecond)

	d := tmdb.Details{BackdropPath: "wide", ImdbID: "tt" + string(rune('a'+id)), Title: "M", PosterPath: "p", YouTubeID: "y", Genres: []string{"Drama", "Science Fiction", "Western"}}
	switch id {
	case 1:
		return tmdb.Details{}, errors.New("boom")
	case 2:
		d.YouTubeID = ""
	case 3:
		d.ImdbID = "existing"
	}
	return d, nil
}

type importStore struct {
	MovieStore
	inserted []models.Movie
	added    []models.Genre
	updated  []models.MovieUpdate
}

func (s *importStore) Update(_ context.Context, _ string, u models.MovieUpdate) error {
	s.updated = append(s.updated, u)
	return nil
}
func (s *importStore) Genres(context.Context) ([]models.Genre, error) {
	return []models.Genre{{GenreID: 4, GenreName: "drama"}, {GenreID: 7, GenreName: "Sci-Fi"}}, nil
}
func (s *importStore) Rankings(context.Context) ([]models.Ranking, error) { return testRankings, nil }
func (s *importStore) Get(_ context.Context, id string) (models.Movie, error) {
	if id == "existing" {
		return models.Movie{}, nil
	}
	return models.Movie{}, repository.ErrNotFound
}
func (s *importStore) Insert(_ context.Context, m models.Movie) (any, error) {
	s.inserted = append(s.inserted, m)
	return nil, nil
}
func (s *importStore) AddGenre(_ context.Context, g models.Genre) error {
	s.added = append(s.added, g)
	return nil
}

func TestImport(t *testing.T) {
	catalog, store := &fakeCatalog{}, &importStore{}
	ids := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}

	results, err := NewImporter(catalog, store).Import(context.Background(), ids)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{StatusFailed, StatusFailed, StatusSkipped, StatusImported}
	for i, status := range want {
		if results[i].Status != status {
			t.Errorf("id %d: status = %s, want %s", ids[i], results[i].Status, status)
		}
	}
	if len(store.updated) != 1 || store.updated[0].BackdropPath != "wide" {
		t.Errorf("backdrop updates = %v", store.updated)
	}
	if len(store.inserted) != 9 {
		t.Errorf("inserted = %d, want 9", len(store.inserted))
	}
	if len(store.added) != 1 || store.added[0] != (models.Genre{GenreID: 8, GenreName: "Western"}) {
		t.Errorf("added genres = %v", store.added)
	}
	if peak := catalog.peak.Load(); peak < 2 || peak > maxConcurrentFetches {
		t.Errorf("peak concurrent fetches = %d", peak)
	}
}
