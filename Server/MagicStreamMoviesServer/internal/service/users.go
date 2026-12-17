package service

import (
	"context"
	"errors"
	"time"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/auth"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = errors.New("invalid or expired refresh token")
	ErrRevokedToken       = errors.New("refresh token has been revoked")
)

type UserStore interface {
	ByEmail(ctx context.Context, email string) (models.User, error)
	ByID(ctx context.Context, userID string) (models.User, error)
	Insert(ctx context.Context, user models.User) (any, error)
	SetTokens(ctx context.Context, userID, access, refresh string) error
}

type Tokens struct {
	Access  string
	Refresh string
}

type Users struct {
	store  UserStore
	tokens *auth.Manager
}

func NewUsers(store UserStore, tokens *auth.Manager) *Users {
	return &Users{store: store, tokens: tokens}
}

func (s *Users) Register(ctx context.Context, user models.User) (any, error) {
	_, err := s.store.ByEmail(ctx, user.Email)
	if err == nil {
		return nil, repository.ErrDuplicate
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Never trust client-supplied identity, role or token fields.
	now := time.Now()
	return s.store.Insert(ctx, models.User{
		UserID:          bson.NewObjectID().Hex(),
		FirstName:       user.FirstName,
		LastName:        user.LastName,
		Email:           user.Email,
		Password:        string(hash),
		Role:            "USER",
		CreatedAt:       now,
		UpdatedAt:       now,
		FavouriteGenres: user.FavouriteGenres,
	})
}

func (s *Users) Login(ctx context.Context, email, password string) (models.User, Tokens, error) {
	user, err := s.store.ByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		return models.User{}, Tokens{}, ErrInvalidCredentials
	}
	if err != nil {
		return models.User{}, Tokens{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		return models.User{}, Tokens{}, ErrInvalidCredentials
	}

	tokens, err := s.issue(ctx, user)
	return user, tokens, err
}

func (s *Users) Refresh(ctx context.Context, refresh string) (Tokens, error) {
	claims, err := s.tokens.ValidateRefresh(refresh)
	if err != nil {
		return Tokens{}, ErrInvalidToken
	}

	user, err := s.store.ByID(ctx, claims.UserId)
	if errors.Is(err, repository.ErrNotFound) {
		return Tokens{}, ErrInvalidToken
	}
	if err != nil {
		return Tokens{}, err
	}
	// Logout and rotation replace the stored token, which revokes older ones.
	if user.RefreshToken != refresh {
		return Tokens{}, ErrRevokedToken
	}
	return s.issue(ctx, user)
}

// Logout revokes the stored tokens of whoever owns either token.
func (s *Users) Logout(ctx context.Context, tokens Tokens) error {
	claims, err := s.tokens.ValidateRefresh(tokens.Refresh)
	if err != nil {
		if claims, err = s.tokens.ValidateAccess(tokens.Access); err != nil {
			return nil
		}
	}
	return s.store.SetTokens(ctx, claims.UserId, "", "")
}

func (s *Users) issue(ctx context.Context, user models.User) (Tokens, error) {
	access, refresh, err := s.tokens.Generate(auth.Claims{
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Role:      user.Role,
		UserId:    user.UserID,
	})
	if err != nil {
		return Tokens{}, err
	}
	if err := s.store.SetTokens(ctx, user.UserID, access, refresh); err != nil {
		return Tokens{}, err
	}
	return Tokens{Access: access, Refresh: refresh}, nil
}
