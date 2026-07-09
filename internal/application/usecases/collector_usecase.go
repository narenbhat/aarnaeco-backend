package usecases

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/internal/domain/repositories"
	"github.com/naren/b2b-backend/internal/infrastructure/pubsub"
)

type CreateShiftDTO struct {
	ScaleCalibrated  bool `json:"scale_calibrated"`
	TestStripsQty    int  `json:"test_strips_qty"`
	ContainersLoaded bool `json:"containers_loaded"`
	SafetyGearOK     bool `json:"safety_gear_ok"`
	FuelOK           bool `json:"fuel_ok"`
	BatteryOK        bool `json:"battery_ok"`
}

type ReportIssueDTO struct {
	PickupRequestID string  `json:"pickup_request_id"`
	Category        string  `json:"category"`
	Description     string  `json:"description"`
	PhotoURL        string  `json:"photo_url"`
	Latitude        float64 `json:"latitude"`
	Longitude       float64 `json:"longitude"`
}

type CollectorUseCase interface {
	CreateShift(ctx context.Context, collectorID uuid.UUID, dto CreateShiftDTO) (*entities.CollectorShift, error)
	GetActiveShift(ctx context.Context, collectorID uuid.UUID) (*entities.CollectorShift, error)
	EndShift(ctx context.Context, collectorID uuid.UUID) (*entities.CollectorShift, error)
	ReportIssue(ctx context.Context, collectorID uuid.UUID, dto ReportIssueDTO) (*entities.CollectorIssue, error)
	UpdateLocation(ctx context.Context, collectorID uuid.UUID, lat, lon float64, pickupID string) error
	ListTanks(ctx context.Context) ([]*entities.Tank, error)
	DepositOil(ctx context.Context, collectorID uuid.UUID, tankID uuid.UUID, volume float64) (float64, float64, error)
}

type collectorUseCase struct {
	collectorRepo repositories.CollectorRepository
	tankRepo      repositories.TankRepository
	broker        *pubsub.LocationBroker
}

func NewCollectorUseCase(collectorRepo repositories.CollectorRepository, tankRepo repositories.TankRepository, broker *pubsub.LocationBroker) CollectorUseCase {
	return &collectorUseCase{
		collectorRepo: collectorRepo,
		tankRepo:      tankRepo,
		broker:        broker,
	}
}

func (u *collectorUseCase) CreateShift(ctx context.Context, collectorID uuid.UUID, dto CreateShiftDTO) (*entities.CollectorShift, error) {
	_ = u.collectorRepo.EndActiveShift(ctx, collectorID)

	shift := &entities.CollectorShift{
		CollectorID:      collectorID,
		ScaleCalibrated:  dto.ScaleCalibrated,
		TestStripsQty:    dto.TestStripsQty,
		ContainersLoaded: dto.ContainersLoaded,
		SafetyGearOK:     dto.SafetyGearOK,
		FuelOK:           dto.FuelOK,
		BatteryOK:        dto.BatteryOK,
		StartedAt:        time.Now(),
	}

	if err := u.collectorRepo.CreateShift(ctx, shift); err != nil {
		return nil, err
	}
	return shift, nil
}

func (u *collectorUseCase) GetActiveShift(ctx context.Context, collectorID uuid.UUID) (*entities.CollectorShift, error) {
	return u.collectorRepo.GetActiveShift(ctx, collectorID)
}

func (u *collectorUseCase) EndShift(ctx context.Context, collectorID uuid.UUID) (*entities.CollectorShift, error) {
	shift, err := u.collectorRepo.GetActiveShift(ctx, collectorID)
	if err != nil {
		return nil, err
	}

	if err := u.collectorRepo.EndActiveShift(ctx, collectorID); err != nil {
		return nil, err
	}

	now := time.Now()
	shift.EndedAt = &now
	return shift, nil
}

func (u *collectorUseCase) ReportIssue(ctx context.Context, collectorID uuid.UUID, dto ReportIssueDTO) (*entities.CollectorIssue, error) {
	pickupUUID, err := uuid.Parse(dto.PickupRequestID)
	if err != nil {
		return nil, errors.New("invalid pickup request ID format")
	}

	issue := &entities.CollectorIssue{
		PickupRequestID: pickupUUID,
		CollectorID:     collectorID,
		Category:        dto.Category,
		Description:     dto.Description,
		PhotoURL:        dto.PhotoURL,
		Latitude:        dto.Latitude,
		Longitude:       dto.Longitude,
	}

	if err := u.collectorRepo.CreateIssue(ctx, issue); err != nil {
		return nil, err
	}

	if dto.Category == "Contaminated Oil" {
		_ = u.collectorRepo.UpdatePickupStatus(ctx, pickupUUID, "DISPUTED")
	}

	return issue, nil
}

func (u *collectorUseCase) UpdateLocation(ctx context.Context, collectorID uuid.UUID, lat, lon float64, pickupID string) error {
	if err := u.collectorRepo.UpdateCollectorLocation(ctx, collectorID, lat, lon); err != nil {
		return err
	}

	if pickupID != "" {
		if pickupUUID, err := uuid.Parse(pickupID); err == nil {
			logEntry := &entities.CollectorLocation{
				CollectorID: collectorID,
				PickupID:    pickupUUID,
				Latitude:    lat,
				Longitude:   lon,
			}
			_ = u.collectorRepo.CreateLocationLog(ctx, logEntry)

			if u.broker != nil {
				payloadMap := map[string]interface{}{
					"latitude":  lat,
					"longitude": lon,
					"timestamp": time.Now().Format(time.RFC3339),
				}
				payloadBytes, _ := json.Marshal(payloadMap)
				u.broker.Publish(pickupID, string(payloadBytes))
			}
		}
	}
	return nil
}

func (u *collectorUseCase) ListTanks(ctx context.Context) ([]*entities.Tank, error) {
	return u.tankRepo.FindAll(ctx)
}

func (u *collectorUseCase) DepositOil(ctx context.Context, collectorID uuid.UUID, tankID uuid.UUID, volume float64) (float64, float64, error) {
	tank, err := u.tankRepo.FindByID(ctx, tankID)
	if err != nil {
		return 0, 0, err
	}

	if volume <= 0 {
		return 0, 0, errors.New("volume must be greater than zero")
	}
	if tank.Capacity-tank.CurrentVolume < volume {
		return 0, 0, errors.New("selected tank does not have enough capacity")
	}

	totalVolume, err := u.collectorRepo.GetUndepositedVolume(ctx, collectorID)
	if err != nil {
		return 0, 0, err
	}
	if totalVolume <= 0 {
		return 0, 0, errors.New("no completed undeposited oil found to deposit")
	}

	if err := u.collectorRepo.DepositOilTransaction(ctx, collectorID, tankID, totalVolume); err != nil {
		return 0, 0, err
	}

	return totalVolume, tank.CurrentVolume + totalVolume, nil
}
