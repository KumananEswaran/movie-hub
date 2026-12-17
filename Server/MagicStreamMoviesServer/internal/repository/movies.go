package repository

import (
	"context"
	"regexp"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Movies struct {
	movies   *mongo.Collection
	reviews  *mongo.Collection
	genres   *mongo.Collection
	rankings *mongo.Collection
}

func NewMovies(db *mongo.Database) *Movies {
	return &Movies{
		movies:   db.Collection("movies"),
		reviews:  db.Collection("reviews"),
		genres:   db.Collection("genres"),
		rankings: db.Collection("rankings"),
	}
}

// List returns one page of movies and the total number that match the title search.
func (r *Movies) List(ctx context.Context, search string, page, limit int64) ([]models.Movie, int64, error) {
	filter := bson.M{}
	if search != "" {
		filter["title"] = bson.Regex{Pattern: regexp.QuoteMeta(search), Options: "i"}
	}

	total, err := r.movies.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "title", Value: 1}, {Key: "_id", Value: 1}}).
		SetSkip((page - 1) * limit).
		SetLimit(limit)
	movies, err := findAll[models.Movie](ctx, r.movies, filter, opts)
	return movies, total, err
}

func (r *Movies) Update(ctx context.Context, imdbID string, changes models.MovieUpdate) error {
	result, err := r.movies.UpdateOne(ctx, bson.M{"imdb_id": imdbID}, bson.M{"$set": changes})
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Movies) Delete(ctx context.Context, imdbID string) error {
	result, err := r.movies.DeleteOne(ctx, bson.M{"imdb_id": imdbID})
	if err != nil {
		return err
	}
	if result.DeletedCount == 0 {
		return ErrNotFound
	}
	_, err = r.reviews.DeleteMany(ctx, bson.M{"imdb_id": imdbID})
	return err
}

func (r *Movies) AddRankings(ctx context.Context, rankings []models.Ranking) error {
	_, err := r.rankings.InsertMany(ctx, rankings)
	return err
}

func (r *Movies) AddGenre(ctx context.Context, genre models.Genre) error {
	_, err := r.genres.InsertOne(ctx, genre)
	return err
}

func (r *Movies) Get(ctx context.Context, imdbID string) (models.Movie, error) {
	return findOne[models.Movie](ctx, r.movies, bson.M{"imdb_id": imdbID})
}

func (r *Movies) Insert(ctx context.Context, movie models.Movie) (any, error) {
	return insert(ctx, r.movies, movie)
}

func (r *Movies) UpdateReview(ctx context.Context, imdbID, review string, ranking models.Ranking) error {
	// $literal stops review text that starts with "$" being read as a field name.
	update := mongo.Pipeline{{{Key: "$set", Value: bson.M{
		"admin_review":   bson.M{"$literal": review},
		"editor_ranking": bson.M{"$literal": ranking},
		"ranking": bson.M{"$cond": bson.A{
			bson.M{"$gt": bson.A{bson.M{"$ifNull": bson.A{"$audience_count", 0}}, 0}},
			"$ranking",
			bson.M{"$literal": ranking},
		}},
	}}}}
	result, err := r.movies.UpdateOne(ctx, bson.M{"imdb_id": imdbID}, update)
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
