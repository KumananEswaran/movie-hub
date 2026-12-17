package seed

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/repository"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/service"
)

// Named so nobody mistakes them for real viewers. They have random passwords and aren't meant for signing in.
var viewers = []struct{ name, email string }{
	{"Sample viewer 1", "sample.viewer1@example.com"},
	{"Sample viewer 2", "sample.viewer2@example.com"},
	{"Sample viewer 3", "sample.viewer3@example.com"},
}

var audienceReviews = map[int][]sampleReview{
	27205:  {{0, "Watched it twice in one week and still found something new."}, {1, "Clever and loud. I wanted a bit more quiet."}},
	157336: {{0, "The docking scene had me holding my breath."}, {1, "Beautiful, though the last act asks a lot."}},
	155:    {{0, "Every scene with the Joker crackles."}, {0, "A crime film first and a superhero film second."}},
	603:    {{0, "Still the coolest thing I have seen with a long coat in it."}, {1, "Great first hour, then mostly fighting."}},
	680:    {{0, "I could listen to these people talk all night."}, {2, "Stylish, but I did not care about anyone."}},
	13:     {{0, "Made me laugh and then caught me off guard."}, {2, "Sweet, but it goes on."}},
	550:    {{1, "Sharp and nasty in a good way."}, {2, "The twist is better than the message."}},
	129:    {{0, "The train ride is the calmest, loveliest part."}, {0, "My kids and I were equally glued."}},
	862:    {{0, "Holds up completely. The toys feel like friends."}, {1, "Short, funny and warm."}},
	496243: {{0, "Do not read anything about it first."}, {1, "Brilliant until the ending went a bit far."}},
	120:    {{0, "Three hours that pass like one."}, {1, "Gorgeous, but slow to leave home."}},
	238:    {{0, "The opening scene alone is worth it."}, {1, "Great, though I needed a family tree."}},
	597:    {{1, "Corny in places and I cried anyway."}, {3, "The ship deserved a better love story."}},
	105:    {{0, "A perfect film to watch with friends."}, {0, "Every setup pays off."}},
	8587:   {{1, "The songs carry it."}, {0, "Still hits as hard as it did when I was small."}},
	244786: {{0, "The final performance is astonishing."}, {2, "Gripping, but hard to enjoy."}},
	324857: {{0, "Looks like a comic book come alive."}, {0, "Funny, fast and surprisingly moving."}},
	419430: {{1, "Uncomfortable from start to finish, in the right way."}, {2, "Good idea, a rushed last part."}},
	313369: {{1, "The ending made the whole thing for me."}, {3, "Pretty to look at, but I was bored."}},
	14160:  {{0, "The first ten minutes are unforgettable."}, {1, "Lovely, if the dogs are a bit much."}},
}

type Reviews interface {
	AddRanked(ctx context.Context, review models.Review) error
}

// Each viewer may review a movie once, so repeat runs add nothing.
func addAudience(ctx context.Context, out io.Writer, reviews Reviews, accounts Accounts, ranked []models.Ranking, results []service.ImportResult) error {
	ids := make([]string, len(viewers))
	for i, v := range viewers {
		_, err := accounts.CreateAccount(ctx, models.User{FirstName: v.name, Email: v.email, Password: rand.Text()}, "USER")
		if err != nil && !errors.Is(err, repository.ErrDuplicate) {
			return fmt.Errorf("create %s: %w", v.email, err)
		}
		if ids[i], err = accounts.IDByEmail(ctx, v.email); err != nil {
			return fmt.Errorf("read %s: %w", v.email, err)
		}
	}

	added := 0
	for n, result := range results {
		if result.Status == service.StatusFailed {
			continue
		}
		for i, sample := range audienceReviews[result.TMDBID] {
			viewer := (n + i) % len(viewers)
			now := time.Now()
			err := reviews.AddRanked(ctx, models.Review{
				ImdbID:    result.ImdbID,
				UserID:    ids[viewer],
				Author:    viewers[viewer].name,
				Text:      sample.text,
				Status:    models.ReviewDone,
				Ranking:   ranked[min(sample.tier, len(ranked)-1)],
				CreatedAt: now,
				UpdatedAt: now,
			})
			switch {
			case errors.Is(err, repository.ErrDuplicate):
			case err != nil:
				return fmt.Errorf("add audience review to %s: %w", result.ImdbID, err)
			default:
				added++
			}
		}
	}
	fmt.Fprintf(out, "audience reviews: %d added\n", added)
	return nil
}
