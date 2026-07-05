package usecases

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/application/dto"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/internal/domain/repositories"
)

var (
	ErrPickupNotFound = errors.New("pickup request not found")
)

type PickupUseCase interface {
	CreatePickupRequest(ctx context.Context, donorID uuid.UUID, req dto.CreatePickupRequest) (*dto.PickupRequestResponse, error)
	AssignPickupRequest(ctx context.Context, id uuid.UUID, collectorID uuid.UUID) (*dto.PickupRequestResponse, error)
	UpdatePickupStatus(ctx context.Context, id uuid.UUID, userID uuid.UUID, roles []string, req dto.UpdatePickupStatusRequest) (*dto.PickupRequestResponse, error)
	GetPickupByID(ctx context.Context, id uuid.UUID) (*dto.PickupRequestResponse, error)
	GetPickupRequests(ctx context.Context, userID uuid.UUID, roles []string, page, limit int, status string) ([]*dto.PickupRequestResponse, int64, error)
	GetPricingConfigs(ctx context.Context) ([]*entities.PricingConfig, error)
	UpdatePricingConfigs(ctx context.Context, configs []dto.PricingConfigDTO) error
}

type pickupUseCase struct {
	pickupRepo   repositories.PickupRequestRepository
	userRepo     repositories.UserRepository
	pricingCache map[string]float64
	pricingMu    sync.RWMutex
}

func NewPickupUseCase(pickupRepo repositories.PickupRequestRepository, userRepo repositories.UserRepository) PickupUseCase {
	u := &pickupUseCase{
		pickupRepo:   pickupRepo,
		userRepo:     userRepo,
		pricingCache: make(map[string]float64),
	}
	u.RefreshPricing()
	return u
}

func (u *pickupUseCase) RefreshPricing() {
	configs, err := u.pickupRepo.FindAllPricingConfigs(context.Background())
	if err == nil && len(configs) > 0 {
		u.pricingMu.Lock()
		defer u.pricingMu.Unlock()
		for _, c := range configs {
			u.pricingCache[c.Grade] = c.PricePerL
		}
	}
}

func (u *pickupUseCase) GetPricingConfigs(ctx context.Context) ([]*entities.PricingConfig, error) {
	return u.pickupRepo.FindAllPricingConfigs(ctx)
}

func (u *pickupUseCase) UpdatePricingConfigs(ctx context.Context, configs []dto.PricingConfigDTO) error {
	for _, dtoConfig := range configs {
		config := &entities.PricingConfig{
			Grade:     dtoConfig.Grade,
			PricePerL: dtoConfig.PricePerL,
		}
		if err := u.pickupRepo.UpdatePricingConfig(ctx, config); err != nil {
			return err
		}
	}
	u.RefreshPricing()
	return nil
}

func (u *pickupUseCase) CreatePickupRequest(ctx context.Context, donorID uuid.UUID, req dto.CreatePickupRequest) (*dto.PickupRequestResponse, error) {
	donor, err := u.userRepo.FindByID(ctx, donorID)
	if err != nil {
		return nil, err
	}
	if donor == nil {
		return nil, errors.New("donor not found")
	}

	var matchedZoneID *uuid.UUID
	zones, _ := u.userRepo.FindAllZones(ctx)

	if donor.PinCode != "" {
		if len(zones) > 0 {
			// 1. Try exact PinCode match
			for _, zone := range zones {
				if zone.PinCodes != "" {
					var pcs []string
					if err := json.Unmarshal([]byte(zone.PinCodes), &pcs); err == nil {
						for _, pc := range pcs {
							if strings.TrimSpace(pc) == strings.TrimSpace(donor.PinCode) {
								zoneIDCopy := zone.ID
								matchedZoneID = &zoneIDCopy
								break
							}
						}
					}
				}
				if matchedZoneID != nil {
					break
				}
			}

			// 2. Fall back to District match
			if matchedZoneID == nil && donor.District != "" && donor.State != "" {
				for _, zone := range zones {
					if strings.EqualFold(strings.TrimSpace(zone.District), strings.TrimSpace(donor.District)) &&
						strings.EqualFold(strings.TrimSpace(zone.State), strings.TrimSpace(donor.State)) {
						zoneIDCopy := zone.ID
						matchedZoneID = &zoneIDCopy
						break
					}
				}
			}

			// 3. Fall back to State match
			if matchedZoneID == nil && donor.State != "" {
				for _, zone := range zones {
					if strings.EqualFold(strings.TrimSpace(zone.State), strings.TrimSpace(donor.State)) {
						zoneIDCopy := zone.ID
						matchedZoneID = &zoneIDCopy
						break
					}
				}
			}
		}
	}

	// 4. Try boundary coordinates polygon match (ray-casting Point-In-Polygon)
	if matchedZoneID == nil && len(zones) > 0 {
		for _, zone := range zones {
			if zone.BoundaryCoords != "" {
				if isPointInPolygon(req.Latitude, req.Longitude, zone.BoundaryCoords) {
					zoneIDCopy := zone.ID
					matchedZoneID = &zoneIDCopy
					break
				}
			}
		}
	}

	pickup := &entities.PickupRequest{
		DonorID:         donorID,
		EstimatedVolume: req.EstimatedVolume,
		OilType:         req.OilType,
		ScheduledSlot:   req.ScheduledSlot,
		Latitude:        req.Latitude,
		Longitude:       req.Longitude,
		Status:          "PENDING",
		ZoneID:          matchedZoneID,
	}

	if err := u.pickupRepo.Create(ctx, pickup); err != nil {
		return nil, err
	}

	// Fetch to populate associations
	return u.GetPickupByID(ctx, pickup.ID)
}

func (u *pickupUseCase) AssignPickupRequest(ctx context.Context, id uuid.UUID, collectorID uuid.UUID) (*dto.PickupRequestResponse, error) {
	pickup, err := u.pickupRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if pickup == nil {
		return nil, ErrPickupNotFound
	}

	collector, err := u.userRepo.FindByID(ctx, collectorID)
	if err != nil {
		return nil, err
	}
	if collector == nil {
		return nil, errors.New("collector not found")
	}

	pickup.CollectorID = &collectorID
	pickup.Status = "ASSIGNED"
	pickup.UpdatedAt = time.Now()

	if err := u.pickupRepo.Update(ctx, pickup); err != nil {
		return nil, err
	}

	return u.GetPickupByID(ctx, pickup.ID)
}

func calculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000 // Earth radius in meters
	phi1 := lat1 * math.Pi / 180
	phi2 := lat2 * math.Pi / 180
	deltaPhi := (lat2 - lat1) * math.Pi / 180
	deltaLambda := (lon2 - lon1) * math.Pi / 180

	a := math.Sin(deltaPhi/2)*math.Sin(deltaPhi/2) +
		math.Cos(phi1)*math.Cos(phi2)*
			math.Sin(deltaLambda/2)*math.Sin(deltaLambda/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return R * c
}

func (u *pickupUseCase) UpdatePickupStatus(ctx context.Context, id uuid.UUID, userID uuid.UUID, roles []string, req dto.UpdatePickupStatusRequest) (*dto.PickupRequestResponse, error) {
	pickup, err := u.pickupRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if pickup == nil {
		return nil, ErrPickupNotFound
	}

	// Geofence verification for collectors when completing or arriving at a pickup
	isCollector := false
	for _, r := range roles {
		if r == "COLLECTOR" {
			isCollector = true
			break
		}
	}

	if isCollector && (req.Status == "COMPLETED" || req.Status == "COLLECTED" || req.Status == "ARRIVED") {
		var currentLat, currentLng float64
		hasLocation := false

		// 1. Try to get coordinates from request payload
		if req.Latitude != nil && req.Longitude != nil {
			currentLat = *req.Latitude
			currentLng = *req.Longitude
			hasLocation = true
		} else {
			// 2. Fallback to collector's last known location from the database
			collector, err := u.userRepo.FindByID(ctx, userID)
			if err == nil && collector != nil && collector.CurrentLatitude != nil && collector.CurrentLongitude != nil {
				currentLat = *collector.CurrentLatitude
				currentLng = *collector.CurrentLongitude
				hasLocation = true
			}
		}

		if hasLocation {
			distance := calculateDistance(currentLat, currentLng, pickup.Latitude, pickup.Longitude)
			// Threshold is 150 meters
			if distance > 150.0 {
				return nil, errors.New("geofence verification failed: you must be within 150 meters of the pickup location to complete this action")
			}
		}
	}

	pickup.Status = req.Status
	pickup.UpdatedAt = time.Now()

	if req.ActualVolume != nil {
		pickup.ActualVolume = req.ActualVolume
	}
	if req.FFA != nil {
		pickup.FFA = req.FFA
	}
	if req.Moisture != nil {
		pickup.Moisture = req.Moisture
	}
	if req.PhotoScaleURL != nil {
		pickup.PhotoScaleURL = req.PhotoScaleURL
	}
	if req.PhotoOilURL != nil {
		pickup.PhotoOilURL = req.PhotoOilURL
	}

	// Calculate Grade and Payout if we are completing/collecting and have the test values
	if (req.Status == "COLLECTED" || req.Status == "COMPLETED") && pickup.ActualVolume != nil && pickup.FFA != nil && pickup.Moisture != nil {
		// Grade Determination:
		// Grade A: FFA <= 2.0%, Moisture <= 1.0%
		// Grade B: FFA <= 5.0%, Moisture <= 2.0%
		// Grade C: rest
		var grade string
		var pricePerL float64
		if *pickup.FFA <= 2.0 && *pickup.Moisture <= 1.0 {
			grade = "GRADE_A"
			pricePerL = 65.0
		} else if *pickup.FFA <= 5.0 && *pickup.Moisture <= 2.0 {
			grade = "GRADE_B"
			pricePerL = 55.0
		} else {
			grade = "GRADE_C"
			pricePerL = 40.0
		}

		u.pricingMu.RLock()
		if price, ok := u.pricingCache[grade]; ok && price > 0 {
			pricePerL = price
		}
		u.pricingMu.RUnlock()

		pickup.Grade = &grade
		payout := *pickup.ActualVolume * pricePerL
		pickup.PayoutAmount = &payout
	}

	if err := u.pickupRepo.Update(ctx, pickup); err != nil {
		return nil, err
	}

	return u.GetPickupByID(ctx, pickup.ID)
}

func (u *pickupUseCase) GetPickupByID(ctx context.Context, id uuid.UUID) (*dto.PickupRequestResponse, error) {
	pickup, err := u.pickupRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if pickup == nil {
		return nil, ErrPickupNotFound
	}
	return mapToPickupResponse(pickup), nil
}

func (u *pickupUseCase) GetPickupRequests(ctx context.Context, userID uuid.UUID, roles []string, page, limit int, status string) ([]*dto.PickupRequestResponse, int64, error) {
	// Check user roles:
	// - If SUPER_ADMIN, ADMIN, or WAREHOUSE_ADMIN, let them view all.
	// - If ZONE_MANAGER, restrict to their assigned zones.
	// - If DONOR, let them view only their own.
	// - If COLLECTOR, let them view only assigned to them or pending (unassigned) for collection.
	isAdmin := false
	isZoneManager := false
	isDonor := false
	isCollector := false

	for _, r := range roles {
		if r == "SUPER_ADMIN" || r == "ADMIN" || r == "WAREHOUSE_ADMIN" {
			isAdmin = true
		} else if r == "ZONE_MANAGER" {
			isZoneManager = true
		} else if r == "DONOR" {
			isDonor = true
		} else if r == "COLLECTOR" {
			isCollector = true
		}
	}

	var reqs []*entities.PickupRequest
	var total int64
	var err error

	if isAdmin {
		reqs, total, err = u.pickupRepo.FindAll(ctx, page, limit, status)
	} else if isZoneManager {
		user, err2 := u.userRepo.FindByID(ctx, userID)
		if err2 != nil {
			return nil, 0, err2
		}
		if user == nil {
			return nil, 0, errors.New("user not found")
		}
		var zoneIDs []uuid.UUID
		for _, z := range user.Zones {
			zoneIDs = append(zoneIDs, z.ID)
		}
		reqs, total, err = u.pickupRepo.FindByZoneIDs(ctx, zoneIDs, page, limit, status)
	} else if isDonor {
		allReqs, t, err2 := u.pickupRepo.FindByDonorID(ctx, userID, page, limit)
		if err2 != nil {
			return nil, 0, err2
		}
		total = t
		reqs = allReqs
	} else if isCollector {
		user, err2 := u.userRepo.FindByID(ctx, userID)
		if err2 != nil {
			return nil, 0, err2
		}
		if user == nil {
			return nil, 0, errors.New("user not found")
		}
		var zoneIDs []uuid.UUID
		for _, z := range user.Zones {
			zoneIDs = append(zoneIDs, z.ID)
		}
		reqs, total, err = u.pickupRepo.FindByCollectorOrZonePending(ctx, userID, zoneIDs, page, limit, status)
	} else {
		return nil, 0, errors.New("unauthorized role for pickups")
	}

	if err != nil {
		return nil, 0, err
	}

	var res []*dto.PickupRequestResponse
	for _, req := range reqs {
		res = append(res, mapToPickupResponse(req))
	}

	return res, total, nil
}

func mapToPickupResponse(p *entities.PickupRequest) *dto.PickupRequestResponse {
	lat := p.Latitude
	lng := p.Longitude
	if p.Donor.ID != uuid.Nil && p.Donor.CurrentLatitude != nil && p.Donor.CurrentLongitude != nil {
		lat = *p.Donor.CurrentLatitude
		lng = *p.Donor.CurrentLongitude
	}

	res := &dto.PickupRequestResponse{
		ID:              p.ID,
		DonorID:         p.DonorID,
		EstimatedVolume: p.EstimatedVolume,
		ActualVolume:    p.ActualVolume,
		OilType:         p.OilType,
		FFA:             p.FFA,
		Moisture:        p.Moisture,
		Grade:           p.Grade,
		PayoutAmount:    p.PayoutAmount,
		Status:          p.Status,
		Discharged:      p.Discharged,
		ScheduledSlot:   p.ScheduledSlot,
		Latitude:        lat,
		Longitude:       lng,
		PhotoScaleURL:   p.PhotoScaleURL,
		PhotoOilURL:     p.PhotoOilURL,
		CreatedAt:       p.CreatedAt,
		UpdatedAt:       p.UpdatedAt,
	}

	if p.CollectorID != nil {
		res.CollectorID = p.CollectorID
	}
	if p.Donor.ID != uuid.Nil {
		res.Donor = mapToUserResponse(&p.Donor)
	}
	if p.Collector != nil && p.Collector.ID != uuid.Nil {
		res.Collector = mapToUserResponse(p.Collector)
	}

	return res
}

func isPointInPolygon(lat, lng float64, boundaryCoordsStr string) bool {
	var coords [][]float64
	if err := json.Unmarshal([]byte(boundaryCoordsStr), &coords); err != nil {
		return false
	}
	if len(coords) < 3 {
		return false
	}

	inside := false
	j := len(coords) - 1
	for i := 0; i < len(coords); i++ {
		xi, yi := coords[i][0], coords[i][1]
		xj, yj := coords[j][0], coords[j][1]

		intersect := ((yi > lng) != (yj > lng)) &&
			(lat < (xj-xi)*(lng-yi)/(yj-yi)+xi)
		if intersect {
			inside = !inside
		}
		j = i
	}
	return inside
}
