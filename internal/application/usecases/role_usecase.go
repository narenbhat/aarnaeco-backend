package usecases

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/application/dto"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/internal/domain/repositories"
	"github.com/redis/go-redis/v9"
)

var (
	ErrPermissionNotFound = errors.New("permission not found")
	ErrRoleExists         = errors.New("role already exists")
	ErrPermissionExists   = errors.New("permission already exists")
)

type RoleUseCase interface {
	CreateRole(ctx context.Context, req dto.CreateRoleRequest) (*dto.RoleResponse, error)
	UpdateRole(ctx context.Context, id uuid.UUID, req dto.UpdateRoleRequest) (*dto.RoleResponse, error)
	DeleteRole(ctx context.Context, id uuid.UUID) error
	GetAllRoles(ctx context.Context) ([]*dto.RoleResponse, error)
	GetAllPermissions(ctx context.Context) ([]*dto.PermissionResponse, error)
	CreatePermission(ctx context.Context, req dto.CreatePermissionRequest) (*dto.PermissionResponse, error)
	GetAuditLogs(ctx context.Context, page, limit int) ([]*dto.AuditLogResponse, int64, error)
}

type roleUseCase struct {
	roleRepo    repositories.RoleRepository
	permRepo    repositories.PermissionRepository
	auditRepo   repositories.AuditLogRepository
	redisClient *redis.Client
}

func NewRoleUseCase(
	roleRepo repositories.RoleRepository,
	permRepo repositories.PermissionRepository,
	auditRepo repositories.AuditLogRepository,
	redisClient *redis.Client,
) RoleUseCase {
	return &roleUseCase{
		roleRepo:    roleRepo,
		permRepo:    permRepo,
		auditRepo:   auditRepo,
		redisClient: redisClient,
	}
}

func (u *roleUseCase) CreateRole(ctx context.Context, req dto.CreateRoleRequest) (*dto.RoleResponse, error) {
	existing, err := u.roleRepo.FindByName(ctx, req.Name)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrRoleExists
	}

	var perms []entities.Permission
	for _, permName := range req.Permissions {
		perm, err := u.permRepo.FindByName(ctx, permName)
		if err != nil || perm == nil {
			return nil, fmt.Errorf("%w: %s", ErrPermissionNotFound, permName)
		}
		perms = append(perms, *perm)
	}

	role := &entities.Role{
		Name:        strings.ToUpper(req.Name),
		Description: req.Description,
		Permissions: perms,
	}

	if err := u.roleRepo.Create(ctx, role); err != nil {
		return nil, err
	}

	return mapToRoleResponse(role), nil
}

func (u *roleUseCase) UpdateRole(ctx context.Context, id uuid.UUID, req dto.UpdateRoleRequest) (*dto.RoleResponse, error) {
	role, err := u.roleRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, ErrRoleNotFound
	}

	if req.Name != "" {
		role.Name = strings.ToUpper(req.Name)
	}
	if req.Description != "" {
		role.Description = req.Description
	}

	if len(req.Permissions) > 0 {
		var perms []entities.Permission
		for _, permName := range req.Permissions {
			perm, err := u.permRepo.FindByName(ctx, permName)
			if err != nil || perm == nil {
				return nil, fmt.Errorf("%w: %s", ErrPermissionNotFound, permName)
			}
			perms = append(perms, *perm)
		}
		role.Permissions = perms
	}

	if err := u.roleRepo.Update(ctx, role); err != nil {
		return nil, err
	}

	if u.redisClient != nil {
		var cursor uint64
		for {
			var keys []string
			var err error
			keys, cursor, err = u.redisClient.Scan(ctx, cursor, "user:*:permissions", 100).Result()
			if err != nil {
				break
			}
			if len(keys) > 0 {
				u.redisClient.Del(ctx, keys...)
			}
			if cursor == 0 {
				break
			}
		}
	}

	return mapToRoleResponse(role), nil
}

func (u *roleUseCase) DeleteRole(ctx context.Context, id uuid.UUID) error {
	role, err := u.roleRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if role == nil {
		return ErrRoleNotFound
	}
	return u.roleRepo.Delete(ctx, id)
}

func (u *roleUseCase) GetAllRoles(ctx context.Context) ([]*dto.RoleResponse, error) {
	roles, err := u.roleRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	var res []*dto.RoleResponse
	for _, role := range roles {
		res = append(res, mapToRoleResponse(role))
	}
	return res, nil
}

func (u *roleUseCase) GetAllPermissions(ctx context.Context) ([]*dto.PermissionResponse, error) {
	perms, err := u.permRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	var res []*dto.PermissionResponse
	for _, perm := range perms {
		res = append(res, &dto.PermissionResponse{
			ID:          perm.ID,
			Name:        perm.Name,
			Description: perm.Description,
		})
	}
	return res, nil
}

func (u *roleUseCase) CreatePermission(ctx context.Context, req dto.CreatePermissionRequest) (*dto.PermissionResponse, error) {
	existing, err := u.permRepo.FindByName(ctx, req.Name)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrPermissionExists
	}

	perm := &entities.Permission{
		Name:        strings.ToUpper(req.Name),
		Description: req.Description,
	}

	if err := u.permRepo.Create(ctx, perm); err != nil {
		return nil, err
	}

	return &dto.PermissionResponse{
		ID:          perm.ID,
		Name:        perm.Name,
		Description: perm.Description,
	}, nil
}

func (u *roleUseCase) GetAuditLogs(ctx context.Context, page, limit int) ([]*dto.AuditLogResponse, int64, error) {
	logs, total, err := u.auditRepo.FindAll(ctx, page, limit)
	if err != nil {
		return nil, 0, err
	}

	var res []*dto.AuditLogResponse
	for _, log := range logs {
		res = append(res, &dto.AuditLogResponse{
			ID:        log.ID,
			UserID:    log.UserID,
			Action:    log.Action,
			Endpoint:  log.Endpoint,
			IPAddress: log.IPAddress,
			UserAgent: log.UserAgent,
			Details:   log.Details,
			CreatedAt: log.CreatedAt,
		})
	}

	return res, total, nil
}

func mapToRoleResponse(role *entities.Role) *dto.RoleResponse {
	var perms []dto.PermissionResponse
	for _, p := range role.Permissions {
		perms = append(perms, dto.PermissionResponse{
			ID:          p.ID,
			Name:        p.Name,
			Description: p.Description,
		})
	}

	return &dto.RoleResponse{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
		Permissions: perms,
		CreatedAt:   role.CreatedAt,
		UpdatedAt:   role.UpdatedAt,
	}
}
