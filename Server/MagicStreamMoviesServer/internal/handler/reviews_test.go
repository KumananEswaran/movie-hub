package handler

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/auth"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/repository"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/service"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type stubReviews struct {
	service.ReviewStore
	saved bool
}

func (s *stubReviews) Get(context.Context, bson.ObjectID) (models.Review, error) {
	return models.Review{UserID: "someone else"}, nil
}

func (s *stubReviews) Insert(_ context.Context, r models.Review) (models.Review, error) {
	if s.saved {
		return r, repository.ErrDuplicate
	}
	s.saved = true
	return r, nil
}

type stubMovies struct{}

func (stubMovies) Get(context.Context, string) (models.Movie, error) { return models.Movie{}, nil }

type stubUsers struct{ service.UserStore }

func (stubUsers) ByID(context.Context, string) (models.User, error) {
	return models.User{FirstName: "Priya", Email: "priya@example.com"}, nil
}

func TestReviewEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tokens := auth.NewManager("access", "refresh")
	reviews := service.NewReviews(&stubReviews{}, stubMovies{}, stubUsers{}, func() {})
	router, err := NewRouter(nil, nil, reviews, nil, tokens, []string{allowed}, 0, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := tokens.Generate(auth.Claims{Role: "USER", UserId: "u1"})
	if err != nil {
		t.Fatal(err)
	}

	send := func(method, path, body string, signedIn bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if signedIn {
			req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
		}
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		return res
	}

	const path = "/movie/tt1/reviews"
	if got := send("POST", path, `{"text":"Loved it"}`, false).Code; got != http.StatusUnauthorized {
		t.Errorf("signed out: status = %d", got)
	}

	res := send("POST", path, `{"text":"Loved it"}`, true)
	if res.Code != http.StatusAccepted {
		t.Fatalf("create: status = %d", res.Code)
	}
	body := res.Body.String()
	if !strings.Contains(body, `"status":"pending"`) || strings.Contains(body, "priya@example.com") {
		t.Errorf("create: body = %s", body)
	}

	tests := []struct {
		name, method, path, body string
		want                     int
	}{
		{"second review", "POST", path, `{"text":"Again"}`, http.StatusConflict},
		{"blank text", "POST", path, `{"text":" "}`, http.StatusBadRequest},
		{"huge body", "POST", path, `{"text":"` + strings.Repeat("a", maxReviewBody) + `"}`, http.StatusBadRequest},
		{"editing another user's review", "PATCH", "/reviews/" + bson.NewObjectID().Hex(), `{"text":"Mine now"}`, http.StatusForbidden},
		{"deleting another user's review", "DELETE", "/reviews/" + bson.NewObjectID().Hex(), "", http.StatusForbidden},
		{"posting too fast", "POST", path, `{"text":"Again"}`, http.StatusTooManyRequests},
	}
	for _, tt := range tests {
		if got := send(tt.method, tt.path, tt.body, true).Code; got != tt.want {
			t.Errorf("%s: status = %d, want %d", tt.name, got, tt.want)
		}
	}
}
