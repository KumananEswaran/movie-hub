package handler

import (
	"errors"
	"net/http"

	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/auth"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/models"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/repository"
	"github.com/KumananEswaran/MagicStreamMovies/Server/MagicStreamMoviesServer/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *Handler) register(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data"})
		return
	}
	user.Role = "USER"
	if err := validate.Struct(user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed", "details": err.Error()})
		return
	}

	ctx, cancel := requestContext(c)
	defer cancel()

	id, err := h.users.Register(ctx, user)
	if errors.Is(err, repository.ErrDuplicate) {
		c.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
		return
	}
	if err != nil {
		h.fail(c, http.StatusInternalServerError, "Failed to create user", err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"InsertedID": id})
}

func (h *Handler) login(c *gin.Context) {
	var login models.UserLogin
	if err := c.ShouldBindJSON(&login); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data"})
		return
	}

	ctx, cancel := requestContext(c)
	defer cancel()

	user, tokens, err := h.users.Login(ctx, login.Email, login.Password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}
	if err != nil {
		h.fail(c, http.StatusInternalServerError, "Failed to log in", err)
		return
	}

	setAuthCookies(c, tokens)
	c.JSON(http.StatusOK, models.UserResponse{
		UserId:          user.UserID,
		FirstName:       user.FirstName,
		LastName:        user.LastName,
		Email:           user.Email,
		Role:            user.Role,
		FavouriteGenres: user.FavouriteGenres,
	})
}

func (h *Handler) logout(c *gin.Context) {
	var tokens service.Tokens
	tokens.Access, _ = c.Cookie("access_token")
	tokens.Refresh, _ = c.Cookie("refresh_token")

	// Clear the cookies even if the tokens are missing or expired.
	setCookie(c, "access_token", "", -1)
	setCookie(c, "refresh_token", "", -1)

	ctx, cancel := requestContext(c)
	defer cancel()

	if err := h.users.Logout(ctx, tokens); err != nil {
		h.fail(c, http.StatusInternalServerError, "Error logging out", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

func (h *Handler) refresh(c *gin.Context) {
	cookie, err := c.Cookie("refresh_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Refresh token is required"})
		return
	}

	ctx, cancel := requestContext(c)
	defer cancel()

	tokens, err := h.users.Refresh(ctx, cookie)
	if errors.Is(err, service.ErrInvalidToken) || errors.Is(err, service.ErrRevokedToken) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		h.fail(c, http.StatusInternalServerError, "Failed to refresh tokens", err)
		return
	}

	setAuthCookies(c, tokens)
	c.JSON(http.StatusOK, gin.H{"message": "Tokens refreshed"})
}

func setAuthCookies(c *gin.Context, tokens service.Tokens) {
	setCookie(c, "access_token", tokens.Access, int(auth.AccessTTL.Seconds()))
	setCookie(c, "refresh_token", tokens.Refresh, int(auth.RefreshTTL.Seconds()))
}

// A negative maxAge tells the browser to delete the cookie.
func setCookie(c *gin.Context, name, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteNoneMode,
	})
}
