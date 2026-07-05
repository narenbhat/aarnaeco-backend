package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

// Mock repos for middleware testing
type mockUserRepo struct{}

func (m *mockUserRepo) Create(ctx context.Context, user *entities.User) error { return nil }
func (m *mockUserRepo) Update(ctx context.Context, user *entities.User) error { return nil }
func (m *mockUserRepo) Delete(ctx context.Context, id uuid.UUID) error       { return nil }
func (m *mockUserRepo) FindByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	return &entities.User{
		ID: id,
		Roles: []entities.Role{
			{Name: "USER"},
		},
	}, nil
}
func (m *mockUserRepo) FindByEmail(ctx context.Context, email string) (*entities.User, error) {
	return nil, nil
}
func (m *mockUserRepo) FindByVerificationToken(ctx context.Context, token string) (*entities.User, error) {
	return nil, nil
}
func (m *mockUserRepo) FindByResetPasswordToken(ctx context.Context, token string) (*entities.User, error) {
	return nil, nil
}
func (m *mockUserRepo) FindAll(ctx context.Context, page, limit int, sortBy, order, search, filter string) ([]*entities.User, int64, error) {
	return nil, 0, nil
}
func (m *mockUserRepo) FindZonesByIDs(ctx context.Context, ids []uuid.UUID) ([]entities.ZoneConfig, error) {
	return nil, nil
}
func (m *mockUserRepo) FindAllZones(ctx context.Context) ([]entities.ZoneConfig, error) {
	return nil, nil
}

type mockTokenRepo struct{}

func (m *mockTokenRepo) Create(ctx context.Context, token *entities.RefreshToken) error { return nil }
func (m *mockTokenRepo) FindByToken(ctx context.Context, token string) (*entities.RefreshToken, error) {
	return nil, nil
}
func (m *mockTokenRepo) Revoke(ctx context.Context, token string) error { return nil }
func (m *mockTokenRepo) RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error {
	return nil
}

type mockCache struct{}

func (m *mockCache) BlacklistToken(ctx context.Context, token string, expiration time.Duration) error {
	return nil
}
func (m *mockCache) IsTokenBlacklisted(ctx context.Context, token string) (bool, error) {
	return false, nil
}
func (m *mockCache) GetRedisClient() *redis.Client { return nil }

type mockAuditRepo struct{}

func (m *mockAuditRepo) Create(ctx context.Context, log *entities.AuditLog) error { return nil }
func (m *mockAuditRepo) FindAll(ctx context.Context, page, limit int) ([]*entities.AuditLog, int64, error) {
	return nil, 0, nil
}

func TestMiddleware_RequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	mw := NewMiddlewareManager(nil, &mockUserRepo{}, &mockCache{}, &mockAuditRepo{})
	router.Use(mw.RequestID())

	router.GET("/test-id", func(c *gin.Context) {
		reqID, exists := c.Get("RequestID")
		assert.True(t, exists)
		assert.NotEmpty(t, reqID)
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/test-id", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.NotEmpty(t, w.Header().Get("X-Request-ID"))
}

func TestMiddleware_CORS(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	mw := NewMiddlewareManager(nil, &mockUserRepo{}, &mockCache{}, &mockAuditRepo{})
	router.Use(mw.CORS())

	router.GET("/test-cors", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("OPTIONS", "/test-cors", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Equal(t, "http://localhost:5173", w.Header().Get("Access-Control-Allow-Origin"))
}
