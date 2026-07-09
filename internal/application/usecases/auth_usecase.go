package usecases

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/config"
	"github.com/naren/b2b-backend/internal/application/dto"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/internal/domain/repositories"
	"github.com/naren/b2b-backend/internal/infrastructure/cache"
	"github.com/naren/b2b-backend/internal/infrastructure/email"
	"github.com/naren/b2b-backend/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserExists         = errors.New("user with this email already exists")
	ErrInvalidCreds       = errors.New("invalid email or password")
	ErrAccountLocked      = errors.New("account is temporarily locked due to too many failed attempts")
	ErrUserNotVerified    = errors.New("email is not verified")
	ErrUserInactive       = errors.New("account is deactivated")
	ErrInvalidToken       = errors.New("invalid or expired token")
	ErrInvalidOldPassword = errors.New("incorrect old password")
)

type AuthUseCase interface {
	Register(ctx context.Context, req dto.RegisterRequest) (*dto.UserResponse, error)
	Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error)
	Logout(ctx context.Context, userID uuid.UUID, accessToken string, accessTokenExpiry time.Duration) error
	Refresh(ctx context.Context, req dto.RefreshTokenRequest) (*dto.LoginResponse, error)
	ForgotPassword(ctx context.Context, req dto.ForgotPasswordRequest) error
	ResetPassword(ctx context.Context, req dto.ResetPasswordRequest) error
	ChangePassword(ctx context.Context, userID uuid.UUID, req dto.ChangePasswordRequest) error
	VerifyEmail(ctx context.Context, req dto.VerifyEmailRequest) error
	ResendVerification(ctx context.Context, emailStr string) error
}

type authUseCase struct {
	userRepo  repositories.UserRepository
	roleRepo  repositories.RoleRepository
	tokenRepo repositories.RefreshTokenRepository
	cache     cache.TokenBlacklistCache
	emailSvc  email.EmailService
	jwtGen    jwt.TokenGenerator
	cfg       *config.Config
}

func NewAuthUseCase(
	userRepo repositories.UserRepository,
	roleRepo repositories.RoleRepository,
	tokenRepo repositories.RefreshTokenRepository,
	cache cache.TokenBlacklistCache,
	emailSvc email.EmailService,
	jwtGen jwt.TokenGenerator,
	cfg *config.Config,
) AuthUseCase {
	return &authUseCase{
		userRepo:  userRepo,
		roleRepo:  roleRepo,
		tokenRepo: tokenRepo,
		cache:     cache,
		emailSvc:  emailSvc,
		jwtGen:    jwtGen,
		cfg:       cfg,
	}
}

func (u *authUseCase) Register(ctx context.Context, req dto.RegisterRequest) (*dto.UserResponse, error) {
	existing, err := u.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrUserExists
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Fetch default USER role
	userRole, err := u.roleRepo.FindByName(ctx, "USER")
	if err != nil || userRole == nil {
		return nil, fmt.Errorf("default USER role not found: %w", err)
	}

	verificationToken := generateRandomToken()
	user := &entities.User{
		Email:                strings.ToLower(req.Email),
		PasswordHash:         string(hashed),
		FirstName:            req.FirstName,
		LastName:             req.LastName,
		IsVerified:           false,
		IsActive:             true,
		VerificationToken:    &verificationToken,
		Roles:                []entities.Role{*userRole},
		DrivingLicenseNumber: req.DrivingLicenseNumber,
		DrivingLicenseDocURL: req.DrivingLicenseDocURL,
		RcNumber:             req.RcNumber,
		RcDocURL:             req.RcDocURL,
		VehicleNumber:        req.VehicleNumber,
		VehicleDocURL:        req.VehicleDocURL,
		InsuranceNumber:      req.InsuranceNumber,
		InsuranceDocURL:      req.InsuranceDocURL,
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	// Send verification email asynchronously
	go func() {
		_ = u.emailSvc.SendVerificationEmail(context.Background(), user.Email, verificationToken)
	}()

	return mapToUserResponse(user), nil
}

func (u *authUseCase) Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error) {
	user, err := u.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrInvalidCreds
	}

	if !user.IsActive {
		return nil, ErrUserInactive
	}

	// Check lockout
	if user.LockedUntil != nil && user.LockedUntil.After(time.Now()) {
		return nil, fmt.Errorf("%w: locked until %v", ErrAccountLocked, user.LockedUntil)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		// Increment login attempts
		user.LoginAttempts++
		if user.LoginAttempts >= 5 {
			lockDuration := 15 * time.Minute
			lockTime := time.Now().Add(lockDuration)
			user.LockedUntil = &lockTime
		}
		_ = u.userRepo.Update(ctx, user)
		return nil, ErrInvalidCreds
	}

	if !user.IsVerified {
		return nil, ErrUserNotVerified
	}

	// Reset attempts on successful login
	if user.LoginAttempts > 0 || user.LockedUntil != nil {
		user.LoginAttempts = 0
		user.LockedUntil = nil
		_ = u.userRepo.Update(ctx, user)
	}

	// Gather role names
	var roles []string
	for _, role := range user.Roles {
		roles = append(roles, role.Name)
	}

	// Gather zone IDs
	var zoneIDs []string
	for _, zone := range user.Zones {
		zoneIDs = append(zoneIDs, zone.ID.String())
	}

	// Generate access token
	accessToken, err := u.jwtGen.GenerateToken(user.ID, user.Email, roles, zoneIDs, u.cfg.JWTExpiry)
	if err != nil {
		return nil, err
	}

	// Generate refresh token
	rfTokenStr := generateRandomToken()
	refreshToken := &entities.RefreshToken{
		UserID:    user.ID,
		Token:     rfTokenStr,
		ExpiresAt: time.Now().Add(u.cfg.RefreshTokenExpiry),
		Revoked:   false,
	}

	if err := u.tokenRepo.Create(ctx, refreshToken); err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: rfTokenStr,
		User:         *mapToUserResponse(user),
	}, nil
}

func (u *authUseCase) Logout(ctx context.Context, userID uuid.UUID, accessToken string, accessTokenExpiry time.Duration) error {
	// Revoke all refresh tokens for the user
	if err := u.tokenRepo.RevokeAllUserTokens(ctx, userID); err != nil {
		return err
	}

	// Blacklist current access token in Redis
	return u.cache.BlacklistToken(ctx, accessToken, accessTokenExpiry)
}

func (u *authUseCase) Refresh(ctx context.Context, req dto.RefreshTokenRequest) (*dto.LoginResponse, error) {
	rt, err := u.tokenRepo.FindByToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, err
	}
	if rt == nil || rt.Revoked || rt.ExpiresAt.Before(time.Now()) {
		return nil, ErrInvalidToken
	}

	user, err := u.userRepo.FindByID(ctx, rt.UserID)
	if err != nil || user == nil {
		return nil, ErrInvalidToken
	}

	if !user.IsActive {
		return nil, ErrUserInactive
	}

	// Revoke old refresh token
	if err := u.tokenRepo.Revoke(ctx, rt.Token); err != nil {
		return nil, err
	}

	// Gather role names
	var roles []string
	for _, role := range user.Roles {
		roles = append(roles, role.Name)
	}

	// Gather zone IDs
	var zoneIDs []string
	for _, zone := range user.Zones {
		zoneIDs = append(zoneIDs, zone.ID.String())
	}

	// Generate new tokens
	accessToken, err := u.jwtGen.GenerateToken(user.ID, user.Email, roles, zoneIDs, u.cfg.JWTExpiry)
	if err != nil {
		return nil, err
	}

	newRfTokenStr := generateRandomToken()
	newRefreshToken := &entities.RefreshToken{
		UserID:    user.ID,
		Token:     newRfTokenStr,
		ExpiresAt: time.Now().Add(u.cfg.RefreshTokenExpiry),
		Revoked:   false,
	}

	if err := u.tokenRepo.Create(ctx, newRefreshToken); err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: newRfTokenStr,
		User:         *mapToUserResponse(user),
	}, nil
}

func (u *authUseCase) ForgotPassword(ctx context.Context, req dto.ForgotPasswordRequest) error {
	user, err := u.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return err
	}
	if user == nil {
		// Return nil (success) to prevent user enumeration attacks
		return nil
	}

	resetToken := generateRandomToken()
	expiry := time.Now().Add(1 * time.Hour)

	user.ResetPasswordToken = &resetToken
	user.ResetPasswordExpiry = &expiry

	if err := u.userRepo.Update(ctx, user); err != nil {
		return err
	}

	go func() {
		_ = u.emailSvc.SendPasswordResetEmail(context.Background(), user.Email, resetToken)
	}()

	return nil
}

func (u *authUseCase) ResetPassword(ctx context.Context, req dto.ResetPasswordRequest) error {
	user, err := u.userRepo.FindByResetPasswordToken(ctx, req.Token)
	if err != nil {
		return err
	}
	if user == nil || user.ResetPasswordExpiry == nil || user.ResetPasswordExpiry.Before(time.Now()) {
		return ErrInvalidToken
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hashed)
	user.ResetPasswordToken = nil
	user.ResetPasswordExpiry = nil
	user.LoginAttempts = 0
	user.LockedUntil = nil

	return u.userRepo.Update(ctx, user)
}

func (u *authUseCase) ChangePassword(ctx context.Context, userID uuid.UUID, req dto.ChangePasswordRequest) error {
	user, err := u.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrInvalidToken
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword))
	if err != nil {
		return ErrInvalidOldPassword
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hashed)
	return u.userRepo.Update(ctx, user)
}

func (u *authUseCase) VerifyEmail(ctx context.Context, req dto.VerifyEmailRequest) error {
	user, err := u.userRepo.FindByVerificationToken(ctx, req.Token)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrInvalidToken
	}

	user.IsVerified = true
	user.VerificationToken = nil

	return u.userRepo.Update(ctx, user)
}

func (u *authUseCase) ResendVerification(ctx context.Context, emailStr string) error {
	user, err := u.userRepo.FindByEmail(ctx, emailStr)
	if err != nil {
		return err
	}
	if user == nil {
		return nil
	}

	if user.IsVerified {
		return errors.New("email is already verified")
	}

	token := generateRandomToken()
	user.VerificationToken = &token

	if err := u.userRepo.Update(ctx, user); err != nil {
		return err
	}

	go func() {
		_ = u.emailSvc.SendVerificationEmail(context.Background(), user.Email, token)
	}()

	return nil
}

// Helpers
func generateRandomToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func mapToUserResponse(user *entities.User) *dto.UserResponse {
	var roles []string
	permissionsMap := make(map[string]bool)
	for _, role := range user.Roles {
		roles = append(roles, role.Name)
		for _, perm := range role.Permissions {
			permissionsMap[perm.Name] = true
		}
	}

	var permissions []string
	for permName := range permissionsMap {
		permissions = append(permissions, permName)
	}

	var zoneIDs []string
	for _, z := range user.Zones {
		zoneIDs = append(zoneIDs, z.ID.String())
	}

	return &dto.UserResponse{
		ID:                   user.ID,
		Email:                user.Email,
		Phone:                user.Phone,
		FirstName:            user.FirstName,
		LastName:             user.LastName,
		Roles:                roles,
		Permissions:          permissions,
		ZoneIDs:              zoneIDs,
		State:                user.State,
		District:             user.District,
		City:                 user.City,
		PinCode:              user.PinCode,
		Address:              user.Address,
		IsVerified:           user.IsVerified,
		IsActive:             user.IsActive,
		IsOnboarded:          user.IsOnboarded,
		KycType:              user.KycType,
		KycNumber:            user.KycNumber,
		PayoutType:           user.PayoutType,
		PayoutAddress:        user.PayoutAddress,
		CurrentLatitude:      user.CurrentLatitude,
		CurrentLongitude:     user.CurrentLongitude,
		DrivingLicenseNumber: user.DrivingLicenseNumber,
		DrivingLicenseDocURL: user.DrivingLicenseDocURL,
		RcNumber:             user.RcNumber,
		RcDocURL:             user.RcDocURL,
		VehicleNumber:        user.VehicleNumber,
		VehicleDocURL:        user.VehicleDocURL,
		InsuranceNumber:      user.InsuranceNumber,
		InsuranceDocURL:      user.InsuranceDocURL,
		CreatedAt:            user.CreatedAt,
		UpdatedAt:            user.UpdatedAt,
	}
}
