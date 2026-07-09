package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID                  uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Email               string         `json:"email" gorm:"type:varchar(255);unique;not null"`
	Phone               string         `json:"phone" gorm:"type:varchar(20);unique"`
	PasswordHash        string         `json:"-" gorm:"type:varchar(255);not null"`
	FirstName           string         `json:"first_name" gorm:"type:varchar(100);not null"`
	LastName            string         `json:"last_name" gorm:"type:varchar(100);not null"`
	IsVerified          bool           `json:"is_verified" gorm:"type:boolean;default:false;not null"`
	IsActive            bool           `json:"is_active" gorm:"type:boolean;default:true;not null"`
	IsOnboarded         bool           `json:"is_onboarded" gorm:"type:boolean;default:false;not null"`
	KycType             string         `json:"kyc_type" gorm:"type:varchar(50)"`
	KycNumber           string         `json:"kyc_number" gorm:"type:varchar(100)"`
	PayoutType          string         `json:"payout_type" gorm:"type:varchar(50)"`
	PayoutAddress       string         `json:"payout_address" gorm:"type:varchar(255)"`
	DrivingLicenseNumber string         `json:"driving_license_number" gorm:"type:varchar(100)"`
	DrivingLicenseDocURL string         `json:"driving_license_doc_url" gorm:"type:varchar(255)"`
	RcNumber             string         `json:"rc_number" gorm:"type:varchar(100)"`
	RcDocURL             string         `json:"rc_doc_url" gorm:"type:varchar(255)"`
	VehicleNumber        string         `json:"vehicle_number" gorm:"type:varchar(50)"`
	VehicleDocURL        string         `json:"vehicle_doc_url" gorm:"type:varchar(255)"`
	InsuranceNumber      string         `json:"insurance_number" gorm:"type:varchar(100)"`
	InsuranceDocURL      string         `json:"insurance_doc_url" gorm:"type:varchar(255)"`
	LoginAttempts       int            `json:"login_attempts" gorm:"type:integer;default:0;not null"`
	LockedUntil         *time.Time     `json:"locked_until" gorm:"type:timestamp with time zone"`
	VerificationToken   *string        `json:"-" gorm:"type:varchar(255)"`
	ResetPasswordToken  *string        `json:"-" gorm:"type:varchar(255)"`
	ResetPasswordExpiry *time.Time     `json:"-" gorm:"type:timestamp with time zone"`
	LicenseExpiry       *time.Time     `json:"license_expiry,omitempty" gorm:"type:timestamp with time zone"`
	InsuranceExpiry     *time.Time     `json:"insurance_expiry,omitempty" gorm:"type:timestamp with time zone"`
	State               string         `json:"state" gorm:"type:varchar(100)"`
	District            string         `json:"district" gorm:"type:varchar(100)"`
	City                string         `json:"city" gorm:"type:varchar(100)"`
	PinCode             string         `json:"pincode" gorm:"type:varchar(20)"`
	Address             string         `json:"address" gorm:"type:text"`
	CurrentLatitude     *float64       `json:"current_latitude,omitempty" gorm:"type:numeric(10,8)"`
	CurrentLongitude    *float64       `json:"current_longitude,omitempty" gorm:"type:numeric(11,8)"`
	CreatedAt           time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt           time.Time      `json:"updated_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt           gorm.DeletedAt `json:"-" gorm:"index"`
	Roles               []Role         `json:"roles,omitempty" gorm:"many2many:user_roles;"`
	Zones               []ZoneConfig   `json:"zones,omitempty" gorm:"many2many:user_zones;"`
}

type Role struct {
	ID          uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Name        string         `json:"name" gorm:"type:varchar(50);unique;not null"`
	Description string         `json:"description" gorm:"type:varchar(255)"`
	CreatedAt   time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt   time.Time      `json:"updated_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	Permissions []Permission   `json:"permissions,omitempty" gorm:"many2many:role_permissions;"`
}

type Permission struct {
	ID          uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Name        string         `json:"name" gorm:"type:varchar(50);unique;not null"`
	Description string         `json:"description" gorm:"type:varchar(255)"`
	CreatedAt   time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt   time.Time      `json:"updated_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type RefreshToken struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	UserID    uuid.UUID `json:"user_id" gorm:"type:uuid;not null"`
	Token     string    `json:"token" gorm:"type:varchar(512);uniqueIndex;not null"`
	ExpiresAt time.Time `json:"expires_at" gorm:"type:timestamp with time zone;not null"`
	Revoked   bool      `json:"revoked" gorm:"type:boolean;default:false;not null"`
	CreatedAt time.Time `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
}

type AuditLog struct {
	ID        uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	UserID    *uuid.UUID `json:"user_id" gorm:"type:uuid"`
	Action    string     `json:"action" gorm:"type:varchar(100);not null"`
	Endpoint  string     `json:"endpoint" gorm:"type:varchar(255);not null"`
	IPAddress string     `json:"ip_address" gorm:"type:varchar(45);not null"`
	UserAgent string     `json:"user_agent" gorm:"type:varchar(255);not null"`
	Details   string     `json:"details" gorm:"type:jsonb"`
	CreatedAt time.Time  `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
}

type PickupRequest struct {
	ID              uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	DonorID         uuid.UUID      `json:"donor_id" gorm:"type:uuid;not null"`
	Donor           User           `json:"donor,omitempty" gorm:"foreignKey:DonorID"`
	CollectorID     *uuid.UUID     `json:"collector_id" gorm:"type:uuid"`
	Collector       *User          `json:"collector,omitempty" gorm:"foreignKey:CollectorID"`
	EstimatedVolume float64        `json:"estimated_volume" gorm:"type:numeric(10,2);not null"`
	ActualVolume    *float64       `json:"actual_volume" gorm:"type:numeric(10,2)"`
	OilType         string         `json:"oil_type" gorm:"type:varchar(50);not null"`
	FFA             *float64       `json:"ffa" gorm:"type:numeric(5,2)"`
	Moisture        *float64       `json:"moisture" gorm:"type:numeric(5,2)"`
	Grade           *string        `json:"grade" gorm:"type:varchar(10)"`
	PayoutAmount    *float64       `json:"payout_amount" gorm:"type:numeric(10,2)"`
	Status          string         `json:"status" gorm:"type:varchar(50);not null;default:'PENDING'"`
	Discharged      bool           `json:"discharged" gorm:"default:false;not null"`
	ScheduledSlot   time.Time      `json:"scheduled_slot" gorm:"type:timestamp with time zone;not null"`
	Latitude        float64        `json:"latitude" gorm:"type:numeric(10,8);not null"`
	Longitude       float64        `json:"longitude" gorm:"type:numeric(11,8);not null"`
	ZoneID          *uuid.UUID     `json:"zone_id" gorm:"type:uuid"`
	PhotoScaleURL   *string        `json:"photo_scale_url" gorm:"type:varchar(512)"`
	PhotoOilURL     *string        `json:"photo_oil_url" gorm:"type:varchar(512)"`
	CreatedAt       time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt       time.Time      `json:"updated_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
}

type CollectorLocation struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	CollectorID uuid.UUID `json:"collector_id" gorm:"type:uuid;not null;index"`
	PickupID    uuid.UUID `json:"pickup_id" gorm:"type:uuid;not null;index"`
	Latitude    float64   `json:"latitude" gorm:"type:numeric(10,8);not null"`
	Longitude   float64   `json:"longitude" gorm:"type:numeric(11,8);not null"`
	CreatedAt   time.Time `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
}

type Tank struct {
	ID            uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	WarehouseID   uuid.UUID      `json:"warehouse_id" gorm:"type:uuid;not null"`
	Name          string         `json:"name" gorm:"type:varchar(50);not null"`
	Grade         string         `json:"grade" gorm:"type:varchar(10);not null"`
	Capacity      float64        `json:"capacity" gorm:"type:numeric(10,2);not null"`
	CurrentVolume float64        `json:"current_volume" gorm:"type:numeric(10,2);not null;default:0.00"`
	Temperature   float64        `json:"temperature" gorm:"type:numeric(5,2);not null;default:0.00"`
	LastCleanedAt *time.Time     `json:"last_cleaned_at" gorm:"type:timestamp with time zone"`
	CreatedAt     time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt     time.Time      `json:"updated_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
	Warehouse     Warehouse      `json:"warehouse,omitempty" gorm:"foreignKey:WarehouseID"`
}

type Warehouse struct {
	ID        uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Name      string         `json:"name" gorm:"type:varchar(100);not null"`
	Address   string         `json:"address" gorm:"type:text"`
	City      string         `json:"city" gorm:"type:varchar(100)"`
	State     string         `json:"state" gorm:"type:varchar(100)"`
	PinCode   string         `json:"pincode" gorm:"type:varchar(20)"`
	Latitude  float64        `json:"latitude" gorm:"type:numeric(10,8)"`
	Longitude float64        `json:"longitude" gorm:"type:numeric(11,8)"`
	IsActive  bool           `json:"is_active" gorm:"default:true;not null"`
	CreatedAt time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	Tanks     []Tank         `json:"tanks,omitempty" gorm:"foreignKey:WarehouseID"`
}

type AuctionLot struct {
	ID          uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	WarehouseID uuid.UUID      `json:"warehouse_id" gorm:"type:uuid;not null"`
	BatchNumber string         `json:"batch_number" gorm:"type:varchar(100);uniqueIndex;not null"`
	Grade       string         `json:"grade" gorm:"type:varchar(10);not null"`
	TotalVolume float64        `json:"total_volume" gorm:"type:numeric(10,2);not null"`
	FloorPrice  float64        `json:"floor_price" gorm:"type:numeric(10,2);not null"`
	Status      string         `json:"status" gorm:"type:varchar(50);not null;default:'DRAFT'"`
	ClosesAt    time.Time      `json:"closes_at" gorm:"type:timestamp with time zone;not null"`
	Bids        []Bid          `json:"bids,omitempty" gorm:"foreignKey:LotID"`
	CreatedAt   time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt   time.Time      `json:"updated_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type Bid struct {
	ID          uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	LotID       uuid.UUID      `json:"lot_id" gorm:"type:uuid;not null"`
	RecyclerID  uuid.UUID      `json:"recycler_id" gorm:"type:uuid;not null"`
	Recycler    User           `json:"recycler,omitempty" gorm:"foreignKey:RecyclerID"`
	PricePerL   float64        `json:"price_per_l" gorm:"type:numeric(10,2);not null"`
	TotalAmount float64        `json:"total_amount" gorm:"type:numeric(10,2);not null"`
	CreatedAt   time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type Dispute struct {
	ID               uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	PickupRequestID  uuid.UUID      `json:"pickup_request_id" gorm:"type:uuid;not null"`
	PickupRequest    *PickupRequest `json:"pickup_request,omitempty" gorm:"foreignKey:PickupRequestID"`
	Type             string         `json:"type" gorm:"type:varchar(100);not null"` // "Volume Discrepancy", "Quality", etc.
	DonorID          uuid.UUID      `json:"donor_id" gorm:"type:uuid;not null"`
	Donor            User           `json:"donor,omitempty" gorm:"foreignKey:DonorID"`
	CollectorID      uuid.UUID      `json:"collector_id" gorm:"type:uuid;not null"`
	Collector        User           `json:"collector,omitempty" gorm:"foreignKey:CollectorID"`
	ExpectedVolume   float64        `json:"expected_volume" gorm:"type:numeric(10,2);not null"`
	ActualVolume     float64        `json:"actual_volume" gorm:"type:numeric(10,2);not null"`
	Discrepancy      float64        `json:"discrepancy" gorm:"type:numeric(10,2);not null"`
	Status           string         `json:"status" gorm:"type:varchar(50);not null;default:'OPEN'"`     // "OPEN", "RESOLVED", "ESCALATED"
	Severity         string         `json:"severity" gorm:"type:varchar(50);not null;default:'MEDIUM'"` // "LOW", "MEDIUM", "HIGH"
	ZoneID           *uuid.UUID     `json:"zone_id" gorm:"type:uuid"`
	ResolutionNote   string         `json:"resolution_note" gorm:"type:text"`
	ResolutionAction string         `json:"resolution_action" gorm:"type:varchar(100)"` // "adjusted_payout", "reversed_payout", "warned_collector", "suspended_collector", "dismissed", "escalated"
	CreatedAt        time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt        time.Time      `json:"updated_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index"`
}

type ZoneConfig struct {
	ID             uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Name           string         `json:"name" gorm:"type:varchar(100);not null;uniqueIndex"`
	State          string         `json:"state" gorm:"type:varchar(100);not null;default:''"`
	District       string         `json:"district" gorm:"type:varchar(100);not null;default:''"`
	Cities         string         `json:"cities" gorm:"type:jsonb"`          // JSON array of strings
	PinCodes       string         `json:"pincodes" gorm:"type:jsonb"`        // JSON array of strings
	BoundaryCoords string         `json:"boundary_coords" gorm:"type:jsonb"` // JSON coordinates for polygon
	OperatingHours string         `json:"operating_hours" gorm:"type:varchar(100);default:'09:00 - 18:00'"`
	MinVolume      float64        `json:"min_volume" gorm:"type:numeric(10,2);default:10.00"`
	SLATarget      int            `json:"sla_target" gorm:"type:integer;default:90"`
	WarehouseID    *uuid.UUID     `json:"warehouse_id" gorm:"type:uuid"`
	CreatedAt      time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt      time.Time      `json:"updated_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`
}

type CollectorShift struct {
	ID               uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	CollectorID      uuid.UUID      `json:"collector_id" gorm:"type:uuid;not null"`
	StartedAt        time.Time      `json:"started_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	EndedAt          *time.Time     `json:"ended_at" gorm:"type:timestamp with time zone"`
	ScaleCalibrated  bool           `json:"scale_calibrated" gorm:"type:boolean;not null;default:false"`
	TestStripsQty    int            `json:"test_strips_qty" gorm:"type:integer;not null;default:0"`
	ContainersLoaded bool           `json:"containers_loaded" gorm:"type:boolean;not null;default:false"`
	SafetyGearOK     bool           `json:"safety_gear_ok" gorm:"type:boolean;not null;default:false"`
	FuelOK           bool           `json:"fuel_ok" gorm:"type:boolean;not null;default:false"`
	BatteryOK        bool           `json:"battery_ok" gorm:"type:boolean;not null;default:false"`
	CreatedAt        time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index"`
}

type CollectorIssue struct {
	ID              uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	PickupRequestID uuid.UUID      `json:"pickup_request_id" gorm:"type:uuid;not null"`
	CollectorID     uuid.UUID      `json:"collector_id" gorm:"type:uuid;not null"`
	Category        string         `json:"category" gorm:"type:varchar(100);not null"`
	Description     string         `json:"description" gorm:"type:text"`
	PhotoURL        string         `json:"photo_url" gorm:"type:varchar(512)"`
	Latitude        float64        `json:"latitude" gorm:"type:numeric(10,8)"`
	Longitude       float64        `json:"longitude" gorm:"type:numeric(11,8)"`
	CreatedAt       time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
}

type InboundDelivery struct {
	ID              uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	PickupRequestID uuid.UUID      `json:"pickup_request_id" gorm:"type:uuid;not null;index"`
	CollectorID     uuid.UUID      `json:"collector_id" gorm:"type:uuid;not null"`
	WarehouseID     uuid.UUID      `json:"warehouse_id" gorm:"type:uuid;not null"`
	ExpectedVolume  float64        `json:"expected_volume" gorm:"type:numeric(10,2);not null"`
	ScaleReading    float64        `json:"scale_reading" gorm:"type:numeric(10,2);not null"`
	DiscrepancyPct  float64        `json:"discrepancy_pct" gorm:"type:numeric(5,2);not null"`
	IsFlagged       bool           `json:"is_flagged" gorm:"type:boolean;default:false;not null"`
	ScalePhotoURL   string         `json:"scale_photo_url" gorm:"type:varchar(512)"`
	IsQASpotChecked bool           `json:"is_qa_spot_checked" gorm:"type:boolean;default:false;not null"`
	FFA             *float64       `json:"ffa" gorm:"type:numeric(5,2)"`
	Moisture        *float64       `json:"moisture" gorm:"type:numeric(5,2)"`
	Grade           string         `json:"grade" gorm:"type:varchar(10)"`
	Status          string         `json:"status" gorm:"type:varchar(50);not null;default:'ACCEPTED'"` // ACCEPTED, FLAGGED, REJECTED
	TankID          *uuid.UUID     `json:"tank_id" gorm:"type:uuid"`
	CreatedAt       time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
}

type RejectionLog struct {
	ID               uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	InboundID        uuid.UUID      `json:"inbound_id" gorm:"type:uuid;not null"`
	CollectorID      uuid.UUID      `json:"collector_id" gorm:"type:uuid;not null"`
	FFA              float64        `json:"ffa" gorm:"type:numeric(5,2);not null;default:0.0"`
	Moisture         float64        `json:"moisture" gorm:"type:numeric(5,2);not null;default:0.0"`
	Contaminants     string         `json:"contaminants" gorm:"type:text"`
	PhotoEvidenceURL string         `json:"photo_evidence_url" gorm:"type:varchar(512)"`
	Disposition      string         `json:"disposition" gorm:"type:varchar(50);not null"` // RETURN_TO_COLLECTOR, QUARANTINE_TANK, WASTE_DISPOSAL
	CreatedAt        time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index"`
}

type OutboundManifest struct {
	ID                 uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	ManifestNumber     string         `json:"manifest_number" gorm:"type:varchar(100);uniqueIndex;not null"`
	SourceWarehouseID  uuid.UUID      `json:"source_warehouse_id" gorm:"type:uuid;not null"`
	DestinationCompany string         `json:"destination_company" gorm:"type:varchar(255);not null"`
	DestinationAddress string         `json:"destination_address" gorm:"type:text;not null"`
	Grade              string         `json:"grade" gorm:"type:varchar(10);not null"`
	VolumeLiters       float64        `json:"volume_liters" gorm:"type:numeric(10,2);not null"`
	WeightKg           float64        `json:"weight_kg" gorm:"type:numeric(10,2);not null"`
	VehicleNumber      string         `json:"vehicle_number" gorm:"type:varchar(50);not null"`
	DriverName         string         `json:"driver_name" gorm:"type:varchar(100);not null"`
	DriverLicense      string         `json:"driver_license" gorm:"type:varchar(100);not null"`
	SealNumber         string         `json:"seal_number" gorm:"type:varchar(100);not null"`
	DigitalSignature   string         `json:"digital_signature" gorm:"type:text;not null"`
	CreatedAt          time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt          gorm.DeletedAt `json:"-" gorm:"index"`
}

type StockReconciliation struct {
	ID             uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	WarehouseID    uuid.UUID      `json:"warehouse_id" gorm:"type:uuid;not null"`
	TankID         uuid.UUID      `json:"tank_id" gorm:"type:uuid;not null"`
	SystemVolume   float64        `json:"system_volume" gorm:"type:numeric(10,2);not null"`
	PhysicalVolume float64        `json:"physical_volume" gorm:"type:numeric(10,2);not null"`
	VarianceLiters float64        `json:"variance_liters" gorm:"type:numeric(10,2);not null"`
	VariancePct    float64        `json:"variance_pct" gorm:"type:numeric(5,2);not null"`
	Status         string         `json:"status" gorm:"type:varchar(50);not null"` // WITHIN_TOLERANCE, DISCREPANCY_FLAGGED
	OperatorID     uuid.UUID      `json:"operator_id" gorm:"type:uuid;not null"`
	CreatedAt      time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`
}

type EmergencyIncident struct {
	ID          uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	WarehouseID uuid.UUID      `json:"warehouse_id" gorm:"type:uuid;not null"`
	Type        string         `json:"type" gorm:"type:varchar(50);not null"` // FIRE, OIL_SPILL, INJURY
	Description string         `json:"description" gorm:"type:text"`
	ReporterID  uuid.UUID      `json:"reporter_id" gorm:"type:uuid;not null"`
	ActionTaken string         `json:"action_taken" gorm:"type:text"`
	CreatedAt   time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type InterWarehouseTransfer struct {
	ID            uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	SourceTankID  uuid.UUID      `json:"source_tank_id" gorm:"type:uuid;not null"`
	DestTankID    uuid.UUID      `json:"dest_tank_id" gorm:"type:uuid;not null"`
	VolumeLiters  float64        `json:"volume_liters" gorm:"type:numeric(10,2);not null"`
	VehicleNumber string         `json:"vehicle_number" gorm:"type:varchar(50);not null"`
	DriverName    string         `json:"driver_name" gorm:"type:varchar(100);not null"`
	Status        string         `json:"status" gorm:"type:varchar(50);not null;default:'PENDING'"` // PENDING, TRANSIT, COMPLETED
	CreatedAt     time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
}

type PricingConfig struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	Grade     string    `json:"grade" gorm:"type:varchar(10);uniqueIndex;not null"`
	PricePerL float64   `json:"price_per_l" gorm:"type:numeric(10,2);not null"`
	UpdatedAt time.Time `json:"updated_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
}

type PayoutTransaction struct {
	ID                   uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:uuid_generate_v4()"`
	DonorID              uuid.UUID      `json:"donor_id" gorm:"type:uuid;not null"`
	PickupRequestID      *uuid.UUID     `json:"pickup_request_id" gorm:"type:uuid"`
	Amount               float64        `json:"amount" gorm:"type:numeric(10,2);not null"`
	PaymentGateway       string         `json:"payment_gateway" gorm:"type:varchar(50);not null"`
	TransactionReference string         `json:"transaction_reference" gorm:"type:varchar(255);uniqueIndex;not null"`
	Status               string         `json:"status" gorm:"type:varchar(50);not null;default:'PENDING'"`
	CompletedAt          *time.Time     `json:"completed_at"`
	CreatedAt            time.Time      `json:"created_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt            time.Time      `json:"updated_at" gorm:"type:timestamp with time zone;not null;default:CURRENT_TIMESTAMP"`
	DeletedAt            gorm.DeletedAt `json:"-" gorm:"index"`
}
