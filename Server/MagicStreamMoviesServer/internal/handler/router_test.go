package handler

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/auth"
	"github.com/gin-gonic/gin"
)

const allowed = "http://localhost:5173"

func TestAccessRules(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tokens := auth.NewManager("access", "refresh")
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	router, err := NewRouter(nil, nil, nil, nil, tokens, []string{allowed}, 0, log)
	if err != nil {
		t.Fatal(err)
	}

	userToken, refreshToken, err := tokens.Generate(auth.Claims{Role: "USER", UserId: "u1"})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name, method, path, origin, token string
		want                              int
	}{
		{"no cookie", "GET", "/recommendedmovies", "", "", http.StatusUnauthorized},
		{"refresh token used as access token", "GET", "/recommendedmovies", "", refreshToken, http.StatusUnauthorized},
		{"user on admin route", "POST", "/addmovie", allowed, userToken, http.StatusForbidden},
		{"user cannot delete", "DELETE", "/movie/tt1", allowed, userToken, http.StatusForbidden},
		{"user cannot import", "POST", "/admin/tmdb/import", allowed, userToken, http.StatusForbidden},
		{"cross-site post", "POST", "/logout", "http://evil.example", userToken, http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			if tt.token != "" {
				req.AddCookie(&http.Cookie{Name: "access_token", Value: tt.token})
			}
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)
			if res.Code != tt.want {
				t.Errorf("status = %d, want %d", res.Code, tt.want)
			}
		})
	}

	t.Run("login is rate limited", func(t *testing.T) {
		var code int
		for range 6 {
			req := httptest.NewRequest("POST", "/login", strings.NewReader("not json"))
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)
			code = res.Code
		}
		if code != http.StatusTooManyRequests {
			t.Errorf("status = %d, want 429", code)
		}
	})
}
