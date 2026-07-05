package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/pkg/response"
	"gorm.io/gorm"
)

type ZoneHandler struct {
	db *gorm.DB
}

func NewZoneHandler(db *gorm.DB) *ZoneHandler {
	handler := &ZoneHandler{db: db}
	if db != nil {
		handler.ensureSeedData()
	}
	return handler
}

// ensureSeedData seeds the database with realistic Zone Manager dashboard data if empty
func (h *ZoneHandler) ensureSeedData() {
	var pricingCount int64
	h.db.Model(&entities.PricingConfig{}).Count(&pricingCount)
	if pricingCount == 0 {
		prices := []entities.PricingConfig{
			{Grade: "GRADE_A", PricePerL: 65.0},
			{Grade: "GRADE_B", PricePerL: 55.0},
			{Grade: "GRADE_C", PricePerL: 40.0},
		}
		for _, p := range prices {
			h.db.Create(&p)
		}
	}

	var count int64
	// 1. Seed ZoneConfig
	h.db.Model(&entities.ZoneConfig{}).Count(&count)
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
			h.db.Create(&z)
		}
	} else {
		// Update existing configs if they lack state
		var chennaiSouth entities.ZoneConfig
		if err := h.db.First(&chennaiSouth, "id = ?", uuid.MustParse("0a1eebc9-9c0b-4ef8-bb6d-6bb9bd380a01")).Error; err == nil {
			if chennaiSouth.State == "" {
				chennaiSouth.State = "Tamil Nadu"
				chennaiSouth.District = "Chennai"
				chennaiSouth.Cities = `["Adyar", "Velachery", "Thiruvanmiyur"]`
				chennaiSouth.PinCodes = `["600020", "600042", "600041"]`
				h.db.Save(&chennaiSouth)
			}
		}
		var chennaiCentral entities.ZoneConfig
		if err := h.db.First(&chennaiCentral, "id = ?", uuid.MustParse("0a1eebc9-9c0b-4ef8-bb6d-6bb9bd380a02")).Error; err == nil {
			if chennaiCentral.State == "" {
				chennaiCentral.State = "Tamil Nadu"
				chennaiCentral.District = "Chennai"
				chennaiCentral.Cities = `["Nungambakkam", "T. Nagar", "Egmore"]`
				chennaiCentral.PinCodes = `["600034", "600017", "600008"]`
				h.db.Save(&chennaiCentral)
			}
		}
	}

	// 2. Find Roles for user seeding
	var collectorRole entities.Role
	h.db.Where("name = ?", "COLLECTOR").First(&collectorRole)

	var donorRole entities.Role
	h.db.Where("name = ?", "DONOR").First(&donorRole)

	// 3. Seed Collectors (users with COLLECTOR role)
	var collectorCount int64
	h.db.Model(&entities.User{}).
		Joins("JOIN user_roles ON user_roles.user_id = users.id").
		Joins("JOIN roles ON roles.id = user_roles.role_id AND roles.name = ?", "COLLECTOR").
		Count(&collectorCount)

	if collectorCount == 0 && collectorRole.ID != uuid.Nil {
		var chennaiSouth, chennaiCentral entities.ZoneConfig
		h.db.First(&chennaiSouth, "id = ?", uuid.MustParse("0a1eebc9-9c0b-4ef8-bb6d-6bb9bd380a01"))
		h.db.First(&chennaiCentral, "id = ?", uuid.MustParse("0a1eebc9-9c0b-4ef8-bb6d-6bb9bd380a02"))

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
			h.db.Create(&c)
		}
	} else {
		// Ensure zones are associated even if collectors are already created
		var chennaiSouth, chennaiCentral entities.ZoneConfig
		h.db.First(&chennaiSouth, "id = ?", uuid.MustParse("0a1eebc9-9c0b-4ef8-bb6d-6bb9bd380a01"))
		h.db.First(&chennaiCentral, "id = ?", uuid.MustParse("0a1eebc9-9c0b-4ef8-bb6d-6bb9bd380a02"))

		var anhar entities.User
		if err := h.db.Preload("Zones").First(&anhar, "id = ?", uuid.MustParse("c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a01")).Error; err == nil {
			if len(anhar.Zones) == 0 && chennaiSouth.ID != uuid.Nil {
				h.db.Model(&anhar).Association("Zones").Append(&chennaiSouth)
			}
		}
		var suresh entities.User
		if err := h.db.Preload("Zones").First(&suresh, "id = ?", uuid.MustParse("c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a02")).Error; err == nil {
			if len(suresh.Zones) == 0 && chennaiCentral.ID != uuid.Nil {
				h.db.Model(&suresh).Association("Zones").Append(&chennaiCentral)
			}
		}
		var priya entities.User
		if err := h.db.Preload("Zones").First(&priya, "id = ?", uuid.MustParse("c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a03")).Error; err == nil {
			if len(priya.Zones) == 0 && chennaiSouth.ID != uuid.Nil {
				h.db.Model(&priya).Association("Zones").Append(&chennaiSouth)
			}
		}
	}

	// 4. Seed Donors (users with DONOR role)
	var donorCount int64
	h.db.Model(&entities.User{}).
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
			h.db.Create(&d)
		}
	}

	// 5. Seed Pickup Requests
	var requestCount int64
	h.db.Model(&entities.PickupRequest{}).Count(&requestCount)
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
			h.db.Create(&r)
		}
	} else {
		// Update existing requests if ZoneID is nil
		h.db.Model(&entities.PickupRequest{}).
			Where("id = ? AND zone_id IS NULL", uuid.MustParse("f0eebc99-9c0b-4ef8-bb6d-6bb9bd380c01")).
			Update("zone_id", chennaiSouthID)
		h.db.Model(&entities.PickupRequest{}).
			Where("id = ? AND zone_id IS NULL", uuid.MustParse("f0eebc99-9c0b-4ef8-bb6d-6bb9bd380c02")).
			Update("zone_id", chennaiCentralID)
		h.db.Model(&entities.PickupRequest{}).
			Where("id = ? AND zone_id IS NULL", uuid.MustParse("f0eebc99-9c0b-4ef8-bb6d-6bb9bd380c03")).
			Update("zone_id", chennaiSouthID)
	}

	// 6. Seed Disputes
	var disputeCount int64
	h.db.Model(&entities.Dispute{}).Count(&disputeCount)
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
			h.db.Create(&d)
		}
	} else {
		// Update existing dispute if ZoneID is nil
		h.db.Model(&entities.Dispute{}).
			Where("id = ? AND zone_id IS NULL", uuid.MustParse("e0eebc99-9c0b-4ef8-bb6d-6bb9bd380d01")).
			Update("zone_id", chennaiCentralID)
	}

	// 7. Seed WAREHOUSE_ADMIN user
	var warehouseRole entities.Role
	h.db.Where("name = ?", "WAREHOUSE_ADMIN").First(&warehouseRole)
	if warehouseRole.ID != uuid.Nil {
		var warehouseAdminCount int64
		h.db.Model(&entities.User{}).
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
			h.db.Create(&wAdmin)
		}
	}

	// 8. Seed 6 Silo Tanks for Warehouse
	var tankCount int64
	h.db.Model(&entities.Tank{}).Count(&tankCount)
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
			h.db.Create(&t)
		}
	}
}

// -----------------------------------------------------------------------------
// Collectors Enpoint Operations
// -----------------------------------------------------------------------------

func (h *ZoneHandler) GetCollectors(c *gin.Context) {
	zoneUUIDs, jailed := h.getJailedZones(c)

	var users []entities.User
	query := h.db.Preload("Roles").Preload("Zones").
		Joins("JOIN user_roles ON user_roles.user_id = users.id").
		Joins("JOIN roles ON roles.id = user_roles.role_id AND roles.name = ?", "COLLECTOR")

	if jailed {
		query = query.Joins("JOIN user_zones ON user_zones.user_id = users.id").
			Where("user_zones.zone_config_id IN ?", zoneUUIDs)
	}

	err := query.Find(&users).Error
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	// Enrich with realistic operations data
	type EnrichedCollector struct {
		ID         uuid.UUID   `json:"id"`
		Email      string      `json:"email"`
		FirstName  string      `json:"first_name"`
		LastName   string      `json:"last_name"`
		IsActive   bool        `json:"is_active"`
		Phone      string      `json:"phone"`
		Vehicle    string      `json:"vehicle"`
		Zones      []string    `json:"zones"`
		Rating     float64     `json:"rating"`
		Strikes    int         `json:"strikes"`
		Liters     float64     `json:"liters_collected_today"`
		Status     string      `json:"status"` // "ACTIVE", "IDLE", "OFFLINE", "PENDING_KYC"
		LastActive string      `json:"last_active"`
		DocsStatus string      `json:"kyc_status"` // "APPROVED", "PENDING", "REJECTED"
		Photo      string      `json:"photo"`
		Latitude   float64     `json:"latitude"`
		Longitude  float64     `json:"longitude"`
	}

	res := make([]EnrichedCollector, 0)
	for i, u := range users {
		phone := "+91 98451 0000" + string(rune('1'+i))
		vehicle := "Tata Ace (MH-12-XX-1234)"
		
		var zones []string
		for _, z := range u.Zones {
			zones = append(zones, z.Name)
		}
		if len(zones) == 0 {
			zones = []string{"Unassigned"}
		}

		rating := 4.8 - float64(i)*0.3
		strikes := 0
		liters := 320.00
		status := "ACTIVE"
		kyc := "APPROVED"
		lat := 12.95
		lng := 80.21

		if u.FirstName == "Suresh" {
			vehicle = "Mahindra Supro (TN-07-YY-5678)"
			status = "IDLE"
			liters = 150.00
			strikes = 3
			lat = 13.06
			lng = 80.25
		} else if u.FirstName == "Priya" {
			status = "OFFLINE"
			liters = 0
			kyc = "PENDING"
			lat = 12.93
			lng = 80.19
		}

		res = append(res, EnrichedCollector{
			ID:         u.ID,
			Email:      u.Email,
			FirstName:  u.FirstName,
			LastName:   u.LastName,
			IsActive:   u.IsActive,
			Phone:      phone,
			Vehicle:    vehicle,
			Zones:      zones,
			Rating:     rating,
			Strikes:    strikes,
			Liters:     liters,
			Status:     status,
			LastActive: "Active 10 mins ago",
			DocsStatus: kyc,
			Photo:      "",
			Latitude:   lat,
			Longitude:  lng,
		})
	}

	response.Success(c, http.StatusOK, "Collectors fetched successfully", res)
}

func (h *ZoneHandler) GetDonors(c *gin.Context) {
	zoneUUIDs, jailed := h.getJailedZones(c)

	var users []entities.User
	query := h.db.Preload("Roles").Preload("Zones").
		Joins("JOIN user_roles ON user_roles.user_id = users.id").
		Joins("JOIN roles ON roles.id = user_roles.role_id AND roles.name = ?", "DONOR")

	if jailed {
		query = query.Joins("JOIN user_zones ON user_zones.user_id = users.id").
			Where("user_zones.zone_config_id IN ?", zoneUUIDs)
	}

	err := query.Find(&users).Error
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Donors fetched successfully", users)
}

func (h *ZoneHandler) ReviewCollectorKYC(c *gin.Context) {
	idStr := c.Param("id")
	colID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid collector ID", nil)
		return
	}

	var req struct {
		Action string `json:"action" binding:"required"` // "approve", "reject"
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", nil)
		return
	}

	// Update verification status on collector
	var user entities.User
	if err := h.db.First(&user, "id = ?", colID).Error; err != nil {
		response.NotFound(c, "Collector not found")
		return
	}

	if req.Action == "approve" {
		user.IsVerified = true
		h.db.Save(&user)
	}

	response.Success(c, http.StatusOK, "KYC status updated successfully", gin.H{"id": colID, "kyc_status": req.Action})
}

func (h *ZoneHandler) AssignCollectorZone(c *gin.Context) {
	// Dummy zone assignment logic
	response.Success(c, http.StatusOK, "Zone assigned to collector successfully", nil)
}

func (h *ZoneHandler) IssueCollectorWarning(c *gin.Context) {
	response.Success(c, http.StatusOK, "Warning issued to collector", nil)
}

func (h *ZoneHandler) SuspendCollector(c *gin.Context) {
	idStr := c.Param("id")
	colID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid collector ID", nil)
		return
	}

	var req struct {
		Status bool `json:"status"` // true to suspend, false to unsuspend
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", nil)
		return
	}

	var user entities.User
	if err := h.db.First(&user, "id = ?", colID).Error; err != nil {
		response.NotFound(c, "Collector not found")
		return
	}

	// Suspended users are deactivated in system
	user.IsActive = !req.Status
	h.db.Save(&user)

	response.Success(c, http.StatusOK, "Collector status updated", gin.H{"id": colID, "is_active": user.IsActive})
}

// -----------------------------------------------------------------------------
// Disputes Endpoint Operations
// -----------------------------------------------------------------------------

func (h *ZoneHandler) GetDisputes(c *gin.Context) {
	zoneUUIDs, jailed := h.getJailedZones(c)

	var disputes []entities.Dispute
	query := h.db.Preload("Donor").Preload("Collector").Preload("PickupRequest")
	if jailed {
		query = query.Where("disputes.zone_id IN ?", zoneUUIDs)
	}
	err := query.Find(&disputes).Error
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Disputes fetched successfully", disputes)
}

func (h *ZoneHandler) GetDisputeByID(c *gin.Context) {
	idStr := c.Param("id")
	disputeID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid dispute ID", nil)
		return
	}

	zoneUUIDs, jailed := h.getJailedZones(c)

	var d entities.Dispute
	query := h.db.Preload("Donor").Preload("Collector").Preload("PickupRequest")
	if jailed {
		query = query.Where("disputes.zone_id IN ?", zoneUUIDs)
	}
	err = query.First(&d, "id = ?", disputeID).Error
	if err != nil {
		response.NotFound(c, "Dispute not found")
		return
	}

	response.Success(c, http.StatusOK, "Dispute fetched successfully", d)
}

func (h *ZoneHandler) ResolveDispute(c *gin.Context) {
	idStr := c.Param("id")
	disputeID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid dispute ID", nil)
		return
	}

	zoneUUIDs, jailed := h.getJailedZones(c)

	var req struct {
		Action         string  `json:"action" binding:"required"` // "adjusted_payout", "reversed_payout", "warned_collector", "suspended_collector", "dismissed", "escalated"
		ResolutionNote string  `json:"resolution_note" binding:"required"`
		CorrectedVol   float64 `json:"corrected_volume"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body", nil)
		return
	}

	var d entities.Dispute
	query := h.db.Preload("PickupRequest")
	if jailed {
		query = query.Where("disputes.zone_id IN ?", zoneUUIDs)
	}
	if err := query.First(&d, "id = ?", disputeID).Error; err != nil {
		response.NotFound(c, "Dispute not found")
		return
	}

	d.Status = "RESOLVED"
	if req.Action == "escalated" {
		d.Status = "ESCALATED"
	}
	d.ResolutionAction = req.Action
	d.ResolutionNote = req.ResolutionNote

	// If payout is adjusted, update actual volume in the related pickup request
	if req.Action == "adjusted_payout" && d.PickupRequest != nil {
		d.PickupRequest.ActualVolume = &req.CorrectedVol
		h.db.Save(d.PickupRequest)
	}

	h.db.Save(&d)

	response.Success(c, http.StatusOK, "Dispute resolved successfully", d)
}

// -----------------------------------------------------------------------------
// Analytics, Config, Compliance, & Requests
// -----------------------------------------------------------------------------

func (h *ZoneHandler) GetAnalytics(c *gin.Context) {
	// Return realistic analytical values
	response.Success(c, http.StatusOK, "Zone analytics fetched successfully", gin.H{
		"volume_trend": []gin.H{
			{"date": "Mon", "volume": 2400},
			{"date": "Tue", "volume": 3200},
			{"date": "Wed", "volume": 4100},
			{"date": "Thu", "volume": 3800},
			{"date": "Fri", "volume": 5200},
			{"date": "Sat", "volume": 2900},
			{"date": "Sun", "volume": 1800},
		},
		"donor_growth": []gin.H{
			{"month": "Jan", "donors": 120},
			{"month": "Feb", "donors": 160},
			{"month": "Mar", "donors": 210},
			{"month": "Apr", "donors": 300},
		},
		"sla_trend": []gin.H{
			{"date": "Mon", "compliance": 92},
			{"date": "Tue", "compliance": 88},
			{"date": "Wed", "compliance": 95},
			{"date": "Thu", "compliance": 91},
			{"date": "Fri", "compliance": 93},
		},
		"grade_distribution": []gin.H{
			{"name": "Grade A", "value": 60},
			{"name": "Grade B", "value": 30},
			{"name": "Grade C", "value": 10},
		},
		"revenue_by_zone": []gin.H{
			{"zone": "Chennai South", "revenue": 145000},
			{"zone": "Chennai Central", "revenue": 92000},
		},
		"forecast": gin.H{
			"expected_requests": 45,
			"expected_volume":   3200,
			"recommended_collectors": 8,
			"scheduled_collectors":   5,
			"needed_collectors":      3,
		},
	})
}

func (h *ZoneHandler) GetZoneConfig(c *gin.Context) {
	zoneUUIDs, jailed := h.getJailedZones(c)

	var configs []entities.ZoneConfig
	query := h.db
	if jailed {
		query = query.Where("zone_configs.id IN ?", zoneUUIDs)
	}
	query.Find(&configs)
	response.Success(c, http.StatusOK, "Zone configs fetched", configs)
}

func (h *ZoneHandler) CreateZoneConfig(c *gin.Context) {
	rolesVal, _ := c.Get("Roles")
	roles, _ := rolesVal.([]string)
	isAdmin := false
	for _, r := range roles {
		if r == "SUPER_ADMIN" || r == "ADMIN" {
			isAdmin = true
			break
		}
	}
	if !isAdmin {
		response.Forbidden(c, "Only administrators can create zones")
		return
	}

	var config entities.ZoneConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		response.BadRequest(c, "Invalid configuration values", nil)
		return
	}

	if config.ID == uuid.Nil {
		config.ID = uuid.New()
	}

	if err := h.db.Create(&config).Error; err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Zone config created successfully", config)
}

func (h *ZoneHandler) UpdateZoneConfig(c *gin.Context) {
	rolesVal, _ := c.Get("Roles")
	roles, _ := rolesVal.([]string)
	isAdmin := false
	for _, r := range roles {
		if r == "SUPER_ADMIN" || r == "ADMIN" {
			isAdmin = true
			break
		}
	}
	if !isAdmin {
		response.Forbidden(c, "Only administrators can update zone settings")
		return
	}

	var req entities.ZoneConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid configuration values", nil)
		return
	}

	var config entities.ZoneConfig
	if req.ID != uuid.Nil {
		if err := h.db.First(&config, "id = ?", req.ID).Error; err != nil {
			response.NotFound(c, "Zone config not found")
			return
		}
	} else {
		response.BadRequest(c, "Zone ID is required for updates", nil)
		return
	}

	config.Name = req.Name
	config.BoundaryCoords = req.BoundaryCoords
	config.OperatingHours = req.OperatingHours
	config.MinVolume = req.MinVolume
	config.SLATarget = req.SLATarget
	config.State = req.State
	config.District = req.District
	config.Cities = req.Cities
	config.PinCodes = req.PinCodes
	config.WarehouseID = req.WarehouseID

	h.db.Save(&config)
	response.Success(c, http.StatusOK, "Zone config updated successfully", config)
}

func (h *ZoneHandler) DeleteZoneConfig(c *gin.Context) {
	rolesVal, _ := c.Get("Roles")
	roles, _ := rolesVal.([]string)
	isAdmin := false
	for _, r := range roles {
		if r == "SUPER_ADMIN" || r == "ADMIN" {
			isAdmin = true
			break
		}
	}
	if !isAdmin {
		response.Forbidden(c, "Only administrators can delete zones")
		return
	}

	idStr := c.Param("id")
	zoneID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid zone ID", nil)
		return
	}

	if err := h.db.Delete(&entities.ZoneConfig{}, "id = ?", zoneID).Error; err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Zone config deleted successfully", nil)
}

func (h *ZoneHandler) GetComplianceCalendar(c *gin.Context) {
	response.Success(c, http.StatusOK, "Compliance items fetched", gin.H{
		"overdue": []gin.H{
			{
				"type":        "COLLECTOR",
				"name":        "Suresh Kumar",
				"detail":      "Driver's License Expired (Jun 1)",
				"action_text": "Suspend Until Renewed",
			},
		},
		"expiring_30_days": []gin.H{
			{
				"type":        "WAREHOUSE",
				"name":        "Chennai Hub",
				"detail":      "Fire NOC Expiry (Jul 2)",
				"action_text": "Notify WH Admin",
			},
			{
				"type":        "COLLECTOR",
				"name":        "Priya Manoj",
				"detail":      "Vehicle Insurance Expiry (Jul 5)",
				"action_text": "Send Reminder",
			},
		},
		"valid_count": gin.H{
			"collectors": 38,
			"warehouses": 1,
		},
	})
}

func (h *ZoneHandler) GetRequests(c *gin.Context) {
	zoneUUIDs, jailed := h.getJailedZones(c)

	var requests []entities.PickupRequest
	query := h.db.Preload("Donor").Preload("Collector")
	if jailed {
		query = query.Where("pickup_requests.zone_id IN ?", zoneUUIDs)
	}
	err := query.Find(&requests).Error
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Requests fetched", requests)
}

func (h *ZoneHandler) BulkApproveRequests(c *gin.Context) {
	var req struct {
		IDs []string `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Missing request IDs", nil)
		return
	}

	zoneUUIDs, jailed := h.getJailedZones(c)

	for _, idStr := range req.IDs {
		var r entities.PickupRequest
		query := h.db
		if jailed {
			query = query.Where("zone_id IN ?", zoneUUIDs)
		}
		if err := query.First(&r, "id = ?", uuid.MustParse(idStr)).Error; err == nil {
			r.Status = "COMPLETED"
			h.db.Save(&r)
		}
	}

	response.Success(c, http.StatusOK, "Requests approved in bulk", nil)
}

func (h *ZoneHandler) HandleRequestAction(c *gin.Context) {
	idStr := c.Param("id")
	reqID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid request ID", nil)
		return
	}

	zoneUUIDs, jailed := h.getJailedZones(c)

	var req struct {
		Action      string  `json:"action" binding:"required"` // "approve", "reject", "reassign"
		CollectorID *string `json:"collector_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request payload", nil)
		return
	}

	var r entities.PickupRequest
	query := h.db
	if jailed {
		query = query.Where("zone_id IN ?", zoneUUIDs)
	}
	if err := query.First(&r, "id = ?", reqID).Error; err != nil {
		response.NotFound(c, "Request not found")
		return
	}

	if req.Action == "approve" {
		r.Status = "COMPLETED"
	} else if req.Action == "reject" {
		r.Status = "REJECTED"
	} else if req.Action == "reassign" && req.CollectorID != nil {
		colID := uuid.MustParse(*req.CollectorID)
		r.CollectorID = &colID
		r.Status = "ASSIGNED"
	}

	h.db.Save(&r)
	response.Success(c, http.StatusOK, "Request updated successfully", r)
}

// -----------------------------------------------------------------------------
// Utilities
// -----------------------------------------------------------------------------

func uuidPtr(uid uuid.UUID) *uuid.UUID {
	return &uid
}

func float64Ptr(val float64) *float64 {
	return &val
}

func (h *ZoneHandler) getJailedZones(c *gin.Context) ([]uuid.UUID, bool) {
	rolesVal, exists := c.Get("Roles")
	if !exists {
		return nil, true
	}
	roles, ok := rolesVal.([]string)
	if !ok {
		return nil, true
	}

	isSuperAdmin := false
	for _, r := range roles {
		if r == "SUPER_ADMIN" {
			isSuperAdmin = true
			break
		}
	}

	if isSuperAdmin {
		zoneIDStr := c.Query("zone_id")
		if zoneIDStr != "" {
			if parsed, err := uuid.Parse(zoneIDStr); err == nil {
				return []uuid.UUID{parsed}, true
			}
		}
		return nil, false
	}

	zoneIDsVal, exists := c.Get("ZoneIDs")
	if !exists {
		return []uuid.UUID{}, true
	}
	zoneIDs, ok := zoneIDsVal.([]string)
	if !ok {
		return []uuid.UUID{}, true
	}

	paramZoneIDStr := c.Query("zone_id")
	if paramZoneIDStr != "" {
		if parsed, err := uuid.Parse(paramZoneIDStr); err == nil {
			allowed := false
			for _, idStr := range zoneIDs {
				if idStr == paramZoneIDStr {
					allowed = true
					break
				}
			}
			if allowed {
				return []uuid.UUID{parsed}, true
			}
			return []uuid.UUID{}, true
		}
	}

	var uuids []uuid.UUID
	for _, idStr := range zoneIDs {
		if parsed, err := uuid.Parse(idStr); err == nil {
			uuids = append(uuids, parsed)
		}
	}
	return uuids, true
}
