package repository

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const unrankedValue = 999

type Reviews struct {
	reviews  *mongo.Collection
	movies   *mongo.Collection
	rankings *mongo.Collection
}

func NewReviews(db *mongo.Database) *Reviews {
	return &Reviews{
		reviews:  db.Collection("reviews"),
		movies:   db.Collection("movies"),
		rankings: db.Collection("rankings"),
	}
}

func (r *Reviews) ByMovie(ctx context.Context, imdbID string, limit int64) ([]models.Review, error) {
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetLimit(limit)
	return findAll[models.Review](ctx, r.reviews, bson.M{"imdb_id": imdbID}, opts)
}

func (r *Reviews) Get(ctx context.Context, id bson.ObjectID) (models.Review, error) {
	return findOne[models.Review](ctx, r.reviews, bson.M{"_id": id})
}

func (r *Reviews) Insert(ctx context.Context, review models.Review) (models.Review, error) {
	id, err := insert(ctx, r.reviews, review)
	if err != nil {
		return models.Review{}, err
	}
	review.ID = id.(bson.ObjectID)
	return review, nil
}

func (r *Reviews) Edit(ctx context.Context, id bson.ObjectID, text string, now time.Time) (models.Review, error) {
	var edited models.Review
	err := r.transaction(ctx, func(ctx context.Context) error {
		old, err := r.Get(ctx, id)
		if err != nil {
			return err
		}
		update := bson.M{
			"$set": bson.M{
				"text": text, "status": models.ReviewPending, "ranking": models.Ranking{},
				"attempts": 0, "run_after": now, "updated_at": now,
			},
			"$inc": bson.M{"version": 1},
		}
		after := options.FindOneAndUpdate().SetReturnDocument(options.After)
		if err := r.reviews.FindOneAndUpdate(ctx, bson.M{"_id": id}, update, after).Decode(&edited); err != nil {
			return err
		}
		if old.Status == models.ReviewDone {
			return r.addScore(ctx, old.ImdbID, -old.Ranking.RankingValue, -1)
		}
		return nil
	})
	return edited, err
}

func (r *Reviews) Delete(ctx context.Context, id bson.ObjectID) error {
	return r.transaction(ctx, func(ctx context.Context) error {
		var old models.Review
		err := r.reviews.FindOneAndDelete(ctx, bson.M{"_id": id}).Decode(&old)
		if errors.Is(err, mongo.ErrNoDocuments) {
			return ErrNotFound
		}
		if err != nil || old.Status != models.ReviewDone {
			return err
		}
		return r.addScore(ctx, old.ImdbID, -old.Ranking.RankingValue, -1)
	})
}

func (r *Reviews) AddRanked(ctx context.Context, review models.Review) error {
	return r.transaction(ctx, func(ctx context.Context) error {
		if _, err := insert(ctx, r.reviews, review); err != nil {
			return err
		}
		return r.addScore(ctx, review.ImdbID, review.Ranking.RankingValue, 1)
	})
}

// Claim takes the oldest due review. The update is atomic, so two workers never get the same one.
func (r *Reviews) Claim(ctx context.Context, now time.Time) (models.Review, error) {
	var review models.Review
	err := r.reviews.FindOneAndUpdate(ctx,
		bson.M{"status": models.ReviewPending, "run_after": bson.M{"$lte": now}},
		bson.M{
			"$set": bson.M{"status": models.ReviewProcessing, "claimed_at": now},
			"$inc": bson.M{"attempts": 1},
		},
		options.FindOneAndUpdate().SetSort(bson.D{{Key: "run_after", Value: 1}}).SetReturnDocument(options.After),
	).Decode(&review)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return review, ErrNotFound
	}
	return review, err
}

func (r *Reviews) Complete(ctx context.Context, review models.Review, ranking models.Ranking, now time.Time) error {
	return r.transaction(ctx, func(ctx context.Context) error {
		result, err := r.reviews.UpdateOne(ctx, claimed(review), bson.M{
			"$set": bson.M{"status": models.ReviewDone, "ranking": ranking, "updated_at": now},
		})
		if err != nil || result.MatchedCount == 0 {
			return err
		}
		return r.addScore(ctx, review.ImdbID, ranking.RankingValue, 1)
	})
}

func (r *Reviews) Retry(ctx context.Context, review models.Review, runAfter time.Time) error {
	_, err := r.reviews.UpdateOne(ctx, claimed(review), bson.M{
		"$set": bson.M{"status": models.ReviewPending, "run_after": runAfter},
	})
	return err
}

func (r *Reviews) Fail(ctx context.Context, review models.Review, now time.Time) error {
	_, err := r.reviews.UpdateOne(ctx, claimed(review), bson.M{
		"$set": bson.M{"status": models.ReviewFailed, "updated_at": now},
	})
	return err
}

func (r *Reviews) Release(ctx context.Context, claimedBefore time.Time) error {
	_, err := r.reviews.UpdateMany(ctx,
		bson.M{"status": models.ReviewProcessing, "claimed_at": bson.M{"$lt": claimedBefore}},
		bson.M{"$set": bson.M{"status": models.ReviewPending}},
	)
	return err
}

// The version check makes a result for older text match nothing.
func claimed(review models.Review) bson.M {
	return bson.M{"_id": review.ID, "version": review.Version, "status": models.ReviewProcessing}
}

func (r *Reviews) transaction(ctx context.Context, fn func(context.Context) error) error {
	session, err := r.reviews.Database().Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(ctx context.Context) (any, error) {
		return nil, fn(ctx)
	})
	return err
}

// addScore must run inside a transaction, which retries if another review changes the same movie.
func (r *Reviews) addScore(ctx context.Context, imdbID string, total, count int) error {
	movie, err := findOne[models.Movie](ctx, r.movies, bson.M{"imdb_id": imdbID})
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	rankings, err := findAll[models.Ranking](ctx, r.rankings, bson.M{})
	if err != nil {
		return err
	}

	editor := movie.Ranking
	if movie.EditorRanking != nil {
		editor = *movie.EditorRanking
	}
	total += movie.AudienceTotal
	count += movie.AudienceCount

	_, err = r.movies.UpdateOne(ctx, bson.M{"_id": movie.ID}, bson.M{"$set": bson.M{
		"editor_ranking": editor,
		"audience_total": total,
		"audience_count": count,
		"ranking":        shownRanking(editor, total, count, rankings),
	}})
	return err
}

func shownRanking(editor models.Ranking, total, count int, rankings []models.Ranking) models.Ranking {
	if count <= 0 {
		return editor
	}
	average := int(math.Round(float64(total) / float64(count)))
	for _, r := range rankings {
		if r.RankingValue == average && r.RankingValue != unrankedValue {
			return r
		}
	}
	return editor
}
