package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token has expired")
)

type TokenClaims struct {
	UserID  uuid.UUID `json:"user_id"`
	Email   string    `json:"email"`
	Roles   []string  `json:"roles"`
	ZoneIDs []string  `json:"zone_ids,omitempty"`
	jwt.RegisteredClaims
}

type TokenGenerator interface {
	GenerateToken(userID uuid.UUID, email string, roles []string, zoneIDs []string, expiry time.Duration) (string, error)
	ValidateToken(tokenStr string) (*TokenClaims, error)
}

type jwtGenerator struct {
	secretKey []byte
}

func NewJWTGenerator(secret string) TokenGenerator {
	return &jwtGenerator{
		secretKey: []byte(secret),
	}
}

func (j *jwtGenerator) GenerateToken(userID uuid.UUID, email string, roles []string, zoneIDs []string, expiry time.Duration) (string, error) {
	claims := &TokenClaims{
		UserID:  userID,
		Email:   email,
		Roles:   roles,
		ZoneIDs: zoneIDs,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secretKey)
}

func (j *jwtGenerator) ValidateToken(tokenStr string) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return j.secretKey, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
