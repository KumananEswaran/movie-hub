package seed

import (
	"context"
	"io"
	"testing"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/repository"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/service"
)

type fake struct {
	rankings []models.Ranking
	users    map[string]models.User
	reviews  map[string]models.Movie
	writes   int
	audience map[string]models.Review
}

func (f *fake) IDByEmail(_ context.Context, email string) (string, error) { return email, nil }

func (f *fake) AddRanked(_ context.Context, r models.Review) error {
	key := r.ImdbID + "/" + r.UserID
	if _, ok := f.audience[key]; ok {
		return repository.ErrDuplicate
	}
	f.audience[key] = r
	return nil
}

func (f *fake) Rankings(context.Context) ([]models.Ranking, error) { return f.rankings, nil }
func (f *fake) AddRankings(_ context.Context, r []models.Ranking) error {
	f.rankings = append(f.rankings, r...)
	return nil
}
func (f *fake) Genres(context.Context) ([]models.Genre, error) {
	return []models.Genre{{GenreID: 1, GenreName: "Drama"}, {GenreID: 2, GenreName: "Horror"}}, nil
}
func (f *fake) Import(context.Context, []int) ([]service.ImportResult, error) {
	return []service.ImportResult{
		{TMDBID: 27205, ImdbID: "new", Status: service.StatusImported},
		{TMDBID: 597, ImdbID: "kept", Status: service.StatusSkipped},
		{TMDBID: 155, Status: service.StatusFailed},
	}, nil
}
func (f *fake) Get(_ context.Context, id string) (models.Movie, error) { return f.reviews[id], nil }
func (f *fake) UpdateReview(_ context.Context, id, review string, r models.Ranking) error {
	f.writes++
	f.reviews[id] = models.Movie{AdminReview: review, Ranking: r}
	return nil
}
func (f *fake) CreateAccount(_ context.Context, u models.User, role string) (any, error) {
	if _, ok := f.users[u.Email]; ok {
		return nil, repository.ErrDuplicate
	}
	u.Role = role
	f.users[u.Email] = u
	return nil, nil
}

func (f *fake) ResetPassword(_ context.Context, email, password string) error {
	u := f.users[email]
	u.Password = password
	f.users[email] = u
	return nil
}

func TestRunTwice(t *testing.T) {
	f := &fake{users: map[string]models.User{}, reviews: map[string]models.Movie{"kept": {AdminReview: "mine"}},
		audience: map[string]models.Review{}}
	demo := []Account{{"u@x.dev", "secret1", "USER"}, {"a@x.dev", "secret2", "ADMIN"}}

	for range 2 {
		if err := Run(context.Background(), io.Discard, f, f, f, f, demo); err != nil {
			t.Fatal(err)
		}
	}

	if len(f.rankings) != len(defaultRankings) || len(f.users) != 2+len(viewers) {
		t.Errorf("rankings = %d, users = %d", len(f.rankings), len(f.users))
	}
	if f.writes != 1 || f.reviews["new"].Ranking.RankingValue != 1 || f.reviews["kept"].AdminReview != "mine" {
		t.Errorf("writes = %d, reviews = %v", f.writes, f.reviews)
	}
	// Two movies imported or skipped, two reviews each, none for the failed one.
	if len(f.audience) != 4 {
		t.Errorf("audience reviews = %d, want 4", len(f.audience))
	}
	for _, r := range f.audience {
		if r.Status != models.ReviewDone || r.Ranking.RankingValue == 999 {
			t.Errorf("review = %+v", r)
		}
	}
	admin := f.users["a@x.dev"]
	if admin.Role != "ADMIN" || len(admin.FavouriteGenres) != 1 || admin.FavouriteGenres[0].GenreName != "Drama" {
		t.Errorf("admin = %+v", admin)
	}
}
