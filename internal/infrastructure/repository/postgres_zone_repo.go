package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/internal/domain/repositories"
	"gorm.io/gorm"
)

func uuidPtr(id uuid.UUID) *uuid.UUID {
	return &id
}

func float64Ptr(v float64) *float64 {
	return &v
}

type postgresZoneRepository struct {
	db *gorm.DB
}

func NewPostgresZoneRepository(db *gorm.DB) repositories.ZoneRepository {
	return &postgresZoneRepository{db: db}
}

func (repo *postgresZoneRepository) EnsureSeedData(ctx context.Context) error {
	var pricingCount int64
	repo.db.WithContext(ctx).Model(&entities.PricingConfig{}).Count(&pricingCount)
	if pricingCount == 0 {
		prices := []entities.PricingConfig{
			{Grade: "GRADE_A", PricePerL: 65.0},
			{Grade: "GRADE_B", PricePerL: 55.0},
			{Grade: "GRADE_C", PricePerL: 40.0},
		}
		for _, p := range prices {
			repo.db.WithContext(ctx).Create(&p)
		}
	}

	var count int64
	// 1. Seed ZoneConfig
	repo.db.WithContext(ctx).Model(&entities.ZoneConfig{}).Count(&count)
	if count == 0 {
		zones := []entities.ZoneConfig{
			{
				ID:             uuid.MustParse("0a1eebc9-9c0b-4ef8-bb6d-6bb9bd380a01"),
				Name:           "Chennai South",
				State:          "Tamil Nadu",
				District:       "Chennai",
				Cities:         `["Adyar", "Velachery", "Thiruvanmiyur"]`,
				PinCodes:       `["600020", "600042", "600041"]`,
				BoundaryCoords: `[[12.97,80.22],[12.95,80.25],[12.92,80.21],[12.94,80.18]]`,
				OperatingHours: "08:00 - 18:00",
				MinVolume:      15.00,
				SLATarget:      92,
			},
			{
				ID:             uuid.MustParse("0a1eebc9-9c0b-4ef8-bb6d-6bb9bd380a02"),
				Name:           "Chennai Central",
				State:          "Tamil Nadu",
				District:       "Chennai",
				Cities:         `["Nungambakkam", "T. Nagar", "Egmore"]`,
				PinCodes:       `["600034", "600017", "600008"]`,
				BoundaryCoords: `[[13.08,80.27],[13.06,80.29],[13.04,80.25],[13.07,80.23]]`,
				OperatingHours: "09:00 - 19:00",
				MinVolume:      10.00,
				SLATarget:      90,
			},
		}
		for _, z := range zones {
			repo.db.WithContext(ctx).Create(&z)
		}
	} else {
		// Update existing configs if they lack state
		var chennaiSouth entities.ZoneConfig
		if err := repo.db.WithContext(ctx).First(&chennaiSouth, "id = ?", uuid.MustParse("0a1eebc9-9c0b-4ef8-bb6d-6bb9bd380a01")).Error; err == nil {
			if chennaiSouth.State == "" {
				chennaiSouth.State = "Tamil Nadu"
				chennaiSouth.District = "Chennai"
				chennaiSouth.Cities = `["Adyar", "Velachery", "Thiruvanmiyur"]`
				chennaiSouth.PinCodes = `["600020", "600042", "600041"]`
				repo.db.WithContext(ctx).Save(&chennaiSouth)
			}
		}
		var chennaiCentral entities.ZoneConfig
		if err := repo.db.WithContext(ctx).First(&chennaiCentral, "id = ?", uuid.MustParse("0a1eebc9-9c0b-4ef8-bb6d-6bb9bd380a02")).Error; err == nil {
			if chennaiCentral.State == "" {
				chennaiCentral.State = "Tamil Nadu"
				chennaiCentral.District = "Chennai"
				chennaiCentral.Cities = `["Nungambakkam", "T. Nagar", "Egmore"]`
				chennaiCentral.PinCodes = `["600034", "600017", "600008"]`
				repo.db.WithContext(ctx).Save(&chennaiCentral)
			}
		}
	}

	// 2. Find Roles for user seeding
	var collectorRole entities.Role
	repo.db.WithContext(ctx).Where("name = ?", "COLLECTOR").First(&collectorRole)

	var donorRole entities.Role
	repo.db.WithContext(ctx).Where("name = ?", "DONOR").First(&donorRole)

	// 3. Seed Collectors (users with COLLECTOR role)
	var collectorCount int64
	repo.db.WithContext(ctx).Model(&entities.User{}).
		Joins("JOIN user_roles ON user_roles.user_id = users.id").
		Joins("JOIN roles ON roles.id = user_roles.role_id AND roles.name = ?", "COLLECTOR").
		Count(&collectorCount)

	if collectorCount == 0 && collectorRole.ID != uuid.Nil {
		var chennaiSouth, chennaiCentral entities.ZoneConfig
		repo.db.WithContext(ctx).First(&chennaiSouth, "id = ?", uuid.MustParse("0a1eebc9-9c0b-4ef8-bb6d-6bb9bd380a01"))
		repo.db.WithContext(ctx).First(&chennaiCentral, "id = ?", uuid.MustParse("0a1eebc9-9c0b-4ef8-bb6d-6bb9bd380a02"))

		collectors := []entities.User{
			{
				ID:           uuid.MustParse("c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01"),
				Email:        "anhar@ecoloop.com",
				PasswordHash: "$2b$12$6lnDWFcDpKiH.yRSr.Kozez5vX5RgMP1uJbvF71hp/0eNi5c6fPFW", // SuperPassword@2026
				FirstName:    "Anhar",
				LastName:     "Khan",
				IsActive:     true,
				IsVerified:   true,
				IsOnboarded:  true,
				Roles:        []entities.Role{collectorRole},
				Zones:        []entities.ZoneConfig{chennaiSouth},
			},
			{
				ID:           uuid.MustParse("c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02"),
				Email:        "suresh@ecoloop.com",
				PasswordHash: "$2b$12$6lnDWFcDpKiH.yRSr.Kozez5vX5RgMP1uJbvF71hp/0eNi5c6fPFW", // SuperPassword@2026
				FirstName:    "Suresh",
				LastName:     "Kumar",
				IsActive:     true,
				IsVerified:   true,
				IsOnboarded:  true,
				Roles:        []entities.Role{collectorRole},
				Zones:        []entities.ZoneConfig{chennaiCentral},
			},
			{
				ID:           uuid.MustParse("c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a03"),
				Email:        "priya@ecoloop.com",
				PasswordHash: "$2b$12$6lnDWFcDpKiH.yRSr.Kozez5vX5RgMP1uJbvF71hp/0eNi5c6fPFW", // SuperPassword@2026
				FirstName:    "Priya",
				LastName:     "Manoj",
				IsActive:     true,
				IsVerified:   true,
				IsOnboarded:  true,
				Roles:        []entities.Role{collectorRole},
				Zones:        []entities.ZoneConfig{chennaiSouth},
			},
		}
		for _, c := range collectors {
			repo.db.WithContext(ctx).Create(&c)
		}
	} else {
		// Ensure zones are associated even if collectors are already created
		var chennaiSouth, chennaiCentral entities.ZoneConfig
		repo.db.WithContext(ctx).First(&chennaiSouth, "id = ?", uuid.MustParse("0a1eebc9-9c0b-4ef8-bb6d-6bb9bd380a01"))
		repo.db.WithContext(ctx).First(&chennaiCentral, "id = ?", uuid.MustParse("0a1eebc9-9c0b-4ef8-bb6d-6bb9bd380a02"))

		var anhar entities.User
		if err := repo.db.WithContext(ctx).Preload("Zones").First(&anhar, "id = ?", uuid.MustParse("c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01")).Error; err == nil {
			if len(anhar.Zones) == 0 && chennaiSouth.ID != uuid.Nil {
				repo.db.WithContext(ctx).Model(&anhar).Association("Zones").Append(&chennaiSouth)
			}
		}
		var suresh entities.User
		if err := repo.db.WithContext(ctx).Preload("Zones").First(&suresh, "id = ?", uuid.MustParse("c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02")).Error; err == nil {
			if len(suresh.Zones) == 0 && chennaiCentral.ID != uuid.Nil {
				repo.db.WithContext(ctx).Model(&suresh).Association("Zones").Append(&chennaiCentral)
			}
		}
		var priya entities.User
		if err := repo.db.WithContext(ctx).Preload("Zones").First(&priya, "id = ?", uuid.MustParse("c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a03")).Error; err == nil {
			if len(priya.Zones) == 0 && chennaiSouth.ID != uuid.Nil {
				repo.db.WithContext(ctx).Model(&priya).Association("Zones").Append(&chennaiSouth)
			}
		}
	}

	// 4. Seed Donors (users with DONOR role)
	var donorCount int64
	repo.db.WithContext(ctx).Model(&entities.User{}).
		Joins("JOIN user_roles ON user_roles.user_id = users.id").
		Joins("JOIN roles ON roles.id = user_roles.role_id AND roles.name = ?", "DONOR").
		Count(&donorCount)

	if donorCount == 0 && donorRole.ID != uuid.Nil {
		donors := []entities.User{
			{
				ID:           uuid.MustParse("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380b01"),
				Email:        "alex@ecoloop-donor.com",
				PasswordHash: "$2b$12$6lnDWFcDpKiH.yRSr.Kozez5vX5RgMP1uJbvF71hp/0eNi5c6fPFW", // SuperPassword@2026
				FirstName:    "Alex",
				LastName:     "Fernandez",
				IsActive:     true,
				IsVerified:   true,
				IsOnboarded:  true,
				Roles:        []entities.Role{donorRole},
			},
			{
				ID:           uuid.MustParse("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380b02"),
				Email:        "samantha@ecoloop-donor.com",
				PasswordHash: "$2b$12$6lnDWFcDpKiH.yRSr.Kozez5vX5RgMP1uJbvF71hp/0eNi5c6fPFW", // SuperPassword@2026
				FirstName:    "Samantha",
				LastName:     "Roy",
				IsActive:     true,
				IsVerified:   true,
				IsOnboarded:  true,
				Roles:        []entities.Role{donorRole},
			},
		}
		for _, d := range donors {
			repo.db.WithContext(ctx).Create(&d)
		}
	}

	// 5. Seed Pickup Requests
	var requestCount int64
	repo.db.WithContext(ctx).Model(&entities.PickupRequest{}).Count(&requestCount)
	chennaiSouthID := uuid.MustParse("0a1eebc9-9c0b-4ef8-bb6d-6bb9bd380a01")
	chennaiCentralID := uuid.MustParse("0a1eebc9-9c0b-4ef8-bb6d-6bb9bd380a02")

	if requestCount == 0 {
		requests := []entities.PickupRequest{
			{
				ID:              uuid.MustParse("f0eebc99-9c0b-4ef8-bb6d-6bb9bd380c01"),
				DonorID:         uuid.MustParse("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380b01"),
				CollectorID:     uuidPtr(uuid.MustParse("c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01")),
				EstimatedVolume: 45.00,
				ActualVolume:    float64Ptr(45.00),
				OilType:         "Yellow Grease",
				Status:          "COMPLETED",
				ScheduledSlot:   time.Now().Add(-2 * time.Hour),
				Latitude:        12.95,
				Longitude:       80.21,
				ZoneID:          &chennaiSouthID,
			},
			{
				ID:              uuid.MustParse("f0eebc99-9c0b-4ef8-bb6d-6bb9bd380c02"),
				DonorID:         uuid.MustParse("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380b02"),
				CollectorID:     uuidPtr(uuid.MustParse("c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02")),
				EstimatedVolume: 55.00,
				ActualVolume:    float64Ptr(44.20),
				OilType:         "Brown Grease",
				Status:          "DISPUTED",
				ScheduledSlot:   time.Now().Add(-4 * time.Hour),
				Latitude:        13.06,
				Longitude:       80.25,
				ZoneID:          &chennaiCentralID,
			},
			{
				ID:              uuid.MustParse("f0eebc99-9c0b-4ef8-bb6d-6bb9bd380c03"),
				DonorID:         uuid.MustParse("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380b01"),
				CollectorID:     nil,
				EstimatedVolume: 30.00,
				OilType:         "Yellow Grease",
				Status:          "PENDING",
				ScheduledSlot:   time.Now().Add(2 * time.Hour),
				Latitude:        12.93,
				Longitude:       80.19,
				ZoneID:          &chennaiSouthID,
			},
		}
		for _, r := range requests {
			repo.db.WithContext(ctx).Create(&r)
		}
	} else {
		// Update existing requests if ZoneID is nil
		repo.db.WithContext(ctx).Model(&entities.PickupRequest{}).
			Where("id = ? AND zone_id IS NULL", uuid.MustParse("f0eebc99-9c0b-4ef8-bb6d-6bb9bd380c01")).
			Update("zone_id", chennaiSouthID)
		repo.db.WithContext(ctx).Model(&entities.PickupRequest{}).
			Where("id = ? AND zone_id IS NULL", uuid.MustParse("f0eebc99-9c0b-4ef8-bb6d-6bb9bd380c02")).
			Update("zone_id", chennaiCentralID)
		repo.db.WithContext(ctx).Model(&entities.PickupRequest{}).
			Where("id = ? AND zone_id IS NULL", uuid.MustParse("f0eebc99-9c0b-4ef8-bb6d-6bb9bd380c03")).
			Update("zone_id", chennaiSouthID)
	}

	// 6. Seed Disputes
	var disputeCount int64
	repo.db.WithContext(ctx).Model(&entities.Dispute{}).Count(&disputeCount)
	if disputeCount == 0 {
		disputes := []entities.Dispute{
			{
				ID:              uuid.MustParse("e0eebc99-9c0b-4ef8-bb6d-6bb9bd380d01"),
				PickupRequestID: uuid.MustParse("f0eebc99-9c0b-4ef8-bb6d-6bb9bd380c02"),
				Type:            "Volume Discrepancy",
				DonorID:         uuid.MustParse("d0eebc99-9c0b-4ef8-bb6d-6bb9bd380b02"),
				CollectorID:     uuid.MustParse("c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02"),
				ExpectedVolume:  55.00,
				ActualVolume:    44.20,
				Discrepancy:     -10.80,
				Status:          "OPEN",
				Severity:        "HIGH",
				ZoneID:          &chennaiCentralID,
			},
		}
		for _, d := range disputes {
			repo.db.WithContext(ctx).Create(&d)
		}
	} else {
		// Update existing dispute if ZoneID is nil
		repo.db.WithContext(ctx).Model(&entities.Dispute{}).
			Where("id = ? AND zone_id IS NULL", uuid.MustParse("e0eebc99-9c0b-4ef8-bb6d-6bb9bd380d01")).
			Update("zone_id", chennaiCentralID)
	}

	// 7. Seed WAREHOUSE_ADMIN user
	var warehouseRole entities.Role
	repo.db.WithContext(ctx).Where("name = ?", "WAREHOUSE_ADMIN").First(&warehouseRole)
	if warehouseRole.ID != uuid.Nil {
		var warehouseAdminCount int64
		repo.db.WithContext(ctx).Model(&entities.User{}).
			Joins("JOIN user_roles ON user_roles.user_id = users.id").
			Joins("JOIN roles ON roles.id = user_roles.role_id AND roles.name = ?", "WAREHOUSE_ADMIN").
			Count(&warehouseAdminCount)
		if warehouseAdminCount == 0 {
			wAdmin := entities.User{
				ID:           uuid.MustParse("e0eebc99-9c0b-4ef8-bb6d-6bb9bd380b09"),
				Email:        "warehouse@ecoloop.com",
				PasswordHash: "$2b$12$6lnDWFcDpKiH.yRSr.Kozez5vX5RgMP1uJbvF71hp/0eNi5c6fPFW", // SuperPassword@2026
				FirstName:    "Priya",
				LastName:     "Manoj",
				IsActive:     true,
				IsVerified:   true,
				IsOnboarded:  true,
				Roles:        []entities.Role{warehouseRole},
			}
			repo.db.WithContext(ctx).Create(&wAdmin)
		}
	}

	// 8. Seed 6 Silo Tanks for Warehouse
	var tankCount int64
	repo.db.WithContext(ctx).Model(&entities.Tank{}).Count(&tankCount)
	if tankCount == 0 {
		tanks := []entities.Tank{
			{
				ID:            uuid.MustParse("70eebc99-9c0b-4ef8-bb6d-6bb9bd380f01"),
				WarehouseID:   uuid.MustParse("80eebc99-9c0b-4ef8-bb6d-6bb9bd380e01"),
				Name:          "Tank T-01",
				Grade:         "GRADE_A",
				Capacity:      30000.00,
				CurrentVolume: 24000.00,
				Temperature:   32.5,
			},
			{
				ID:            uuid.MustParse("70eebc99-9c0b-4ef8-bb6d-6bb9bd380f02"),
				WarehouseID:   uuid.MustParse("80eebc99-9c0b-4ef8-bb6d-6bb9bd380e01"),
				Name:          "Tank T-02",
				Grade:         "GRADE_B",
				Capacity:      15000.00,
				CurrentVolume: 12000.00,
				Temperature:   34.0,
			},
			{
				ID:            uuid.MustParse("70eebc99-9c0b-4ef8-bb6d-6bb9bd380f03"),
				WarehouseID:   uuid.MustParse("80eebc99-9c0b-4ef8-bb6d-6bb9bd380e01"),
				Name:          "Tank T-03",
				Grade:         "GRADE_C",
				Capacity:      10000.00,
				CurrentVolume: 5000.00,
				Temperature:   41.5,
			},
			{
				ID:            uuid.MustParse("70eebc99-9c0b-4ef8-bb6d-6bb9bd380f04"),
				WarehouseID:   uuid.MustParse("80eebc99-9c0b-4ef8-bb6d-6bb9bd380e01"),
				Name:          "Tank T-04",
				Grade:         "GRADE_A",
				Capacity:      10000.00,
				CurrentVolume: 0.00,
				Temperature:   25.0,
			},
			{
				ID:            uuid.MustParse("70eebc99-9c0b-4ef8-bb6d-6bb9bd380f05"),
				WarehouseID:   uuid.MustParse("80eebc99-9c0b-4ef8-bb6d-6bb9bd380e01"),
				Name:          "Tank T-05",
				Grade:         "GRADE_B",
				Capacity:      5000.00,
				CurrentVolume: 0.00,
				Temperature:   24.5,
			},
			{
				ID:            uuid.MustParse("70eebc99-9c0b-4ef8-bb6d-6bb9bd380f06"),
				WarehouseID:   uuid.MustParse("80eebc99-9c0b-4ef8-bb6d-6bb9bd380e01"),
				Name:          "Tank T-06",
				Grade:         "GRADE_C",
				Capacity:      5000.00,
				CurrentVolume: 0.00,
				Temperature:   26.0,
			},
		}
		for _, t := range tanks {
			repo.db.WithContext(ctx).Create(&t)
		}
	}
	return nil
}


func (repo *postgresZoneRepository) GetCollectorsByZones(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.User, error) {
	var users []entities.User
	query := repo.db.WithContext(ctx).Preload("Roles").Preload("Zones").
		Joins("JOIN user_roles ON user_roles.user_id = users.id").
		Joins("JOIN roles ON roles.id = user_roles.role_id AND roles.name = ?", "COLLECTOR")

	if jailed && len(zoneUUIDs) > 0 {
		query = query.Joins("JOIN user_zones ON user_zones.user_id = users.id").
			Where("user_zones.zone_config_id IN ?", zoneUUIDs)
	}

	err := query.Find(&users).Error
	return users, err
}

func (repo *postgresZoneRepository) GetDonorsByZones(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.User, error) {
	var users []entities.User
	query := repo.db.WithContext(ctx).Preload("Roles").Preload("Zones").
		Joins("JOIN user_roles ON user_roles.user_id = users.id").
		Joins("JOIN roles ON roles.id = user_roles.role_id AND roles.name = ?", "DONOR")

	if jailed && len(zoneUUIDs) > 0 {
		query = query.Joins("JOIN user_zones ON user_zones.user_id = users.id").
			Where("user_zones.zone_config_id IN ?", zoneUUIDs)
	}

	err := query.Find(&users).Error
	return users, err
}

func (repo *postgresZoneRepository) UpdateCollectorKYC(ctx context.Context, colID uuid.UUID, action string) error {
	var col entities.User
	if err := repo.db.WithContext(ctx).First(&col, "id = ?", colID).Error; err != nil {
		return err
	}
	if action == "approve" {
		col.IsOnboarded = true
	} else if action == "reject" {
		col.IsOnboarded = false
	}
	return repo.db.WithContext(ctx).Save(&col).Error
}

func (repo *postgresZoneRepository) SuspendCollector(ctx context.Context, colID uuid.UUID, suspend bool) error {
	return repo.db.WithContext(ctx).Model(&entities.User{}).Where("id = ?", colID).Update("is_active", !suspend).Error
}

func (repo *postgresZoneRepository) GetDisputesByZones(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.Dispute, error) {
	var list []entities.Dispute
	query := repo.db.WithContext(ctx).Preload("Donor").Preload("Collector").Preload("PickupRequest").Order("created_at desc")
	if jailed && len(zoneUUIDs) > 0 {
		query = query.Where("zone_id IN ?", zoneUUIDs)
	}
	err := query.Find(&list).Error
	return list, err
}

func (repo *postgresZoneRepository) GetDisputeByID(ctx context.Context, disputeID uuid.UUID, zoneUUIDs []uuid.UUID, jailed bool) (*entities.Dispute, error) {
	var d entities.Dispute
	query := repo.db.WithContext(ctx).Preload("Donor").Preload("Collector").Preload("PickupRequest").Where("id = ?", disputeID)
	if jailed && len(zoneUUIDs) > 0 {
		query = query.Where("zone_id IN ?", zoneUUIDs)
	}
	err := query.First(&d).Error
	return &d, err
}

func (repo *postgresZoneRepository) ResolveDisputeTransaction(ctx context.Context, disputeID uuid.UUID, action, resolutionNote string, correctedVol float64, zoneUUIDs []uuid.UUID, jailed bool) (*entities.Dispute, error) {
	var d entities.Dispute
	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		query := tx.Preload("PickupRequest").Where("id = ?", disputeID)
		if jailed && len(zoneUUIDs) > 0 {
			query = query.Where("zone_id IN ?", zoneUUIDs)
		}
		if err := query.First(&d).Error; err != nil {
			return err
		}

		if action == "approve" || action == "adjusted_payout" {
			d.Status = "RESOLVED"
			d.ResolutionAction = action
			if d.PickupRequest != nil {
				d.PickupRequest.ActualVolume = &correctedVol
				d.PickupRequest.Status = "COMPLETED"
				tx.Save(d.PickupRequest)
			}
		} else if action == "reject" || action == "dismissed" {
			d.Status = "RESOLVED"
			d.ResolutionAction = "dismissed"
		} else if action == "escalated" {
			d.Status = "ESCALATED"
			d.ResolutionAction = "escalated"
		} else {
			d.Status = "RESOLVED"
			d.ResolutionAction = action
		}
		
		d.ResolutionNote = resolutionNote
		return tx.Save(&d).Error
	})
	return &d, err
}

func (repo *postgresZoneRepository) GetZoneConfigs(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.ZoneConfig, error) {
	var zones []entities.ZoneConfig
	query := repo.db.WithContext(ctx)
	if jailed && len(zoneUUIDs) > 0 {
		query = query.Where("id IN ?", zoneUUIDs)
	}
	err := query.Find(&zones).Error
	return zones, err
}

func (repo *postgresZoneRepository) CreateZoneConfig(ctx context.Context, config *entities.ZoneConfig) error {
	return repo.db.WithContext(ctx).Create(config).Error
}

func (repo *postgresZoneRepository) UpdateZoneConfig(ctx context.Context, config *entities.ZoneConfig) error {
	return repo.db.WithContext(ctx).Save(config).Error
}

func (repo *postgresZoneRepository) DeleteZoneConfig(ctx context.Context, zoneID uuid.UUID) error {
	return repo.db.WithContext(ctx).Delete(&entities.ZoneConfig{}, "id = ?", zoneID).Error
}

func (repo *postgresZoneRepository) GetRequestsByZones(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.PickupRequest, error) {
	var reqs []entities.PickupRequest
	query := repo.db.WithContext(ctx).Preload("Donor").Preload("Collector").Order("scheduled_slot asc")
	if jailed && len(zoneUUIDs) > 0 {
		query = query.Where("zone_id IN ?", zoneUUIDs)
	}
	err := query.Find(&reqs).Error
	return reqs, err
}

func (repo *postgresZoneRepository) BulkApproveRequests(ctx context.Context, reqIDs []string, zoneUUIDs []uuid.UUID, jailed bool) error {
	return repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, reqID := range reqIDs {
			uid, err := uuid.Parse(reqID)
			if err != nil { continue }
			query := tx.Where("id = ?", uid)
			if jailed && len(zoneUUIDs) > 0 {
				query = query.Where("zone_id IN ?", zoneUUIDs)
			}
			var pr entities.PickupRequest
			if err := query.First(&pr).Error; err == nil {
				pr.Status = "COMPLETED"
				tx.Save(&pr)
			}
		}
		return nil
	})
}

func (repo *postgresZoneRepository) HandleRequestAction(ctx context.Context, reqID uuid.UUID, action string, collectorID *string, zoneUUIDs []uuid.UUID, jailed bool) (*entities.PickupRequest, error) {
	var pr entities.PickupRequest
	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		query := tx.Where("id = ?", reqID)
		if jailed && len(zoneUUIDs) > 0 {
			query = query.Where("zone_id IN ?", zoneUUIDs)
		}
		if err := query.First(&pr).Error; err != nil {
			return err
		}

		if action == "approve" {
			pr.Status = "COMPLETED"
		} else if action == "reject" {
			pr.Status = "REJECTED"
		} else if action == "reassign" && collectorID != nil {
			colUUID, err := uuid.Parse(*collectorID)
			if err != nil { return err }
			pr.CollectorID = &colUUID
			pr.Status = "ASSIGNED"
		}
		return tx.Save(&pr).Error
	})
	return &pr, err
}
