package service

import (
	"context"
	"errors"
	"testing"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/auth"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/repository"
)

var testRankings = []models.Ranking{
	{RankingValue: 1, RankingName: "Excellent"},
	{RankingValue: 2, RankingName: "Good"},
	{RankingValue: 999, RankingName: "Not_Ranked"},
}

type fakeMovies struct {
	MovieStore
	saved *models.Ranking
}

func (f *fakeMovies) Get(context.Context, string) (models.Movie, error) { return models.Movie{}, nil }
func (f *fakeMovies) Rankings(context.Context) ([]models.Ranking, error) {
	return testRankings, nil
}
func (f *fakeMovies) UpdateReview(_ context.Context, _, _ string, r models.Ranking) error {
	f.saved = &r
	return nil
}

type fakeClassifier string

func (f fakeClassifier) Classify(context.Context, string, []string) (string, error) {
	return string(f), nil
}

func TestReviewRanking(t *testing.T) {
	tests := []struct {
		name  string
		reply string
		want  int
		err   error
	}{
		{"exact", "Good", 2, nil},
		{"extra punctuation and case", " excellent.\n", 1, nil},
		{"unknown reply is not saved", "It is quite good", 0, ErrUnknownRanking},
		{"unranked is not a valid answer", "Not_Ranked", 0, ErrUnknownRanking},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeMovies{}
			movies := NewMovies(store, nil, fakeClassifier(tt.reply), 5)

			got, err := movies.Review(context.Background(), "tt1", "review")
			if !errors.Is(err, tt.err) {
				t.Fatalf("error = %v, want %v", err, tt.err)
			}
			if got.RankingValue != tt.want {
				t.Errorf("ranking value = %d, want %d", got.RankingValue, tt.want)
			}
			if (store.saved != nil) != (tt.err == nil) {
				t.Errorf("saved = %v", store.saved)
			}
		})
	}
}

type fakeUsers struct{ user *models.User }

func (f *fakeUsers) ByEmail(_ context.Context, email string) (models.User, error) {
	if f.user == nil || f.user.Email != email {
		return models.User{}, repository.ErrNotFound
	}
	return *f.user, nil
}
func (f *fakeUsers) ByID(context.Context, string) (models.User, error) { return *f.user, nil }
func (f *fakeUsers) Insert(_ context.Context, u models.User) (any, error) {
	f.user = &u
	return u.UserID, nil
}
func (f *fakeUsers) SetTokens(_ context.Context, _, access, refresh string) error {
	f.user.Token, f.user.RefreshToken = access, refresh
	return nil
}

func (f *fakeUsers) SetPassword(_ context.Context, _, hash string) error {
	f.user.Password = hash
	return nil
}

func TestAccountLifecycle(t *testing.T) {
	ctx := context.Background()
	store := &fakeUsers{}
	users := NewUsers(store, auth.NewManager("access", "refresh"))
	input := models.User{Email: "a@b.com", Password: "secret1", Role: "ADMIN", UserID: "chosen"}

	if _, err := users.Register(ctx, input); err != nil {
		t.Fatal(err)
	}
	if store.user.Role != "USER" || store.user.UserID == "chosen" || store.user.Password == "secret1" {
		t.Fatalf("unsafe user stored: %+v", store.user)
	}
	if _, err := users.Register(ctx, input); !errors.Is(err, repository.ErrDuplicate) {
		t.Fatalf("second register error = %v", err)
	}
	if _, _, err := users.Login(ctx, "a@b.com", "wrong"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong password error = %v", err)
	}

	_, first, err := users.Login(ctx, "a@b.com", "secret1")
	if err != nil {
		t.Fatal(err)
	}
	second, err := users.Refresh(ctx, first.Refresh)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := users.Refresh(ctx, first.Refresh); !errors.Is(err, ErrRevokedToken) {
		t.Fatalf("reused token error = %v", err)
	}
	if err := users.Logout(ctx, second); err != nil {
		t.Fatal(err)
	}
	if _, err := users.Refresh(ctx, second.Refresh); !errors.Is(err, ErrRevokedToken) {
		t.Fatalf("after logout error = %v", err)
	}
}
