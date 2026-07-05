package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/config"
	"github.com/naren/b2b-backend/internal/application/dto"
	"github.com/naren/b2b-backend/internal/application/usecases"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/internal/interfaces/http/handlers"
	"github.com/naren/b2b-backend/internal/interfaces/http/middleware"
	"github.com/naren/b2b-backend/internal/interfaces/http/routes"
	"github.com/naren/b2b-backend/pkg/jwt"
	"github.com/naren/b2b-backend/pkg/validator"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

// Mock components to avoid hitting real DB/Redis/SMTP in integration tests
type mockIntegrationUserRepo struct {
	users map[string]*entities.User
}

func (m *mockIntegrationUserRepo) Create(ctx context.Context, user *entities.User) error {
	m.users[user.Email] = user
	return nil
}
func (m *mockIntegrationUserRepo) Update(ctx context.Context, user *entities.User) error {
	m.users[user.Email] = user
	return nil
}
func (m *mockIntegrationUserRepo) Delete(ctx context.Context, id uuid.UUID) error { return nil }
func (m *mockIntegrationUserRepo) FindByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	for _, u := range m.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, nil
}
func (m *mockIntegrationUserRepo) FindByEmail(ctx context.Context, email string) (*entities.User, error) {
	return m.users[email], nil
}
func (m *mockIntegrationUserRepo) FindByVerificationToken(ctx context.Context, token string) (*entities.User, error) {
	return nil, nil
}
func (m *mockIntegrationUserRepo) FindByResetPasswordToken(ctx context.Context, token string) (*entities.User, error) {
	return nil, nil
}
func (m *mockIntegrationUserRepo) FindAll(ctx context.Context, page, limit int, sortBy, order, search, filter string) ([]*entities.User, int64, error) {
	var list []*entities.User
	for _, u := range m.users {
		list = append(list, u)
	}
	return list, int64(len(list)), nil
}
func (m *mockIntegrationUserRepo) FindZonesByIDs(ctx context.Context, ids []uuid.UUID) ([]entities.ZoneConfig, error) {
	return nil, nil
}
func (m *mockIntegrationUserRepo) FindAllZones(ctx context.Context) ([]entities.ZoneConfig, error) {
	return nil, nil
}

type mockIntegrationRoleRepo struct{}

func (m *mockIntegrationRoleRepo) Create(ctx context.Context, role *entities.Role) error { return nil }
func (m *mockIntegrationRoleRepo) Update(ctx context.Context, role *entities.Role) error { return nil }
func (m *mockIntegrationRoleRepo) Delete(ctx context.Context, id uuid.UUID) error       { return nil }
func (m *mockIntegrationRoleRepo) FindByID(ctx context.Context, id uuid.UUID) (*entities.Role, error) {
	return nil, nil
}
func (m *mockIntegrationRoleRepo) FindByName(ctx context.Context, name string) (*entities.Role, error) {
	return &entities.Role{Name: name}, nil
}
func (m *mockIntegrationRoleRepo) FindAll(ctx context.Context) ([]*entities.Role, error) { return nil, nil }
func (m *mockIntegrationRoleRepo) AssignRole(ctx context.Context, userID, roleID uuid.UUID) error {
	return nil
}
func (m *mockIntegrationRoleRepo) RemoveRole(ctx context.Context, userID, roleID uuid.UUID) error {
	return nil
}

type mockIntegrationTokenRepo struct{}

func (m *mockIntegrationTokenRepo) Create(ctx context.Context, token *entities.RefreshToken) error {
	return nil
}
func (m *mockIntegrationTokenRepo) FindByToken(ctx context.Context, token string) (*entities.RefreshToken, error) {
	return nil, nil
}
func (m *mockIntegrationTokenRepo) Revoke(ctx context.Context, token string) error { return nil }
func (m *mockIntegrationTokenRepo) RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error {
	return nil
}

type mockIntegrationCache struct{}

func (m *mockIntegrationCache) BlacklistToken(ctx context.Context, token string, expiration time.Duration) error {
	return nil
}
func (m *mockIntegrationCache) IsTokenBlacklisted(ctx context.Context, token string) (bool, error) {
	return false, nil
}
func (m *mockIntegrationCache) GetRedisClient() *redis.Client {
	return nil
}

type mockIntegrationEmailSvc struct{}

func (m *mockIntegrationEmailSvc) SendVerificationEmail(ctx context.Context, email, token string) error {
	return nil
}
func (m *mockIntegrationEmailSvc) SendPasswordResetEmail(ctx context.Context, email, token string) error {
	return nil
}

type mockIntegrationAuditRepo struct{}

func (m *mockIntegrationAuditRepo) Create(ctx context.Context, log *entities.AuditLog) error { return nil }
func (m *mockIntegrationAuditRepo) FindAll(ctx context.Context, page, limit int) ([]*entities.AuditLog, int64, error) {
	return nil, 0, nil
}

func TestIntegration_RegisterAndLoginFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	cfg := &config.Config{
		AppEnv:             "test",
		JWTSecret:          "integration-test-secret-long-enough-32-chars",
		JWTExpiry:          15 * time.Minute,
		RefreshTokenExpiry: 24 * time.Hour,
	}

	userRepo := &mockIntegrationUserRepo{users: make(map[string]*entities.User)}
	roleRepo := &mockIntegrationRoleRepo{}
	tokenRepo := &mockIntegrationTokenRepo{}
	cacheSvc := &mockIntegrationCache{}
	emailSvc := &mockIntegrationEmailSvc{}
	auditRepo := &mockIntegrationAuditRepo{}

	jwtGen := jwt.NewJWTGenerator(cfg.JWTSecret)
	customValidator := validator.NewCustomValidator()

	authUseCase := usecases.NewAuthUseCase(userRepo, roleRepo, tokenRepo, cacheSvc, emailSvc, jwtGen, cfg)
	userUseCase := usecases.NewUserUseCase(userRepo, roleRepo, nil)
	roleUseCase := usecases.NewRoleUseCase(roleRepo, nil, auditRepo, nil)

	mw := middleware.NewMiddlewareManager(jwtGen, userRepo, cacheSvc, auditRepo)

	authHandler := handlers.NewAuthHandler(authUseCase, customValidator)
	userHandler := handlers.NewUserHandler(userUseCase, customValidator)
	roleHandler := handlers.NewRoleHandler(roleUseCase, customValidator)

	pickupHandler := handlers.NewPickupHandler(nil, customValidator, nil)
	tankHandler := handlers.NewTankHandler(nil, customValidator)
	auctionHandler := handlers.NewAuctionHandler(nil, customValidator)
	zoneHandler := handlers.NewZoneHandler(usecases.NewZoneUseCase(nil))
	collectorHandler := handlers.NewCollectorHandler(usecases.NewCollectorUseCase(nil, nil, nil))
	communityHandler := handlers.NewCommunityHandler(usecases.NewCommunityUseCase(nil, nil, nil))
	warehouseHandler := handlers.NewWarehouseHandler(usecases.NewWarehouseUseCase(nil, nil))
	donorHandler := handlers.NewDonorHandler(usecases.NewDonorUseCase(nil))
	payoutHandler := handlers.NewPayoutHandler(usecases.NewPayoutUseCase(nil))
	pricingHandler := handlers.NewPricingHandler(nil)

	// Register Routes
	routes.SetupRoutes(router, mw, authHandler, userHandler, roleHandler, pickupHandler, tankHandler, auctionHandler, zoneHandler, collectorHandler, communityHandler, warehouseHandler, donorHandler, payoutHandler, pricingHandler)

	// 1. Test Register Endpoint
	regReq := dto.RegisterRequest{
		Email:     "integration@example.com",
		Password:  "SecurePassword@2026",
		FirstName: "Integration",
		LastName:  "Test",
	}

	body, _ := json.Marshal(regReq)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	// Make the user verified manually so they can login
	user, err := userRepo.FindByEmail(context.Background(), "integration@example.com")
	assert.NoError(t, err)
	assert.NotNil(t, user)
	user.IsVerified = true
	_ = userRepo.Update(context.Background(), user)

	// 2. Test Login Endpoint
	loginReq := dto.LoginRequest{
		Email:    "integration@example.com",
		Password: "SecurePassword@2026",
	}

	body, _ = json.Marshal(loginReq)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var loginResp struct {
		Success bool              `json:"success"`
		Data    dto.LoginResponse `json:"data"`
	}
	err = json.Unmarshal(w.Body.Bytes(), &loginResp)
	assert.NoError(t, err)
	assert.NotEmpty(t, loginResp.Data.AccessToken)
}
