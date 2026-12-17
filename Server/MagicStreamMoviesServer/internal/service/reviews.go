package service

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	MaxReviewLength = 1000
	reviewListLimit = 50
)

var (
	ErrReviewText = errors.New("review must be 1 to 1000 characters")
	ErrNotOwner   = errors.New("review belongs to another user")
)

type ReviewStore interface {
	ByMovie(ctx context.Context, imdbID string, limit int64) ([]models.Review, error)
	Get(ctx context.Context, id bson.ObjectID) (models.Review, error)
	Insert(ctx context.Context, review models.Review) (models.Review, error)
	Edit(ctx context.Context, id bson.ObjectID, text string, now time.Time) (models.Review, error)
	Delete(ctx context.Context, id bson.ObjectID) error
}

type MovieGetter interface {
	Get(ctx context.Context, imdbID string) (models.Movie, error)
}

type Reviews struct {
	store  ReviewStore
	movies MovieGetter
	users  UserStore
	wake   func()
}

// NewReviews takes wake, which tells the workers a review is waiting.
func NewReviews(store ReviewStore, movies MovieGetter, users UserStore, wake func()) *Reviews {
	return &Reviews{store: store, movies: movies, users: users, wake: wake}
}

func (s *Reviews) List(ctx context.Context, imdbID string) ([]models.Review, error) {
	if _, err := s.movies.Get(ctx, imdbID); err != nil {
		return nil, err
	}
	return s.store.ByMovie(ctx, imdbID, reviewListLimit)
}

// Create only queues the review, so the caller never waits for the model.
func (s *Reviews) Create(ctx context.Context, imdbID, userID, text string) (models.Review, error) {
	text, err := cleanReview(text)
	if err != nil {
		return models.Review{}, err
	}
	if _, err := s.movies.Get(ctx, imdbID); err != nil {
		return models.Review{}, err
	}
	user, err := s.users.ByID(ctx, userID)
	if err != nil {
		return models.Review{}, err
	}

	now := time.Now()
	review, err := s.store.Insert(ctx, models.Review{
		ImdbID:    imdbID,
		UserID:    userID,
		Author:    user.FirstName,
		Text:      text,
		Status:    models.ReviewPending,
		RunAfter:  now,
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		return models.Review{}, err
	}
	s.wake()
	return review, nil
}

func (s *Reviews) Edit(ctx context.Context, id, userID, text string) (models.Review, error) {
	text, err := cleanReview(text)
	if err != nil {
		return models.Review{}, err
	}
	review, err := s.find(ctx, id)
	if err != nil {
		return models.Review{}, err
	}
	if review.UserID != userID {
		return models.Review{}, ErrNotOwner
	}

	edited, err := s.store.Edit(ctx, review.ID, text, time.Now())
	if err != nil {
		return models.Review{}, err
	}
	s.wake()
	return edited, nil
}

// Delete lets admins remove any review, but editing stays with the author.
func (s *Reviews) Delete(ctx context.Context, id, userID, role string) error {
	review, err := s.find(ctx, id)
	if err != nil {
		return err
	}
	if review.UserID != userID && role != "ADMIN" {
		return ErrNotOwner
	}
	return s.store.Delete(ctx, review.ID)
}

func (s *Reviews) find(ctx context.Context, id string) (models.Review, error) {
	objectID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return models.Review{}, repository.ErrNotFound
	}
	return s.store.Get(ctx, objectID)
}

func cleanReview(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > MaxReviewLength {
		return "", ErrReviewText
	}
	return text, nil
}
