package usecases

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/application/dto"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/internal/domain/repositories"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrRoleNotFound = errors.New("role not found")
	ErrUserNotFound = errors.New("user not found")
)

type UserUseCase interface {
	CreateUser(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error)
	UpdateUser(ctx context.Context, id uuid.UUID, req dto.UpdateUserRequest) (*dto.UserResponse, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
	GetUserByID(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error)
	GetAllUsers(ctx context.Context, page, limit int, sortBy, order, search, filter string) ([]*dto.UserResponse, int64, error)
}

type userUseCase struct {
	userRepo    repositories.UserRepository
	roleRepo    repositories.RoleRepository
	redisClient *redis.Client
}

func NewUserUseCase(userRepo repositories.UserRepository, roleRepo repositories.RoleRepository, redisClient *redis.Client) UserUseCase {
	return &userUseCase{
		userRepo:    userRepo,
		roleRepo:    roleRepo,
		redisClient: redisClient,
	}
}

func (u *userUseCase) CreateUser(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error) {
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

	var assignedRoles []entities.Role
	for _, roleName := range req.Roles {
		role, err := u.roleRepo.FindByName(ctx, roleName)
		if err != nil || role == nil {
			return nil, fmt.Errorf("%w: %s", ErrRoleNotFound, roleName)
		}
		assignedRoles = append(assignedRoles, *role)
	}

	var assignedZones []entities.ZoneConfig
	if len(req.ZoneIDs) > 0 {
		var uuids []uuid.UUID
		for _, idStr := range req.ZoneIDs {
			if uid, err := uuid.Parse(idStr); err == nil {
				uuids = append(uuids, uid)
			}
		}
		zones, err := u.userRepo.FindZonesByIDs(ctx, uuids)
		if err != nil {
			return nil, err
		}
		assignedZones = zones
	} else if req.PinCode != "" || req.District != "" || req.State != "" {
		if matchedZones, err := u.resolveZonesForUser(ctx, req.State, req.District, req.PinCode); err == nil && len(matchedZones) > 0 {
			assignedZones = matchedZones
		}
	}

	user := &entities.User{
		Email:        strings.ToLower(req.Email),
		PasswordHash: string(hashed),
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Phone:        req.Phone,
		IsVerified:   true, // Admin-created users are auto-verified
		IsActive:     true,
		Roles:        assignedRoles,
		Zones:        assignedZones,
		State:        req.State,
		District:     req.District,
		City:         req.City,
		PinCode:      req.PinCode,
		Address:      req.Address,
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return mapToUserResponse(user), nil
}

func (u *userUseCase) UpdateUser(ctx context.Context, id uuid.UUID, req dto.UpdateUserRequest) (*dto.UserResponse, error) {
	user, err := u.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.State != "" {
		user.State = req.State
	}
	if req.District != "" {
		user.District = req.District
	}
	if req.City != "" {
		user.City = req.City
	}
	if req.PinCode != "" {
		user.PinCode = req.PinCode
	}
	if req.Address != "" {
		user.Address = req.Address
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}
	if req.IsVerified != nil {
		user.IsVerified = *req.IsVerified
	}
	if req.IsOnboarded != nil {
		user.IsOnboarded = *req.IsOnboarded
	}
	if req.KycType != "" {
		user.KycType = req.KycType
	}
	if req.KycNumber != "" {
		user.KycNumber = req.KycNumber
	}
	if req.PayoutType != "" {
		user.PayoutType = req.PayoutType
	}
	if req.PayoutAddress != "" {
		user.PayoutAddress = req.PayoutAddress
	}
	if req.CurrentLatitude != nil {
		user.CurrentLatitude = req.CurrentLatitude
	}
	if req.CurrentLongitude != nil {
		user.CurrentLongitude = req.CurrentLongitude
	}
	if req.LicenseExpiry != nil {
		user.LicenseExpiry = req.LicenseExpiry
	}
	if req.InsuranceExpiry != nil {
		user.InsuranceExpiry = req.InsuranceExpiry
	}
	if req.DrivingLicenseNumber != "" {
		user.DrivingLicenseNumber = req.DrivingLicenseNumber
	}
	if req.DrivingLicenseDocURL != "" {
		user.DrivingLicenseDocURL = req.DrivingLicenseDocURL
	}
	if req.RcNumber != "" {
		user.RcNumber = req.RcNumber
	}
	if req.RcDocURL != "" {
		user.RcDocURL = req.RcDocURL
	}
	if req.VehicleNumber != "" {
		user.VehicleNumber = req.VehicleNumber
	}
	if req.VehicleDocURL != "" {
		user.VehicleDocURL = req.VehicleDocURL
	}
	if req.InsuranceNumber != "" {
		user.InsuranceNumber = req.InsuranceNumber
	}
	if req.InsuranceDocURL != "" {
		user.InsuranceDocURL = req.InsuranceDocURL
	}

	if len(req.Roles) > 0 {
		var assignedRoles []entities.Role
		for _, roleName := range req.Roles {
			role, err := u.roleRepo.FindByName(ctx, roleName)
			if err != nil || role == nil {
				return nil, fmt.Errorf("%w: %s", ErrRoleNotFound, roleName)
			}
			assignedRoles = append(assignedRoles, *role)
		}
		user.Roles = assignedRoles
	}

	if req.ZoneIDs != nil {
		var uuids []uuid.UUID
		for _, idStr := range req.ZoneIDs {
			if uid, err := uuid.Parse(idStr); err == nil {
				uuids = append(uuids, uid)
			}
		}
		zones, err := u.userRepo.FindZonesByIDs(ctx, uuids)
		if err != nil {
			return nil, err
		}
		user.Zones = zones
	} else if req.PinCode != "" || req.District != "" || req.State != "" {
		state := user.State
		if req.State != "" {
			state = req.State
		}
		district := user.District
		if req.District != "" {
			district = req.District
		}
		pincode := user.PinCode
		if req.PinCode != "" {
			pincode = req.PinCode
		}
		if matchedZones, err := u.resolveZonesForUser(ctx, state, district, pincode); err == nil && len(matchedZones) > 0 {
			user.Zones = matchedZones
		}
	}

	// Save updates (full association save)
	if err := u.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	// Refetch to ensure all associations are correctly populated
	updatedUser, err := u.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if u.redisClient != nil {
		u.redisClient.Del(ctx, fmt.Sprintf("user:%s:permissions", id.String()))
	}

	return mapToUserResponse(updatedUser), nil
}

func (u *userUseCase) DeleteUser(ctx context.Context, id uuid.UUID) error {
	user, err := u.userRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}
	return u.userRepo.Delete(ctx, id)
}

func (u *userUseCase) GetUserByID(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error) {
	user, err := u.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return mapToUserResponse(user), nil
}

func (u *userUseCase) GetAllUsers(ctx context.Context, page, limit int, sortBy, order, search, filter string) ([]*dto.UserResponse, int64, error) {
	users, total, err := u.userRepo.FindAll(ctx, page, limit, sortBy, order, search, filter)
	if err != nil {
		return nil, 0, err
	}

	var res []*dto.UserResponse
	for _, user := range users {
		res = append(res, mapToUserResponse(user))
	}

	return res, total, nil
}

func (u *userUseCase) resolveZonesForUser(ctx context.Context, state, district, pincode string) ([]entities.ZoneConfig, error) {
	zones, err := u.userRepo.FindAllZones(ctx)
	if err != nil {
		return nil, err
	}
	var matched []entities.ZoneConfig

	// 1. Try PinCode match
	if pincode != "" {
		for _, zone := range zones {
			if zone.PinCodes != "" {
				var pcs []string
				if err := json.Unmarshal([]byte(zone.PinCodes), &pcs); err == nil {
					for _, pc := range pcs {
						if strings.TrimSpace(pc) == strings.TrimSpace(pincode) {
							matched = append(matched, zone)
							break
						}
					}
				}
			}
		}
	}
	if len(matched) > 0 {
		return matched, nil
	}

	// 2. Try District fallback
	if district != "" && state != "" {
		for _, zone := range zones {
			if strings.EqualFold(strings.TrimSpace(zone.District), strings.TrimSpace(district)) &&
				strings.EqualFold(strings.TrimSpace(zone.State), strings.TrimSpace(state)) {
				matched = append(matched, zone)
				break
			}
		}
	}
	if len(matched) > 0 {
		return matched, nil
	}

	// 3. Try State fallback
	if state != "" {
		for _, zone := range zones {
			if strings.EqualFold(strings.TrimSpace(zone.State), strings.TrimSpace(state)) {
				matched = append(matched, zone)
				break
			}
		}
	}

	return matched, nil
}
