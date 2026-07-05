package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
)

type UserRepository interface {
	Create(ctx context.Context, user *entities.User) error
	Update(ctx context.Context, user *entities.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.User, error)
	FindByEmail(ctx context.Context, email string) (*entities.User, error)
	FindByVerificationToken(ctx context.Context, token string) (*entities.User, error)
	FindByResetPasswordToken(ctx context.Context, token string) (*entities.User, error)
	FindAll(ctx context.Context, page, limit int, sortBy, order, search, filter string) ([]*entities.User, int64, error)
	FindZonesByIDs(ctx context.Context, ids []uuid.UUID) ([]entities.ZoneConfig, error)
	FindAllZones(ctx context.Context) ([]entities.ZoneConfig, error)
}

type RoleRepository interface {
	Create(ctx context.Context, role *entities.Role) error
	Update(ctx context.Context, role *entities.Role) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Role, error)
	FindByName(ctx context.Context, name string) (*entities.Role, error)
	FindAll(ctx context.Context) ([]*entities.Role, error)
	AssignRole(ctx context.Context, userID, roleID uuid.UUID) error
	RemoveRole(ctx context.Context, userID, roleID uuid.UUID) error
}

type PermissionRepository interface {
	Create(ctx context.Context, perm *entities.Permission) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Permission, error)
	FindByName(ctx context.Context, name string) (*entities.Permission, error)
	FindAll(ctx context.Context) ([]*entities.Permission, error)
	AssignPermissionToRole(ctx context.Context, roleID, permID uuid.UUID) error
}

type RefreshTokenRepository interface {
	Create(ctx context.Context, token *entities.RefreshToken) error
	FindByToken(ctx context.Context, token string) (*entities.RefreshToken, error)
	Revoke(ctx context.Context, token string) error
	RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error
}

type AuditLogRepository interface {
	Create(ctx context.Context, log *entities.AuditLog) error
	FindAll(ctx context.Context, page, limit int) ([]*entities.AuditLog, int64, error)
}

type PickupRequestRepository interface {
	Create(ctx context.Context, req *entities.PickupRequest) error
	Update(ctx context.Context, req *entities.PickupRequest) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.PickupRequest, error)
	FindByDonorID(ctx context.Context, donorID uuid.UUID, page, limit int) ([]*entities.PickupRequest, int64, error)
	FindCompletedByDonorID(ctx context.Context, donorID uuid.UUID) ([]*entities.PickupRequest, error)
	FindByCollectorID(ctx context.Context, collectorID uuid.UUID) ([]*entities.PickupRequest, error)
	FindAll(ctx context.Context, page, limit int, status string) ([]*entities.PickupRequest, int64, error)
	FindByZoneIDs(ctx context.Context, zoneIDs []uuid.UUID, page, limit int, status string) ([]*entities.PickupRequest, int64, error)
	FindByCollectorOrZonePending(ctx context.Context, collectorID uuid.UUID, zoneIDs []uuid.UUID, page, limit int, status string) ([]*entities.PickupRequest, int64, error)
	FindAllPricingConfigs(ctx context.Context) ([]*entities.PricingConfig, error)
	UpdatePricingConfig(ctx context.Context, config *entities.PricingConfig) error
}

type TankRepository interface {
	Create(ctx context.Context, tank *entities.Tank) error
	Update(ctx context.Context, tank *entities.Tank) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Tank, error)
	FindAll(ctx context.Context) ([]*entities.Tank, error)
}

type AuctionLotRepository interface {
	Create(ctx context.Context, lot *entities.AuctionLot) error
	Update(ctx context.Context, lot *entities.AuctionLot) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.AuctionLot, error)
	FindAll(ctx context.Context, status string) ([]*entities.AuctionLot, error)
	CreateBid(ctx context.Context, bid *entities.Bid) error
	FindBidsByLotID(ctx context.Context, lotID uuid.UUID) ([]*entities.Bid, error)
}

type RankRow struct {
	DonorID     uuid.UUID
	TotalVolume float64
}

type LeaderboardRow struct {
	ID          uuid.UUID
	FirstName   string
	LastName    string
	City        string
	TotalVolume float64
}

type StreamRawRow struct {
	ID           uuid.UUID
	ActualVolume float64
	UpdatedAt    time.Time
	FirstName    string
	LastName     string
}

type CommunityRepository interface {
	GetRankRows(ctx context.Context, city string) ([]RankRow, error)
	GetLeaderboard(ctx context.Context, city string, limit int) ([]LeaderboardRow, error)
	GetStream(ctx context.Context, city string, limit int) ([]StreamRawRow, error)
}

type CollectorRepository interface {
	EndActiveShift(ctx context.Context, collectorID uuid.UUID) error
	CreateShift(ctx context.Context, shift *entities.CollectorShift) error
	GetActiveShift(ctx context.Context, collectorID uuid.UUID) (*entities.CollectorShift, error)
	CreateIssue(ctx context.Context, issue *entities.CollectorIssue) error
	UpdatePickupStatus(ctx context.Context, pickupID uuid.UUID, status string) error
	UpdateCollectorLocation(ctx context.Context, collectorID uuid.UUID, lat, lon float64) error
	CreateLocationLog(ctx context.Context, log *entities.CollectorLocation) error
	GetUndepositedVolume(ctx context.Context, collectorID uuid.UUID) (float64, error)
	DepositOilTransaction(ctx context.Context, collectorID uuid.UUID, tankID uuid.UUID, addedVolume float64) error
}

type WarehouseRepository interface {
	WeighInTransaction(ctx context.Context, delivery *entities.InboundDelivery, tankUUID *uuid.UUID) error
	CreateRejectionLog(ctx context.Context, log *entities.RejectionLog) error
	CreateManifestTransaction(ctx context.Context, manifest *entities.OutboundManifest, tankID uuid.UUID) error
	ListManifests(ctx context.Context) ([]entities.OutboundManifest, error)
	CreateReconciliation(ctx context.Context, recon *entities.StockReconciliation) error
	ListReconciliations(ctx context.Context) ([]entities.StockReconciliation, error)
	CreateEmergencyIncident(ctx context.Context, incident *entities.EmergencyIncident) error
	TransferTransaction(ctx context.Context, transfer *entities.InterWarehouseTransfer) error
	ListTransfers(ctx context.Context) ([]entities.InterWarehouseTransfer, error)
	GetStaff(ctx context.Context) ([]entities.User, error)
	GetPickupRequest(ctx context.Context, pickupID uuid.UUID) (*entities.PickupRequest, error)
}

type ZoneRepository interface {
	EnsureSeedData(ctx context.Context) error
	GetCollectorsByZones(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.User, error)
	GetDonorsByZones(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.User, error)
	UpdateCollectorKYC(ctx context.Context, colID uuid.UUID, action string) error
	SuspendCollector(ctx context.Context, colID uuid.UUID, suspend bool) error
	GetDisputesByZones(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.Dispute, error)
	GetDisputeByID(ctx context.Context, disputeID uuid.UUID, zoneUUIDs []uuid.UUID, jailed bool) (*entities.Dispute, error)
	ResolveDisputeTransaction(ctx context.Context, disputeID uuid.UUID, action, resolutionNote string, correctedVol float64, zoneUUIDs []uuid.UUID, jailed bool) (*entities.Dispute, error)
	GetZoneConfigs(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.ZoneConfig, error)
	CreateZoneConfig(ctx context.Context, config *entities.ZoneConfig) error
	UpdateZoneConfig(ctx context.Context, config *entities.ZoneConfig) error
	DeleteZoneConfig(ctx context.Context, zoneID uuid.UUID) error
	GetRequestsByZones(ctx context.Context, zoneUUIDs []uuid.UUID, jailed bool) ([]entities.PickupRequest, error)
	BulkApproveRequests(ctx context.Context, reqIDs []string, zoneUUIDs []uuid.UUID, jailed bool) error
	HandleRequestAction(ctx context.Context, reqID uuid.UUID, action string, collectorID *string, zoneUUIDs []uuid.UUID, jailed bool) (*entities.PickupRequest, error)
}

type PayoutRepository interface {
	Create(ctx context.Context, payout *entities.PayoutTransaction) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.PayoutTransaction, error)
	FindAll(ctx context.Context, donorID *uuid.UUID, page, limit int) ([]*entities.PayoutTransaction, int64, error)
	Update(ctx context.Context, payout *entities.PayoutTransaction) error
}
