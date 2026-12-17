package repository

import (
	"context"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Movies struct {
	movies   *mongo.Collection
	genres   *mongo.Collection
	rankings *mongo.Collection
}

func NewMovies(db *mongo.Database) *Movies {
	return &Movies{
		movies:   db.Collection("movies"),
		genres:   db.Collection("genres"),
		rankings: db.Collection("rankings"),
	}
}

func (r *Movies) List(ctx context.Context) ([]models.Movie, error) {
	return findAll[models.Movie](ctx, r.movies, bson.M{})
}

func (r *Movies) Get(ctx context.Context, imdbID string) (models.Movie, error) {
	return findOne[models.Movie](ctx, r.movies, bson.M{"imdb_id": imdbID})
}

func (r *Movies) Insert(ctx context.Context, movie models.Movie) (any, error) {
	return insert(ctx, r.movies, movie)
}

func (r *Movies) UpdateReview(ctx context.Context, imdbID, review string, ranking models.Ranking) error {
	result, err := r.movies.UpdateOne(ctx,
		bson.M{"imdb_id": imdbID},
		bson.M{"$set": bson.M{"admin_review": review, "ranking": ranking}},
	)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Movies) ByGenres(ctx context.Context, genres []string, limit int64) ([]models.Movie, error) {
	opts := options.Find().
		SetSort(bson.D{{Key: "ranking.ranking_value", Value: 1}}).
		SetLimit(limit)
	return findAll[models.Movie](ctx, r.movies, bson.M{"genre.genre_name": bson.M{"$in": genres}}, opts)
}

func (r *Movies) Genres(ctx context.Context) ([]models.Genre, error) {
	return findAll[models.Genre](ctx, r.genres, bson.M{})
}

func (r *Movies) Rankings(ctx context.Context) ([]models.Ranking, error) {
	return findAll[models.Ranking](ctx, r.rankings, bson.M{})
}
