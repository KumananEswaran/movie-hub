package repository

import (
	"context"
	"time"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Users struct {
	users *mongo.Collection
}

func NewUsers(db *mongo.Database) *Users {
	return &Users{users: db.Collection("users")}
}

func (r *Users) ByEmail(ctx context.Context, email string) (models.User, error) {
	return findOne[models.User](ctx, r.users, bson.M{"email": email})
}

func (r *Users) ByID(ctx context.Context, userID string) (models.User, error) {
	return findOne[models.User](ctx, r.users, bson.M{"user_id": userID})
}

func (r *Users) Insert(ctx context.Context, user models.User) (any, error) {
	return insert(ctx, r.users, user)
}

func (r *Users) SetTokens(ctx context.Context, userID, access, refresh string) error {
	_, err := r.users.UpdateOne(ctx, bson.M{"user_id": userID}, bson.M{
		"$set": bson.M{"token": access, "refresh_token": refresh, "updated_at": time.Now()},
	})
	return err
}

func (r *Users) SetPassword(ctx context.Context, email, hash string) error {
	_, err := r.users.UpdateOne(ctx, bson.M{"email": email}, bson.M{
		"$set": bson.M{"password": hash, "token": "", "refresh_token": "", "updated_at": time.Now()},
	})
	return err
}
