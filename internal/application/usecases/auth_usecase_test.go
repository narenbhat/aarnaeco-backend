package usecases

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/config"
	"github.com/naren/b2b-backend/internal/application/dto"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/pkg/jwt"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

// Mock repositories implementation for testing
type mockUserRepo struct {
	users map[string]*entities.User
}

func (m *mockUserRepo) Create(ctx context.Context, user *entities.User) error {
	m.users[user.Email] = user
	return nil
}
func (m *mockUserRepo) Update(ctx context.Context, user *entities.User) error {
	m.users[user.Email] = user
	return nil
}
func (m *mockUserRepo) Delete(ctx context.Context, id uuid.UUID) error { return nil }
func (m *mockUserRepo) FindByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	for _, u := range m.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, nil
}
func (m *mockUserRepo) FindByEmail(ctx context.Context, email string) (*entities.User, error) {
	return m.users[email], nil
}
func (m *mockUserRepo) FindByVerificationToken(ctx context.Context, token string) (*entities.User, error) {
	for _, u := range m.users {
		if u.VerificationToken != nil && *u.VerificationToken == token {
			return u, nil
		}
	}
	return nil, nil
}
func (m *mockUserRepo) FindByResetPasswordToken(ctx context.Context, token string) (*entities.User, error) {
	for _, u := range m.users {
		if u.ResetPasswordToken != nil && *u.ResetPasswordToken == token {
			return u, nil
		}
	}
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

type mockRoleRepo struct{}

func (m *mockRoleRepo) Create(ctx context.Context, role *entities.Role) error { return nil }
func (m *mockRoleRepo) Update(ctx context.Context, role *entities.Role) error { return nil }
func (m *mockRoleRepo) Delete(ctx context.Context, id uuid.UUID) error       { return nil }
func (m *mockRoleRepo) FindByID(ctx context.Context, id uuid.UUID) (*entities.Role, error) {
	return nil, nil
}
func (m *mockRoleRepo) FindByName(ctx context.Context, name string) (*entities.Role, error) {
	return &entities.Role{Name: name}, nil
}
func (m *mockRoleRepo) FindAll(ctx context.Context) ([]*entities.Role, error) { return nil, nil }
func (m *mockRoleRepo) AssignRole(ctx context.Context, userID, roleID uuid.UUID) error {
	return nil
}
func (m *mockRoleRepo) RemoveRole(ctx context.Context, userID, roleID uuid.UUID) error {
	return nil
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

type mockEmailSvc struct{}

func (m *mockEmailSvc) SendVerificationEmail(ctx context.Context, email, token string) error {
	return nil
}
func (m *mockEmailSvc) SendPasswordResetEmail(ctx context.Context, email, token string) error {
	return nil
}

func TestAuthUseCase_Login(t *testing.T) {
	cfg := &config.Config{
		JWTSecret:          "test-secret",
		JWTExpiry:          15 * time.Minute,
		RefreshTokenExpiry: 24 * time.Hour,
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte("StrongPass@1234"), bcrypt.DefaultCost)
	user := &entities.User{
		ID:           uuid.New(),
		Email:        "user@example.com",
		PasswordHash: string(hashed),
		IsVerified:   true,
		IsActive:     true,
	}

	userRepo := &mockUserRepo{
		users: map[string]*entities.User{
			"user@example.com": user,
		},
	}

	jwtGen := jwt.NewJWTGenerator(cfg.JWTSecret)
	useCase := NewAuthUseCase(userRepo, &mockRoleRepo{}, &mockTokenRepo{}, &mockCache{}, &mockEmailSvc{}, jwtGen, cfg)

	// Test Successful Login
	req := dto.LoginRequest{
		Email:    "user@example.com",
		Password: "StrongPass@1234",
	}

	resp, err := useCase.Login(context.Background(), req)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.NotEmpty(t, resp.AccessToken)

	// Test Invalid Password Login
	reqInvalid := dto.LoginRequest{
		Email:    "user@example.com",
		Password: "WrongPassword123",
	}

	_, err = useCase.Login(context.Background(), reqInvalid)
	assert.ErrorIs(t, err, ErrInvalidCreds)
}
