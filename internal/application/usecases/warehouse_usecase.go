package usecases

import (
	"context"

	"github.com/naren/b2b-backend/internal/application/dto"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"gorm.io/gorm"
)

type WarehouseUseCase interface {
	WeighIn(ctx context.Context, req dto.WeighInRequest) (*entities.InboundDelivery, error)
	RejectDelivery(ctx context.Context, req dto.RejectRequest) (*entities.RejectionLog, error)
	CreateManifest(ctx context.Context, req dto.CreateManifestRequest) (*entities.OutboundManifest, error)
	ListManifests(ctx context.Context) ([]*entities.OutboundManifest, error)
	SubmitReconciliation(ctx context.Context, req dto.ReconciliationRequest) (*entities.StockReconciliation, error)
	ListReconciliations(ctx context.Context) ([]*entities.StockReconciliation, error)
	LogEmergency(ctx context.Context, req dto.EmergencyRequest) (*entities.EmergencyIncident, error)
	SubmitTransfer(ctx context.Context, req dto.TransferRequest) (*entities.InterWarehouseTransfer, error)
	ListTransfers(ctx context.Context) ([]*entities.InterWarehouseTransfer, error)
}

type warehouseUseCase struct {
	db *gorm.DB
}

func NewWarehouseUseCase(db *gorm.DB) WarehouseUseCase {
	return &warehouseUseCase{db: db}
}

func (u *warehouseUseCase) WeighIn(ctx context.Context, req dto.WeighInRequest) (*entities.InboundDelivery, error) {
	return nil, nil
}
func (u *warehouseUseCase) RejectDelivery(ctx context.Context, req dto.RejectRequest) (*entities.RejectionLog, error) {
	return nil, nil
}
func (u *warehouseUseCase) CreateManifest(ctx context.Context, req dto.CreateManifestRequest) (*entities.OutboundManifest, error) {
	return nil, nil
}
func (u *warehouseUseCase) ListManifests(ctx context.Context) ([]*entities.OutboundManifest, error) {
	return nil, nil
}
func (u *warehouseUseCase) SubmitReconciliation(ctx context.Context, req dto.ReconciliationRequest) (*entities.StockReconciliation, error) {
	return nil, nil
}
func (u *warehouseUseCase) ListReconciliations(ctx context.Context) ([]*entities.StockReconciliation, error) {
	return nil, nil
}
func (u *warehouseUseCase) LogEmergency(ctx context.Context, req dto.EmergencyRequest) (*entities.EmergencyIncident, error) {
	return nil, nil
}
func (u *warehouseUseCase) SubmitTransfer(ctx context.Context, req dto.TransferRequest) (*entities.InterWarehouseTransfer, error) {
	return nil, nil
}
func (u *warehouseUseCase) ListTransfers(ctx context.Context) ([]*entities.InterWarehouseTransfer, error) {
	return nil, nil
}
