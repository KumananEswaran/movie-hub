// Package service holds the business rules, independent of HTTP and MongoDB.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
)

const unranked = 999

var ErrUnknownRanking = errors.New("model reply matched no ranking")

type MovieStore interface {
	List(ctx context.Context, search string, page, limit int64) ([]models.Movie, int64, error)
	Update(ctx context.Context, imdbID string, changes models.MovieUpdate) error
	Delete(ctx context.Context, imdbID string) error
	AddGenre(ctx context.Context, genre models.Genre) error
	Get(ctx context.Context, imdbID string) (models.Movie, error)
	Insert(ctx context.Context, movie models.Movie) (any, error)
	UpdateReview(ctx context.Context, imdbID, review string, ranking models.Ranking) error
	ByGenres(ctx context.Context, genres []string, limit int64) ([]models.Movie, error)
	Genres(ctx context.Context) ([]models.Genre, error)
	Rankings(ctx context.Context) ([]models.Ranking, error)
}

type Classifier interface {
	Classify(ctx context.Context, review string, labels []string) (string, error)
}

type Movies struct {
	MovieStore
	users      UserStore
	classifier Classifier
	limit      int64
}

func NewMovies(store MovieStore, users UserStore, classifier Classifier, recommendedLimit int64) *Movies {
	return &Movies{MovieStore: store, users: users, classifier: classifier, limit: recommendedLimit}
}

// Review ranks an admin review with the model and saves both.
func (s *Movies) Review(ctx context.Context, imdbID, review string) (models.Ranking, error) {
	// Check the movie first so a wrong ID doesn't cost a model call.
	if _, err := s.Get(ctx, imdbID); err != nil {
		return models.Ranking{}, err
	}

	ranking, err := s.Rank(ctx, review)
	if err != nil {
		return models.Ranking{}, err
	}

	if err := s.UpdateReview(ctx, imdbID, review, ranking); err != nil {
		return models.Ranking{}, err
	}
	return ranking, nil
}

func (s *Movies) Rank(ctx context.Context, text string) (models.Ranking, error) {
	rankings, err := s.Rankings(ctx)
	if err != nil {
		return models.Ranking{}, err
	}

	var labels []string
	for _, r := range rankings {
		if r.RankingValue != unranked {
			labels = append(labels, r.RankingName)
		}
	}

	reply, err := s.classifier.Classify(ctx, text, labels)
	if err != nil {
		return models.Ranking{}, fmt.Errorf("classify review: %w", err)
	}

	ranking, ok := matchRanking(reply, rankings)
	if !ok {
		return models.Ranking{}, fmt.Errorf("%w: %q", ErrUnknownRanking, reply)
	}
	return ranking, nil
}

func (s *Movies) Recommended(ctx context.Context, userID string) ([]models.Movie, error) {
	user, err := s.users.ByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	genres := make([]string, 0, len(user.FavouriteGenres))
	for _, g := range user.FavouriteGenres {
		genres = append(genres, g.GenreName)
	}
	return s.ByGenres(ctx, genres, s.limit)
}

func matchRanking(reply string, rankings []models.Ranking) (models.Ranking, bool) {
	reply = strings.Trim(strings.TrimSpace(reply), `."'`)
	for _, r := range rankings {
		if r.RankingValue != unranked && strings.EqualFold(reply, r.RankingName) {
			return r, true
		}
	}
	return models.Ranking{}, false
}
