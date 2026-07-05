package usecases

import (
	"context"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/internal/domain/repositories"
)

type ZoneUseCase interface {
	EnsureSeedData(ctx context.Context) error
	GetCollectors(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.User, error)
	GetDonors(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.User, error)
	ReviewCollectorKYC(ctx context.Context, colID uuid.UUID, action string) error
	SuspendCollector(ctx context.Context, colID uuid.UUID, suspend bool) error
	GetDisputes(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.Dispute, error)
	GetDisputeByID(ctx context.Context, disputeID uuid.UUID, zoneUUIDs []uuid.UUID, jailed bool) (*entities.Dispute, error)
	ResolveDispute(ctx context.Context, disputeID uuid.UUID, action, resolutionNote string, correctedVol float64, zoneUUIDs []uuid.UUID, jailed bool) (*entities.Dispute, error)
	GetZoneConfig(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.ZoneConfig, error)
	CreateZoneConfig(ctx context.Context, config *entities.ZoneConfig) error
	UpdateZoneConfig(ctx context.Context, config *entities.ZoneConfig) error
	DeleteZoneConfig(ctx context.Context, zoneID uuid.UUID) error
	GetRequests(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.PickupRequest, error)
	BulkApproveRequests(ctx context.Context, reqIDs []string, zoneUUIDs []uuid.UUID, jailed bool) error
	HandleRequestAction(ctx context.Context, reqID uuid.UUID, action string, collectorID *string, zoneUUIDs []uuid.UUID, jailed bool) (*entities.PickupRequest, error)
}

type zoneUseCase struct {
	repo repositories.ZoneRepository
}

func NewZoneUseCase(repo repositories.ZoneRepository) ZoneUseCase {
	return &zoneUseCase{repo: repo}
}

func (u *zoneUseCase) EnsureSeedData(ctx context.Context) error {
	if u.repo == nil {
		return nil
	}
	return u.repo.EnsureSeedData(ctx)
}

func (u *zoneUseCase) GetCollectors(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.User, error) {
	return u.repo.GetCollectorsByZones(ctx, zoneUUIDs, jailed)
}

func (u *zoneUseCase) GetDonors(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.User, error) {
	return u.repo.GetDonorsByZones(ctx, zoneUUIDs, jailed)
}

func (u *zoneUseCase) ReviewCollectorKYC(ctx context.Context, colID uuid.UUID, action string) error {
	return u.repo.UpdateCollectorKYC(ctx, colID, action)
}

func (u *zoneUseCase) SuspendCollector(ctx context.Context, colID uuid.UUID, suspend bool) error {
	return u.repo.SuspendCollector(ctx, colID, suspend)
}

func (u *zoneUseCase) GetDisputes(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.Dispute, error) {
	return u.repo.GetDisputesByZones(ctx, zoneUUIDs, jailed)
}

func (u *zoneUseCase) GetDisputeByID(ctx context.Context, disputeID uuid.UUID, zoneUUIDs []uuid.UUID, jailed bool) (*entities.Dispute, error) {
	return u.repo.GetDisputeByID(ctx, disputeID, zoneUUIDs, jailed)
}

func (u *zoneUseCase) ResolveDispute(ctx context.Context, disputeID uuid.UUID, action, resolutionNote string, correctedVol float64, zoneUUIDs []uuid.UUID, jailed bool) (*entities.Dispute, error) {
	return u.repo.ResolveDisputeTransaction(ctx, disputeID, action, resolutionNote, correctedVol, zoneUUIDs, jailed)
}

func (u *zoneUseCase) GetZoneConfig(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.ZoneConfig, error) {
	return u.repo.GetZoneConfigs(ctx, zoneUUIDs, jailed)
}

func (u *zoneUseCase) CreateZoneConfig(ctx context.Context, config *entities.ZoneConfig) error {
	if config.ID == uuid.Nil {
		config.ID = uuid.New()
	}
	return u.repo.CreateZoneConfig(ctx, config)
}

func (u *zoneUseCase) UpdateZoneConfig(ctx context.Context, config *entities.ZoneConfig) error {
	return u.repo.UpdateZoneConfig(ctx, config)
}

func (u *zoneUseCase) DeleteZoneConfig(ctx context.Context, zoneID uuid.UUID) error {
	return u.repo.DeleteZoneConfig(ctx, zoneID)
}

func (u *zoneUseCase) GetRequests(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.PickupRequest, error) {
	return u.repo.GetRequestsByZones(ctx, zoneUUIDs, jailed)
}

func (u *zoneUseCase) BulkApproveRequests(ctx context.Context, reqIDs []string, zoneUUIDs []uuid.UUID, jailed bool) error {
	return u.repo.BulkApproveRequests(ctx, reqIDs, zoneUUIDs, jailed)
}

func (u *zoneUseCase) HandleRequestAction(ctx context.Context, reqID uuid.UUID, action string, collectorID *string, zoneUUIDs []uuid.UUID, jailed bool) (*entities.PickupRequest, error) {
	return u.repo.HandleRequestAction(ctx, reqID, action, collectorID, zoneUUIDs, jailed)
}
