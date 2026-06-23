package jwt

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestJWTGenerator(t *testing.T) {
	secret := "test-secret-key-1234567890-test-key-long-enough"
	jwtGen := NewJWTGenerator(secret)

	userID := uuid.New()
	email := "test@example.com"
	roles := []string{"ADMIN", "USER"}
	expiry := 5 * time.Minute

	// Test GenerateToken
	token, err := jwtGen.GenerateToken(userID, email, roles, nil, expiry)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	// Test ValidateToken (Success)
	claims, err := jwtGen.ValidateToken(token)
	assert.NoError(t, err)
	assert.NotNil(t, claims)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, email, claims.Email)
	assert.Equal(t, roles, claims.Roles)

	// Test Expired Token
	expiredToken, err := jwtGen.GenerateToken(userID, email, roles, nil, -1*time.Minute)
	assert.NoError(t, err)
	assert.NotEmpty(t, expiredToken)

	_, err = jwtGen.ValidateToken(expiredToken)
	assert.ErrorIs(t, err, ErrExpiredToken)

	// Test Invalid Token
	_, err = jwtGen.ValidateToken("invalid-token-string")
	assert.ErrorIs(t, err, ErrInvalidToken)
}
