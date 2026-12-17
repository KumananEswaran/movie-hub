package auth

import (
	"errors"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	AccessTTL  = 24 * time.Hour
	RefreshTTL = 7 * 24 * time.Hour
)

type Claims struct {
	Email     string
	FirstName string
	LastName  string
	Role      string
	UserId    string
	jwt.RegisteredClaims
}

type Manager struct {
	accessSecret  []byte
	refreshSecret []byte
}

func NewManager(accessSecret, refreshSecret string) *Manager {
	return &Manager{accessSecret: []byte(accessSecret), refreshSecret: []byte(refreshSecret)}
}

func (m *Manager) Generate(claims Claims) (access, refresh string, err error) {
	if access, err = sign(claims, AccessTTL, m.accessSecret); err != nil {
		return "", "", err
	}
	if refresh, err = sign(claims, RefreshTTL, m.refreshSecret); err != nil {
		return "", "", err
	}
	return access, refresh, nil
}

func (m *Manager) ValidateAccess(token string) (*Claims, error) {
	return parse(token, m.accessSecret)
}

func (m *Manager) ValidateRefresh(token string) (*Claims, error) {
	return parse(token, m.refreshSecret)
}

func sign(claims Claims, ttl time.Duration, secret []byte) (string, error) {
	now := time.Now()
	claims.RegisteredClaims = jwt.RegisteredClaims{
		// A unique ID makes every token differ, so rotation always revokes the old one.
		ID:        bson.NewObjectID().Hex(),
		Issuer:    "MagicStream",
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
}

func parse(token string, secret []byte) (*Claims, error) {
	claims := &Claims{}
	parsed, err := jwt.ParseWithClaims(token, claims,
		func(*jwt.Token) (any, error) { return secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, err
	}
	if !parsed.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}
