package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

// User Repository Implementation
type postgresUserRepository struct {
	db *gorm.DB
}

func NewPostgresUserRepository(db *gorm.DB) repositories.UserRepository {
	return &postgresUserRepository{db: db}
}

func (r *postgresUserRepository) Create(ctx context.Context, user *entities.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *postgresUserRepository) Update(ctx context.Context, user *entities.User) error {
	// Update user scalar fields and explicitly replace many-to-many roles & zones associations in a transaction
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Roles", "Zones").Save(user).Error; err != nil {
			return err
		}
		if err := tx.Model(user).Association("Roles").Replace(user.Roles); err != nil {
			return err
		}
		return tx.Model(user).Association("Zones").Replace(user.Zones)
	})
}

func (r *postgresUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&entities.User{}, id).Error
}

func (r *postgresUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	var user entities.User
	err := r.db.WithContext(ctx).
		Preload("Roles.Permissions").
		Preload("Zones").
		First(&user, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *postgresUserRepository) FindByEmail(ctx context.Context, email string) (*entities.User, error) {
	var user entities.User
	err := r.db.WithContext(ctx).
		Preload("Roles.Permissions").
		Preload("Zones").
		First(&user, "email = ?", strings.ToLower(email)).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *postgresUserRepository) FindByVerificationToken(ctx context.Context, token string) (*entities.User, error) {
	var user entities.User
	err := r.db.WithContext(ctx).
		Preload("Roles.Permissions").
		Preload("Zones").
		First(&user, "verification_token = ?", token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *postgresUserRepository) FindByResetPasswordToken(ctx context.Context, token string) (*entities.User, error) {
	var user entities.User
	err := r.db.WithContext(ctx).
		Preload("Roles.Permissions").
		Preload("Zones").
		First(&user, "reset_password_token = ?", token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *postgresUserRepository) FindAll(ctx context.Context, page, limit int, sortBy, order, search, filter string) ([]*entities.User, int64, error) {
	var users []*entities.User
	var total int64

	db := r.db.WithContext(ctx).Model(&entities.User{})

	// Filtering / Searching
	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		db = db.Where("LOWER(first_name) LIKE ? OR LOWER(last_name) LIKE ? OR LOWER(email) LIKE ?", searchQuery, searchQuery, searchQuery)
	}

	if filter != "" {
		// Example filter: "verified:true" or "active:false"
		parts := strings.Split(filter, ":")
		if len(parts) == 2 {
			key, val := parts[0], parts[1]
			if key == "verified" {
				db = db.Where("is_verified = ?", val == "true")
			} else if key == "active" {
				db = db.Where("is_active = ?", val == "true")
			}
		}
	}

	// Count total
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Sorting
	allowedSorts := map[string]bool{"created_at": true, "email": true, "first_name": true, "last_name": true}
	if sortBy != "" && allowedSorts[sortBy] {
		if strings.ToUpper(order) != "DESC" {
			order = "ASC"
		}
		db = db.Order(fmt.Sprintf("%s %s", sortBy, order))
	} else {
		db = db.Order("created_at DESC")
	}

	// Pagination
	offset := (page - 1) * limit
	err := db.Preload("Roles.Permissions").Preload("Zones").Limit(limit).Offset(offset).Find(&users).Error
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (r *postgresUserRepository) FindZonesByIDs(ctx context.Context, ids []uuid.UUID) ([]entities.ZoneConfig, error) {
	var zones []entities.ZoneConfig
	if len(ids) == 0 {
		return zones, nil
	}
	err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&zones).Error
	return zones, err
}

func (r *postgresUserRepository) FindAllZones(ctx context.Context) ([]entities.ZoneConfig, error) {
	var zones []entities.ZoneConfig
	err := r.db.WithContext(ctx).Find(&zones).Error
	return zones, err
}

// Role Repository Implementation
type postgresRoleRepository struct {
	db *gorm.DB
}

func NewPostgresRoleRepository(db *gorm.DB) repositories.RoleRepository {
	return &postgresRoleRepository{db: db}
}

func (r *postgresRoleRepository) Create(ctx context.Context, role *entities.Role) error {
	return r.db.WithContext(ctx).Create(role).Error
}

func (r *postgresRoleRepository) Update(ctx context.Context, role *entities.Role) error {
	// Update role scalar fields and explicitly replace many-to-many permissions association in a transaction
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Permissions").Save(role).Error; err != nil {
			return err
		}
		return tx.Model(role).Association("Permissions").Replace(role.Permissions)
	})
}

func (r *postgresRoleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&entities.Role{}, id).Error
}

func (r *postgresRoleRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Role, error) {
	var role entities.Role
	err := r.db.WithContext(ctx).Preload("Permissions").First(&role, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &role, nil
}

func (r *postgresRoleRepository) FindByName(ctx context.Context, name string) (*entities.Role, error) {
	var role entities.Role
	err := r.db.WithContext(ctx).Preload("Permissions").First(&role, "name = ?", strings.ToUpper(name)).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &role, nil
}

func (r *postgresRoleRepository) FindAll(ctx context.Context) ([]*entities.Role, error) {
	var roles []*entities.Role
	err := r.db.WithContext(ctx).Preload("Permissions").Find(&roles).Error
	return roles, err
}

func (r *postgresRoleRepository) AssignRole(ctx context.Context, userID, roleID uuid.UUID) error {
	return r.db.WithContext(ctx).Exec("INSERT INTO user_roles (user_id, role_id) VALUES (?, ?) ON CONFLICT DO NOTHING", userID, roleID).Error
}

func (r *postgresRoleRepository) RemoveRole(ctx context.Context, userID, roleID uuid.UUID) error {
	return r.db.WithContext(ctx).Exec("DELETE FROM user_roles WHERE user_id = ? AND role_id = ?", userID, roleID).Error
}

// Permission Repository Implementation
type postgresPermissionRepository struct {
	db *gorm.DB
}

func NewPostgresPermissionRepository(db *gorm.DB) repositories.PermissionRepository {
	return &postgresPermissionRepository{db: db}
}

func (r *postgresPermissionRepository) Create(ctx context.Context, perm *entities.Permission) error {
	return r.db.WithContext(ctx).Create(perm).Error
}

func (r *postgresPermissionRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Permission, error) {
	var perm entities.Permission
	err := r.db.WithContext(ctx).First(&perm, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &perm, nil
}

func (r *postgresPermissionRepository) FindByName(ctx context.Context, name string) (*entities.Permission, error) {
	var perm entities.Permission
	err := r.db.WithContext(ctx).First(&perm, "name = ?", strings.ToUpper(name)).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &perm, nil
}

func (r *postgresPermissionRepository) FindAll(ctx context.Context) ([]*entities.Permission, error) {
	var perms []*entities.Permission
	err := r.db.WithContext(ctx).Find(&perms).Error
	return perms, err
}

func (r *postgresPermissionRepository) AssignPermissionToRole(ctx context.Context, roleID, permID uuid.UUID) error {
	return r.db.WithContext(ctx).Exec("INSERT INTO role_permissions (role_id, permission_id) VALUES (?, ?) ON CONFLICT DO NOTHING", roleID, permID).Error
}

// Refresh Token Repository Implementation
type postgresRefreshTokenRepository struct {
	db *gorm.DB
}

func NewPostgresRefreshTokenRepository(db *gorm.DB) repositories.RefreshTokenRepository {
	return &postgresRefreshTokenRepository{db: db}
}

func (r *postgresRefreshTokenRepository) Create(ctx context.Context, token *entities.RefreshToken) error {
	return r.db.WithContext(ctx).Create(token).Error
}

func (r *postgresRefreshTokenRepository) FindByToken(ctx context.Context, token string) (*entities.RefreshToken, error) {
	var rt entities.RefreshToken
	err := r.db.WithContext(ctx).First(&rt, "token = ?", token).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &rt, nil
}

func (r *postgresRefreshTokenRepository) Revoke(ctx context.Context, token string) error {
	return r.db.WithContext(ctx).Model(&entities.RefreshToken{}).
		Where("token = ?", token).
		Update("revoked", true).Error
}

func (r *postgresRefreshTokenRepository) RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&entities.RefreshToken{}).
		Where("user_id = ?", userID).
		Update("revoked", true).Error
}

// Audit Log Repository Implementation
type postgresAuditLogRepository struct {
	db *gorm.DB
}

func NewPostgresAuditLogRepository(db *gorm.DB) repositories.AuditLogRepository {
	return &postgresAuditLogRepository{db: db}
}

func (r *postgresAuditLogRepository) Create(ctx context.Context, log *entities.AuditLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *postgresAuditLogRepository) FindAll(ctx context.Context, page, limit int) ([]*entities.AuditLog, int64, error) {
	var logs []*entities.AuditLog
	var total int64

	db := r.db.WithContext(ctx).Model(&entities.AuditLog{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&logs).Error
	return logs, total, err
}

// Pickup Request Repository Implementation
type postgresPickupRequestRepository struct {
	db *gorm.DB
}

func NewPostgresPickupRequestRepository(db *gorm.DB) repositories.PickupRequestRepository {
	return &postgresPickupRequestRepository{db: db}
}

func (r *postgresPickupRequestRepository) Create(ctx context.Context, req *entities.PickupRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *postgresPickupRequestRepository) Update(ctx context.Context, req *entities.PickupRequest) error {
	return r.db.WithContext(ctx).Save(req).Error
}

func (r *postgresPickupRequestRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.PickupRequest, error) {
	var req entities.PickupRequest
	err := r.db.WithContext(ctx).Preload("Donor").Preload("Collector").First(&req, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &req, nil
}

func (r *postgresPickupRequestRepository) FindByDonorID(ctx context.Context, donorID uuid.UUID, page, limit int) ([]*entities.PickupRequest, int64, error) {
	var reqs []*entities.PickupRequest
	var total int64

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	db := r.db.WithContext(ctx).Model(&entities.PickupRequest{}).Where("donor_id = ?", donorID)

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := db.Preload("Donor").Preload("Collector").Order("created_at DESC").Limit(limit).Offset(offset).Find(&reqs).Error
	return reqs, total, err
}

func (r *postgresPickupRequestRepository) FindCompletedByDonorID(ctx context.Context, donorID uuid.UUID) ([]*entities.PickupRequest, error) {
	var reqs []*entities.PickupRequest
	err := r.db.WithContext(ctx).Where("donor_id = ? AND status = 'COMPLETED'", donorID).Find(&reqs).Error
	return reqs, err
}

func (r *postgresPickupRequestRepository) FindByCollectorID(ctx context.Context, collectorID uuid.UUID) ([]*entities.PickupRequest, error) {
	var reqs []*entities.PickupRequest
	err := r.db.WithContext(ctx).Preload("Donor").Preload("Collector").Where("collector_id = ?", collectorID).Order("created_at DESC").Find(&reqs).Error
	return reqs, err
}

func (r *postgresPickupRequestRepository) FindAll(ctx context.Context, page, limit int, status string) ([]*entities.PickupRequest, int64, error) {
	var reqs []*entities.PickupRequest
	var total int64

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	db := r.db.WithContext(ctx).Model(&entities.PickupRequest{})
	if status != "" {
		db = db.Where("status = ?", status)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := db.Preload("Donor").Preload("Collector").Order("created_at DESC").Limit(limit).Offset(offset).Find(&reqs).Error
	return reqs, total, err
}

func (r *postgresPickupRequestRepository) FindByZoneIDs(ctx context.Context, zoneIDs []uuid.UUID, page, limit int, status string) ([]*entities.PickupRequest, int64, error) {
	var reqs []*entities.PickupRequest
	var total int64

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	db := r.db.WithContext(ctx).Model(&entities.PickupRequest{})
	if status != "" {
		db = db.Where("status = ?", status)
	}

	if len(zoneIDs) > 0 {
		db = db.Where("zone_id IN ?", zoneIDs)
	} else {
		db = db.Where("1 = 0")
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := db.Preload("Donor").Preload("Collector").Order("created_at DESC").Limit(limit).Offset(offset).Find(&reqs).Error
	return reqs, total, err
}

func (r *postgresPickupRequestRepository) FindByCollectorOrZonePending(ctx context.Context, collectorID uuid.UUID, zoneIDs []uuid.UUID, page, limit int, status string) ([]*entities.PickupRequest, int64, error) {
	var reqs []*entities.PickupRequest
	var total int64

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	db := r.db.WithContext(ctx).Model(&entities.PickupRequest{})

	if len(zoneIDs) > 0 {
		db = db.Where("collector_id = ? OR (zone_id IN ? AND (collector_id IS NULL OR status = 'PENDING'))", collectorID, zoneIDs)
	} else {
		db = db.Where("collector_id = ?", collectorID)
	}

	if status != "" {
		db = db.Where("status = ?", status)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := db.Preload("Donor").Preload("Collector").Order("created_at DESC").Limit(limit).Offset(offset).Find(&reqs).Error
	return reqs, total, err
}

func (r *postgresPickupRequestRepository) FindAllPricingConfigs(ctx context.Context) ([]*entities.PricingConfig, error) {
	var configs []*entities.PricingConfig
	err := r.db.WithContext(ctx).Find(&configs).Error
	return configs, err
}

func (r *postgresPickupRequestRepository) UpdatePricingConfig(ctx context.Context, config *entities.PricingConfig) error {
	return r.db.WithContext(ctx).Exec(
		"INSERT INTO pricing_configs (grade, price_per_l, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP) ON CONFLICT (grade) DO UPDATE SET price_per_l = EXCLUDED.price_per_l, updated_at = CURRENT_TIMESTAMP",
		config.Grade, config.PricePerL,
	).Error
}

// Tank Repository Implementation
type postgresTankRepository struct {
	db *gorm.DB
}

func NewPostgresTankRepository(db *gorm.DB) repositories.TankRepository {
	return &postgresTankRepository{db: db}
}

func (r *postgresTankRepository) Create(ctx context.Context, tank *entities.Tank) error {
	return r.db.WithContext(ctx).Create(tank).Error
}

func (r *postgresTankRepository) Update(ctx context.Context, tank *entities.Tank) error {
	return r.db.WithContext(ctx).Save(tank).Error
}

func (r *postgresTankRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Tank, error) {
	var tank entities.Tank
	err := r.db.WithContext(ctx).First(&tank, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &tank, nil
}

func (r *postgresTankRepository) FindAll(ctx context.Context) ([]*entities.Tank, error) {
	var tanks []*entities.Tank
	err := r.db.WithContext(ctx).Order("name ASC").Find(&tanks).Error
	return tanks, err
}

// Auction Lot Repository Implementation
type postgresAuctionLotRepository struct {
	db *gorm.DB
}

func NewPostgresAuctionLotRepository(db *gorm.DB) repositories.AuctionLotRepository {
	return &postgresAuctionLotRepository{db: db}
}

func (r *postgresAuctionLotRepository) Create(ctx context.Context, lot *entities.AuctionLot) error {
	return r.db.WithContext(ctx).Create(lot).Error
}

func (r *postgresAuctionLotRepository) Update(ctx context.Context, lot *entities.AuctionLot) error {
	return r.db.WithContext(ctx).Save(lot).Error
}

func (r *postgresAuctionLotRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.AuctionLot, error) {
	var lot entities.AuctionLot
	err := r.db.WithContext(ctx).Preload("Bids.Recycler").First(&lot, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &lot, nil
}

func (r *postgresAuctionLotRepository) FindAll(ctx context.Context, status string) ([]*entities.AuctionLot, error) {
	var lots []*entities.AuctionLot
	db := r.db.WithContext(ctx).Preload("Bids.Recycler")
	if status != "" {
		db = db.Where("status = ?", status)
	}
	err := db.Order("closes_at DESC").Find(&lots).Error
	return lots, err
}

func (r *postgresAuctionLotRepository) CreateBid(ctx context.Context, bid *entities.Bid) error {
	return r.db.WithContext(ctx).Create(bid).Error
}

func (r *postgresAuctionLotRepository) FindBidsByLotID(ctx context.Context, lotID uuid.UUID) ([]*entities.Bid, error) {
	var bids []*entities.Bid
	err := r.db.WithContext(ctx).Preload("Recycler").Where("lot_id = ?", lotID).Order("price_per_l DESC").Find(&bids).Error
	return bids, err
}
