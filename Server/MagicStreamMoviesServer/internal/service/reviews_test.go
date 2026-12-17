package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type fakeReviews struct {
	ReviewStore
	review  models.Review
	edited  bool
	deleted bool
}

func (f *fakeReviews) Get(_ context.Context, id bson.ObjectID) (models.Review, error) {
	if id != f.review.ID {
		return models.Review{}, repository.ErrNotFound
	}
	return f.review, nil
}
func (f *fakeReviews) Insert(_ context.Context, r models.Review) (models.Review, error) {
	f.review = r
	return r, nil
}
func (f *fakeReviews) Edit(context.Context, bson.ObjectID, string, time.Time) (models.Review, error) {
	f.edited = true
	return f.review, nil
}
func (f *fakeReviews) Delete(context.Context, bson.ObjectID) error {
	f.deleted = true
	return nil
}

func TestCreateReview(t *testing.T) {
	tests := []struct {
		name string
		text string
		err  error
	}{
		{"queued", "  Loved it  ", nil},
		{"blank", "   ", ErrReviewText},
		{"at the limit, counted in characters", strings.Repeat("é", MaxReviewLength), nil},
		{"too long", strings.Repeat("a", MaxReviewLength+1), ErrReviewText},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, woken := &fakeReviews{}, false
			users := &fakeUsers{user: &models.User{FirstName: "Priya"}}
			reviews := NewReviews(store, &fakeMovies{}, users, func() { woken = true })

			got, err := reviews.Create(context.Background(), "tt1", "u1", tt.text)
			if !errors.Is(err, tt.err) {
				t.Fatalf("error = %v, want %v", err, tt.err)
			}
			if woken != (tt.err == nil) {
				t.Errorf("workers woken = %v", woken)
			}
			if tt.err == nil && (got.Status != models.ReviewPending || got.Author != "Priya" || got.Text != strings.TrimSpace(tt.text)) {
				t.Errorf("review = %+v", got)
			}
		})
	}
}

func TestReviewOwnership(t *testing.T) {
	id := bson.NewObjectID()
	tests := []struct {
		name, user, role string
		editErr          error
		deleteErr        error
	}{
		{"author", "u1", "USER", nil, nil},
		{"another user", "u2", "USER", ErrNotOwner, ErrNotOwner},
		{"admin can delete but not edit", "u2", "ADMIN", ErrNotOwner, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeReviews{review: models.Review{ID: id, UserID: "u1"}}
			reviews := NewReviews(store, &fakeMovies{}, nil, func() {})

			_, err := reviews.Edit(context.Background(), id.Hex(), tt.user, "new text")
			if !errors.Is(err, tt.editErr) || store.edited != (tt.editErr == nil) {
				t.Errorf("edit: error = %v, edited = %v", err, store.edited)
			}
			err = reviews.Delete(context.Background(), id.Hex(), tt.user, tt.role)
			if !errors.Is(err, tt.deleteErr) || store.deleted != (tt.deleteErr == nil) {
				t.Errorf("delete: error = %v, deleted = %v", err, store.deleted)
			}
		})
	}

	reviews := NewReviews(&fakeReviews{}, &fakeMovies{}, nil, func() {})
	if err := reviews.Delete(context.Background(), "not-an-id", "u1", "USER"); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("bad id: %v", err)
	}
}
