// Package seed fills a database with demo movies and accounts.
package seed

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/repository"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/service"
)

// TMDB IDs of well-known films across several genres.
var MovieIDs = []int{
	27205, 157336, 155, 603, 680, 13, 550, 129, 862, 496243,
	120, 238, 597, 105, 8587, 244786, 324857, 419430, 313369, 14160,
}

var defaultRankings = []models.Ranking{
	{RankingValue: 1, RankingName: "Excellent"},
	{RankingValue: 2, RankingName: "Good"},
	{RankingValue: 3, RankingName: "Okay"},
	{RankingValue: 4, RankingName: "Bad"},
	{RankingValue: 5, RankingName: "Terrible"},
	{RankingValue: 999, RankingName: "Not_Ranked"},
}

var favouriteGenres = map[string]bool{"Action": true, "Drama": true, "Sci-Fi": true}

type Store interface {
	Rankings(ctx context.Context) ([]models.Ranking, error)
	AddRankings(ctx context.Context, rankings []models.Ranking) error
	Genres(ctx context.Context) ([]models.Genre, error)
	Get(ctx context.Context, imdbID string) (models.Movie, error)
	UpdateReview(ctx context.Context, imdbID, review string, ranking models.Ranking) error
}

type Importer interface {
	Import(ctx context.Context, ids []int) ([]service.ImportResult, error)
}

type Accounts interface {
	CreateAccount(ctx context.Context, user models.User, role string) (any, error)
	ResetPassword(ctx context.Context, email, password string) error
	IDByEmail(ctx context.Context, email string) (string, error)
}

type Account struct {
	Email    string
	Password string
	Role     string
}

// Run is safe to repeat: movies are left alone, and demo passwords are reset.
func Run(ctx context.Context, out io.Writer, store Store, importer Importer, accounts Accounts, reviews Reviews, demo []Account) error {
	rankings, err := store.Rankings(ctx)
	if err != nil {
		return fmt.Errorf("read rankings: %w", err)
	}
	if len(rankings) == 0 {
		if err := store.AddRankings(ctx, defaultRankings); err != nil {
			return fmt.Errorf("add rankings: %w", err)
		}
		fmt.Fprintln(out, "added default rankings")
	}

	results, err := importer.Import(ctx, MovieIDs)
	if err != nil {
		return fmt.Errorf("import movies: %w", err)
	}
	counts := map[string]int{}
	for _, r := range results {
		counts[r.Status]++
		if r.Status == service.StatusFailed {
			fmt.Fprintf(out, "movie %d %s: %s\n", r.TMDBID, r.Title, r.Reason)
		}
	}
	fmt.Fprintf(out, "movies: %d imported, %d skipped, %d failed\n",
		counts[service.StatusImported], counts[service.StatusSkipped], counts[service.StatusFailed])

	if err := addReviews(ctx, out, store, accounts, reviews, results); err != nil {
		return err
	}

	genres, err := store.Genres(ctx)
	if err != nil {
		return fmt.Errorf("read genres: %w", err)
	}
	var favourites []models.Genre
	for _, g := range genres {
		if favouriteGenres[g.GenreName] {
			favourites = append(favourites, g)
		}
	}

	for _, a := range demo {
		_, err := accounts.CreateAccount(ctx, models.User{
			FirstName:       "Demo",
			LastName:        "Account",
			Email:           a.Email,
			Password:        a.Password,
			FavouriteGenres: favourites,
		}, a.Role)
		switch {
		case errors.Is(err, repository.ErrDuplicate):
			if err := accounts.ResetPassword(ctx, a.Email, a.Password); err != nil {
				return fmt.Errorf("reset %s: %w", a.Email, err)
			}
			fmt.Fprintf(out, "%s already exists, password reset to: %s\n", a.Email, a.Password)
		case err != nil:
			return fmt.Errorf("create %s: %w", a.Email, err)
		default:
			fmt.Fprintf(out, "created %s (%s) password: %s\n", a.Email, a.Role, a.Password)
		}
	}
	return nil
}

func addReviews(ctx context.Context, out io.Writer, store Store, accounts Accounts, reviews Reviews, results []service.ImportResult) error {
	rankings, err := store.Rankings(ctx)
	if err != nil {
		return fmt.Errorf("read rankings: %w", err)
	}
	ranked := slices.DeleteFunc(slices.Clone(rankings), func(r models.Ranking) bool { return r.RankingValue == 999 })
	if len(ranked) == 0 {
		return nil
	}
	slices.SortFunc(ranked, func(a, b models.Ranking) int { return cmp.Compare(a.RankingValue, b.RankingValue) })

	added := 0
	for _, result := range results {
		sample, ok := sampleReviews[result.TMDBID]
		if !ok || result.Status == service.StatusFailed {
			continue
		}
		movie, err := store.Get(ctx, result.ImdbID)
		if err != nil {
			return fmt.Errorf("read movie %s: %w", result.ImdbID, err)
		}
		if movie.AdminReview != "" {
			continue
		}
		ranking := ranked[min(sample.tier, len(ranked)-1)]
		if err := store.UpdateReview(ctx, result.ImdbID, "Demo review: "+sample.text, ranking); err != nil {
			return fmt.Errorf("add review to %s: %w", result.ImdbID, err)
		}
		added++
	}
	fmt.Fprintf(out, "editor's notes: %d added\n", added)
	return addAudience(ctx, out, reviews, accounts, ranked, results)
}
