package seed

import "testing"

func TestEverySeedMovieHasAudienceReviews(t *testing.T) {
	for _, id := range MovieIDs {
		if len(audienceReviews[id]) == 0 || len(audienceReviews[id]) > len(viewers) {
			t.Errorf("movie %d has %d reviews", id, len(audienceReviews[id]))
		}
	}
}
