package usecases

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/application/dto"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/internal/domain/repositories"
)

var (
	ErrTankNotFound = errors.New("tank not found")
)

type TankUseCase interface {
	CreateTank(ctx context.Context, req dto.CreateTankRequest) (*dto.TankResponse, error)
	UpdateTankVolume(ctx context.Context, id uuid.UUID, req dto.UpdateTankVolumeRequest) (*dto.TankResponse, error)
	CleanTank(ctx context.Context, id uuid.UUID) (*dto.TankResponse, error)
	GetTankByID(ctx context.Context, id uuid.UUID) (*dto.TankResponse, error)
	GetAllTanks(ctx context.Context) ([]*dto.TankResponse, error)
}

type tankUseCase struct {
	tankRepo repositories.TankRepository
}

func NewTankUseCase(tankRepo repositories.TankRepository) TankUseCase {
	return &tankUseCase{
		tankRepo: tankRepo,
	}
}

func (u *tankUseCase) CreateTank(ctx context.Context, req dto.CreateTankRequest) (*dto.TankResponse, error) {
	tank := &entities.Tank{
		WarehouseID:   req.WarehouseID,
		Name:          req.Name,
		Grade:         req.Grade,
		Capacity:      req.Capacity,
		CurrentVolume: 0.0,
		Temperature:   25.0, // default temperature
	}

	if err := u.tankRepo.Create(ctx, tank); err != nil {
		return nil, err
	}

	return mapToTankResponse(tank), nil
}

func (u *tankUseCase) UpdateTankVolume(ctx context.Context, id uuid.UUID, req dto.UpdateTankVolumeRequest) (*dto.TankResponse, error) {
	tank, err := u.tankRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if tank == nil {
		return nil, ErrTankNotFound
	}

	tank.CurrentVolume = req.Volume
	if req.Temperature != 0 {
		tank.Temperature = req.Temperature
	}
	tank.UpdatedAt = time.Now()

	if err := u.tankRepo.Update(ctx, tank); err != nil {
		return nil, err
	}

	return mapToTankResponse(tank), nil
}

func (u *tankUseCase) CleanTank(ctx context.Context, id uuid.UUID) (*dto.TankResponse, error) {
	tank, err := u.tankRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if tank == nil {
		return nil, ErrTankNotFound
	}

	now := time.Now()
	tank.LastCleanedAt = &now
	tank.CurrentVolume = 0.0 // volume reset to 0 after cleaning
	tank.UpdatedAt = now

	if err := u.tankRepo.Update(ctx, tank); err != nil {
		return nil, err
	}

	return mapToTankResponse(tank), nil
}

func (u *tankUseCase) GetTankByID(ctx context.Context, id uuid.UUID) (*dto.TankResponse, error) {
	tank, err := u.tankRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if tank == nil {
		return nil, ErrTankNotFound
	}
	return mapToTankResponse(tank), nil
}

func (u *tankUseCase) GetAllTanks(ctx context.Context) ([]*dto.TankResponse, error) {
	tanks, err := u.tankRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	var res []*dto.TankResponse
	for _, tank := range tanks {
		res = append(res, mapToTankResponse(tank))
	}
	return res, nil
}

func mapToTankResponse(t *entities.Tank) *dto.TankResponse {
	return &dto.TankResponse{
		ID:            t.ID,
		WarehouseID:   t.WarehouseID,
		Name:          t.Name,
		Grade:         t.Grade,
		Capacity:      t.Capacity,
		CurrentVolume: t.CurrentVolume,
		Temperature:   t.Temperature,
		LastCleanedAt: t.LastCleanedAt,
		CreatedAt:     t.CreatedAt,
		UpdatedAt:     t.UpdatedAt,
	}
}
