package repository

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
)

var testRankings = []models.Ranking{
	{RankingValue: 1, RankingName: "Excellent"},
	{RankingValue: 2, RankingName: "Good"},
	{RankingValue: 3, RankingName: "Okay"},
	{RankingValue: 999, RankingName: "Not_Ranked"},
}

func TestShownRanking(t *testing.T) {
	editor := testRankings[2]
	tests := []struct {
		name         string
		total, count int
		want         string
	}{
		{"no audience reviews", 0, 0, "Okay"},
		{"one review", 1, 1, "Excellent"},
		{"half rounds to the lower ranking", 3, 2, "Good"},
		{"average of three", 4, 3, "Excellent"},
	}
	for _, tt := range tests {
		if got := shownRanking(editor, tt.total, tt.count, testRankings).RankingName; got != tt.want {
			t.Errorf("%s: got %s, want %s", tt.name, got, tt.want)
		}
	}
}

// Needs a throwaway MongoDB replica set: the test drops its database.
func TestReviewStore(t *testing.T) {
	uri := os.Getenv("MONGODB_TEST_URI")
	if uri == "" {
		t.Skip("MONGODB_TEST_URI is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	client, err := Connect(ctx, uri)
	if err != nil {
		t.Fatal(err)
	}
	db := client.Database("magicstream_test")
	t.Cleanup(func() {
		_ = db.Drop(context.Background())
		_ = client.Disconnect(context.Background())
	})

	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(db.Drop(ctx))
	check(EnsureIndexes(ctx, db))
	movies, reviews := NewMovies(db), NewReviews(db)
	check(movies.AddRankings(ctx, testRankings))
	_, err = movies.Insert(ctx, models.Movie{ImdbID: "tt1", Title: "Test", Ranking: testRankings[2]})
	check(err)

	wantMovie := func(step, ranking string, count int) {
		t.Helper()
		movie, err := movies.Get(ctx, "tt1")
		check(err)
		if movie.Ranking.RankingName != ranking || movie.AudienceCount != count {
			t.Errorf("%s: got %s from %d, want %s from %d",
				step, movie.Ranking.RankingName, movie.AudienceCount, ranking, count)
		}
	}
	add := func(user string) models.Review {
		t.Helper()
		review, err := reviews.Insert(ctx, models.Review{
			ImdbID: "tt1", UserID: user, Text: "text", Status: models.ReviewPending, RunAfter: time.Now(),
		})
		check(err)
		return review
	}

	first := add("u1")
	add("u2")
	if _, err := reviews.Insert(ctx, models.Review{ImdbID: "tt1", UserID: "u1"}); err != ErrDuplicate {
		t.Errorf("second review by one user: %v", err)
	}

	// Two workers at once must get different reviews.
	var wg sync.WaitGroup
	claims := make([]models.Review, 2)
	for i := range claims {
		wg.Go(func() {
			claim, err := reviews.Claim(ctx, time.Now())
			if err != nil {
				t.Error(err)
			}
			claims[i] = claim
		})
	}
	wg.Wait()
	if claims[0].ID == claims[1].ID {
		t.Fatal("both workers claimed the same review")
	}

	// Completing both at once must count both.
	for _, claim := range claims {
		wg.Go(func() {
			if err := reviews.Complete(ctx, claim, testRankings[0], time.Now()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	wantMovie("two completed", "Excellent", 2)

	_, err = reviews.Edit(ctx, first.ID, "changed", time.Now())
	check(err)
	wantMovie("edit removes the old score", "Excellent", 1)

	stale, err := reviews.Claim(ctx, time.Now())
	check(err)
	_, err = reviews.Edit(ctx, first.ID, "changed again", time.Now())
	check(err)
	check(reviews.Complete(ctx, stale, testRankings[1], time.Now()))
	wantMovie("result for old text is dropped", "Excellent", 1)

	all, err := reviews.ByMovie(ctx, "tt1", 10)
	check(err)
	for _, review := range all {
		check(reviews.Delete(ctx, review.ID))
	}
	wantMovie("all deleted", "Okay", 0)

	sample := models.Review{ImdbID: "tt1", UserID: "s1", Status: models.ReviewDone, Ranking: testRankings[1]}
	check(reviews.AddRanked(ctx, sample))
	if err := reviews.AddRanked(ctx, sample); err != ErrDuplicate {
		t.Errorf("same sample twice: %v", err)
	}
	wantMovie("sample counted once", "Good", 1)
}
