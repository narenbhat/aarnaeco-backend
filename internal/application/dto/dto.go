package dto

import (
	"time"

	"github.com/google/uuid"
)

// Auth DTOs
type RegisterRequest struct {
	Email                string `json:"email" binding:"required" validate:"required,email"`
	Password             string `json:"password" binding:"required" validate:"required,min=10,password_strength"`
	FirstName            string `json:"first_name" binding:"required" validate:"required,max=100"`
	LastName             string `json:"last_name" binding:"required" validate:"required,max=100"`
	DrivingLicenseNumber string `json:"driving_license_number" validate:"omitempty,max=100"`
	DrivingLicenseDocURL string `json:"driving_license_doc_url" validate:"omitempty,max=255"`
	RcNumber             string `json:"rc_number" validate:"omitempty,max=100"`
	RcDocURL             string `json:"rc_doc_url" validate:"omitempty,max=255"`
	VehicleNumber        string `json:"vehicle_number" validate:"omitempty,max=50"`
	VehicleDocURL        string `json:"vehicle_doc_url" validate:"omitempty,max=255"`
	InsuranceNumber      string `json:"insurance_number" validate:"omitempty,max=100"`
	InsuranceDocURL      string `json:"insurance_doc_url" validate:"omitempty,max=255"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required" validate:"required,email"`
	Password string `json:"password" binding:"required" validate:"required"`
}

type LoginResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	User         UserResponse `json:"user"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required" validate:"required"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required" validate:"required,email"`
}

type ResetPasswordRequest struct {
	Token    string `json:"token" binding:"required" validate:"required"`
	Password string `json:"password" binding:"required" validate:"required,min=10,password_strength"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required" validate:"required"`
	NewPassword string `json:"new_password" binding:"required" validate:"required,min=10,password_strength"`
}

type VerifyEmailRequest struct {
	Token string `json:"token" binding:"required" validate:"required"`
}

// User DTOs
type CreateUserRequest struct {
	Email     string   `json:"email" binding:"required" validate:"required,email"`
	Phone     string   `json:"phone" validate:"omitempty,max=20"`
	Password  string   `json:"password" binding:"required" validate:"required,min=10,password_strength"`
	FirstName string   `json:"first_name" binding:"required" validate:"required"`
	LastName  string   `json:"last_name" binding:"required" validate:"required"`
	Roles     []string `json:"roles" binding:"required" validate:"required,min=1"`
	ZoneIDs   []string `json:"zone_ids" validate:"omitempty"`
	State     string   `json:"state" validate:"omitempty,max=100"`
	District  string   `json:"district" validate:"omitempty,max=100"`
	City      string   `json:"city" validate:"omitempty,max=100"`
	PinCode   string   `json:"pincode" validate:"omitempty,max=20"`
	Address   string   `json:"address" validate:"omitempty"`
}

type UpdateUserRequest struct {
	FirstName            string     `json:"first_name" validate:"omitempty,max=100"`
	LastName             string     `json:"last_name" validate:"omitempty,max=100"`
	Phone                string     `json:"phone" validate:"omitempty,max=20"`
	IsActive             *bool      `json:"is_active" validate:"omitempty"`
	IsVerified           *bool      `json:"is_verified" validate:"omitempty"`
	IsOnboarded          *bool      `json:"is_onboarded" validate:"omitempty"`
	Roles                []string   `json:"roles" validate:"omitempty,min=1"`
	ZoneIDs              []string   `json:"zone_ids" validate:"omitempty"`
	State                string     `json:"state" validate:"omitempty,max=100"`
	District             string     `json:"district" validate:"omitempty,max=100"`
	City                 string     `json:"city" validate:"omitempty,max=100"`
	PinCode              string     `json:"pincode" validate:"omitempty,max=20"`
	Address              string     `json:"address" validate:"omitempty"`
	KycType              string     `json:"kyc_type" validate:"omitempty,max=50"`
	KycNumber            string     `json:"kyc_number" validate:"omitempty,max=100"`
	PayoutType           string     `json:"payout_type" validate:"omitempty,max=50"`
	PayoutAddress        string     `json:"payout_address" validate:"omitempty,max=255"`
	CurrentLatitude      *float64   `json:"current_latitude" validate:"omitempty"`
	CurrentLongitude     *float64   `json:"current_longitude" validate:"omitempty"`
	LicenseExpiry        *time.Time `json:"license_expiry" validate:"omitempty"`
	InsuranceExpiry      *time.Time `json:"insurance_expiry" validate:"omitempty"`
	DrivingLicenseNumber string     `json:"driving_license_number" validate:"omitempty,max=100"`
	DrivingLicenseDocURL string     `json:"driving_license_doc_url" validate:"omitempty,max=255"`
	RcNumber             string     `json:"rc_number" validate:"omitempty,max=100"`
	RcDocURL             string     `json:"rc_doc_url" validate:"omitempty,max=255"`
	VehicleNumber        string     `json:"vehicle_number" validate:"omitempty,max=50"`
	VehicleDocURL        string     `json:"vehicle_doc_url" validate:"omitempty,max=255"`
	InsuranceNumber      string     `json:"insurance_number" validate:"omitempty,max=100"`
	InsuranceDocURL      string     `json:"insurance_doc_url" validate:"omitempty,max=255"`
}

type UpdateProfileRequest = UpdateUserRequest

type UserResponse struct {
	ID                   uuid.UUID `json:"id"`
	Email                string    `json:"email"`
	Phone                string    `json:"phone,omitempty"`
	FirstName            string    `json:"first_name"`
	LastName             string    `json:"last_name"`
	Roles                []string  `json:"roles"`
	Permissions          []string  `json:"permissions"`
	ZoneIDs              []string  `json:"zone_ids,omitempty"`
	State                string    `json:"state,omitempty"`
	District             string    `json:"district,omitempty"`
	City                 string    `json:"city,omitempty"`
	PinCode              string    `json:"pincode,omitempty"`
	Address              string    `json:"address,omitempty"`
	IsVerified           bool      `json:"is_verified"`
	IsActive             bool      `json:"is_active"`
	IsOnboarded          bool      `json:"is_onboarded"`
	KycType              string    `json:"kyc_type,omitempty"`
	KycNumber            string    `json:"kyc_number,omitempty"`
	PayoutType           string    `json:"payout_type,omitempty"`
	PayoutAddress        string    `json:"payout_address,omitempty"`
	CurrentLatitude      *float64  `json:"current_latitude,omitempty"`
	CurrentLongitude     *float64  `json:"current_longitude,omitempty"`
	DrivingLicenseNumber string    `json:"driving_license_number,omitempty"`
	DrivingLicenseDocURL string    `json:"driving_license_doc_url,omitempty"`
	RcNumber             string    `json:"rc_number,omitempty"`
	RcDocURL             string    `json:"rc_doc_url,omitempty"`
	VehicleNumber        string    `json:"vehicle_number,omitempty"`
	VehicleDocURL        string    `json:"vehicle_doc_url,omitempty"`
	InsuranceNumber      string    `json:"insurance_number,omitempty"`
	InsuranceDocURL      string    `json:"insurance_doc_url,omitempty"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// Role DTOs
type CreateRoleRequest struct {
	Name        string   `json:"name" binding:"required" validate:"required,max=50"`
	Description string   `json:"description" validate:"omitempty,max=255"`
	Permissions []string `json:"permissions" validate:"omitempty"`
}

type UpdateRoleRequest struct {
	Name        string   `json:"name" validate:"omitempty,max=50"`
	Description string   `json:"description" validate:"omitempty,max=255"`
	Permissions []string `json:"permissions" validate:"omitempty"`
}

type RoleResponse struct {
	ID          uuid.UUID            `json:"id"`
	Name        string               `json:"name"`
	Description string               `json:"description"`
	Permissions []PermissionResponse `json:"permissions,omitempty"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
}

// Permission DTOs
type CreatePermissionRequest struct {
	Name        string `json:"name" binding:"required" validate:"required,max=50"`
	Description string `json:"description" validate:"omitempty,max=255"`
}

type PermissionResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
}

// Audit Log DTOs
type AuditLogResponse struct {
	ID        uuid.UUID  `json:"id"`
	UserID    *uuid.UUID `json:"user_id,omitempty"`
	Action    string     `json:"action"`
	Endpoint  string     `json:"endpoint"`
	IPAddress string     `json:"ip_address"`
	UserAgent string     `json:"user_agent"`
	Details   string     `json:"details,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// Pickup Request DTOs
type CreatePickupRequest struct {
	EstimatedVolume float64   `json:"estimated_volume" binding:"required"`
	OilType         string    `json:"oil_type" binding:"required"`
	ScheduledSlot   time.Time `json:"scheduled_slot" binding:"required"`
	Latitude        float64   `json:"latitude" binding:"required"`
	Longitude       float64   `json:"longitude" binding:"required"`
}

type AssignPickupRequest struct {
	CollectorID uuid.UUID `json:"collector_id" binding:"required"`
}

type UpdatePickupStatusRequest struct {
	Status        string   `json:"status" binding:"required"` // COLLECTED, COMPLETED, DISPUTED, etc.
	ActualVolume  *float64 `json:"actual_volume"`
	FFA           *float64 `json:"ffa"`
	Moisture      *float64 `json:"moisture"`
	PhotoScaleURL *string  `json:"photo_scale_url"`
	PhotoOilURL   *string  `json:"photo_oil_url"`
	Latitude      *float64 `json:"latitude"`
	Longitude     *float64 `json:"longitude"`
}

type PickupRequestResponse struct {
	ID              uuid.UUID     `json:"id"`
	DonorID         uuid.UUID     `json:"donor_id"`
	Donor           *UserResponse `json:"donor,omitempty"`
	CollectorID     *uuid.UUID    `json:"collector_id,omitempty"`
	Collector       *UserResponse `json:"collector,omitempty"`
	EstimatedVolume float64       `json:"estimated_volume"`
	ActualVolume    *float64      `json:"actual_volume,omitempty"`
	OilType         string        `json:"oil_type"`
	FFA             *float64      `json:"ffa,omitempty"`
	Moisture        *float64      `json:"moisture,omitempty"`
	Grade           *string       `json:"grade,omitempty"`
	PayoutAmount    *float64      `json:"payout_amount,omitempty"`
	Status          string        `json:"status"`
	Discharged      bool          `json:"discharged"`
	ScheduledSlot   time.Time     `json:"scheduled_slot"`
	Latitude        float64       `json:"latitude"`
	Longitude       float64       `json:"longitude"`
	PhotoScaleURL   *string       `json:"photo_scale_url,omitempty"`
	PhotoOilURL     *string       `json:"photo_oil_url,omitempty"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

// Tank DTOs
type CreateTankRequest struct {
	WarehouseID uuid.UUID `json:"warehouse_id" binding:"required"`
	Name        string    `json:"name" binding:"required"`
	Grade       string    `json:"grade" binding:"required"`
	Capacity    float64   `json:"capacity" binding:"required"`
}

type UpdateTankVolumeRequest struct {
	Volume      float64 `json:"volume" binding:"required"`
	Temperature float64 `json:"temperature"`
}

type TankResponse struct {
	ID            uuid.UUID  `json:"id"`
	WarehouseID   uuid.UUID  `json:"warehouse_id"`
	Name          string     `json:"name"`
	Grade         string     `json:"grade"`
	Capacity      float64    `json:"capacity"`
	CurrentVolume float64    `json:"current_volume"`
	Temperature   float64    `json:"temperature"`
	LastCleanedAt *time.Time `json:"last_cleaned_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// Auction Lot DTOs
type CreateAuctionLotRequest struct {
	WarehouseID uuid.UUID `json:"warehouse_id" binding:"required"`
	BatchNumber string    `json:"batch_number" binding:"required"`
	Grade       string    `json:"grade" binding:"required"`
	TotalVolume float64   `json:"total_volume" binding:"required"`
	FloorPrice  float64   `json:"floor_price" binding:"required"`
	ClosesAt    time.Time `json:"closes_at" binding:"required"`
}

type UpdateAuctionStatusRequest struct {
	Status string `json:"status" binding:"required"` // ACTIVE, SOLD, CLOSED, etc.
}

type CreateBidRequest struct {
	PricePerL float64 `json:"price_per_l" binding:"required"`
}

type BidResponse struct {
	ID          uuid.UUID     `json:"id"`
	LotID       uuid.UUID     `json:"lot_id"`
	RecyclerID  uuid.UUID     `json:"recycler_id"`
	Recycler    *UserResponse `json:"recycler,omitempty"`
	PricePerL   float64       `json:"price_per_l"`
	TotalAmount float64       `json:"total_amount"`
	CreatedAt   time.Time     `json:"created_at"`
}

type AuctionLotResponse struct {
	ID          uuid.UUID     `json:"id"`
	WarehouseID uuid.UUID     `json:"warehouse_id"`
	BatchNumber string        `json:"batch_number"`
	Grade       string        `json:"grade"`
	TotalVolume float64       `json:"total_volume"`
	FloorPrice  float64       `json:"floor_price"`
	Status      string        `json:"status"`
	ClosesAt    time.Time     `json:"closes_at"`
	Bids        []BidResponse `json:"bids,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

type PricingConfigDTO struct {
	Grade     string  `json:"grade" binding:"required"`
	PricePerL float64 `json:"price_per_l" binding:"required"`
}
