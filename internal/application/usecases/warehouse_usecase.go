package usecases

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/internal/domain/repositories"
)

type WeighInDTO struct {
	PickupRequestID string   `json:"pickup_request_id"`
	ScaleReading    float64  `json:"scale_reading"`
	ScalePhotoURL   string   `json:"scale_photo_url"`
	IsQASpotChecked bool     `json:"is_qa_spot_checked"`
	FFA             *float64 `json:"ffa"`
	Moisture        *float64 `json:"moisture"`
	Grade           string   `json:"grade"`
	TankID          string   `json:"tank_id"`
}

type RejectDTO struct {
	InboundID        string  `json:"inbound_id"`
	CollectorID      string  `json:"collector_id"`
	FFA              float64 `json:"ffa"`
	Moisture         float64 `json:"moisture"`
	Contaminants     string  `json:"contaminants"`
	PhotoEvidenceURL string  `json:"photo_evidence_url"`
	Disposition      string  `json:"disposition"`
}

type CreateManifestDTO struct {
	DestinationCompany string  `json:"destination_company"`
	DestinationAddress string  `json:"destination_address"`
	Grade              string  `json:"grade"`
	VolumeLiters       float64 `json:"volume_liters"`
	VehicleNumber      string  `json:"vehicle_number"`
	DriverName         string  `json:"driver_name"`
	DriverLicense      string  `json:"driver_license"`
	SealNumber         string  `json:"seal_number"`
	TankID             string  `json:"tank_id"`
}

type ReconciliationDTO struct {
	TankID         string  `json:"tank_id"`
	PhysicalVolume float64 `json:"physical_volume"`
}

type EmergencyDTO struct {
	Type        string `json:"type"`
	Description string `json:"description"`
	ActionTaken string `json:"action_taken"`
}

type TransferDTO struct {
	SourceTankID  string  `json:"source_tank_id"`
	DestTankID    string  `json:"dest_tank_id"`
	VolumeLiters  float64 `json:"volume_liters"`
	VehicleNumber string  `json:"vehicle_number"`
	DriverName    string  `json:"driver_name"`
	Status        string  `json:"status"`
}

type WarehouseUseCase interface {
	WeighIn(ctx context.Context, warehouseAdminID uuid.UUID, dto WeighInDTO) (*entities.InboundDelivery, error)
	RejectDelivery(ctx context.Context, dto RejectDTO) (*entities.RejectionLog, error)
	CreateManifest(ctx context.Context, warehouseAdminID uuid.UUID, dto CreateManifestDTO) (string, error)
	ListManifests(ctx context.Context) ([]entities.OutboundManifest, error)
	SubmitReconciliation(ctx context.Context, operatorID uuid.UUID, dto ReconciliationDTO) (*entities.StockReconciliation, error)
	ListReconciliations(ctx context.Context) ([]entities.StockReconciliation, error)
	LogEmergency(ctx context.Context, reporterID uuid.UUID, dto EmergencyDTO) (*entities.EmergencyIncident, error)
	SubmitTransfer(ctx context.Context, dto TransferDTO) error
	ListTransfers(ctx context.Context) ([]entities.InterWarehouseTransfer, error)
	GetStaff(ctx context.Context) ([]entities.User, error)
	GetReports(ctx context.Context) (map[string]interface{}, error)
}

type warehouseUseCase struct {
	warehouseRepo repositories.WarehouseRepository
	tankRepo      repositories.TankRepository
}

func NewWarehouseUseCase(warehouseRepo repositories.WarehouseRepository, tankRepo repositories.TankRepository) WarehouseUseCase {
	return &warehouseUseCase{
		warehouseRepo: warehouseRepo,
		tankRepo:      tankRepo,
	}
}

func (u *warehouseUseCase) WeighIn(ctx context.Context, warehouseAdminID uuid.UUID, dto WeighInDTO) (*entities.InboundDelivery, error) {
	pickupUUID, err := uuid.Parse(dto.PickupRequestID)
	if err != nil {
		return nil, errors.New("invalid pickup request ID format")
	}

	pr, err := u.warehouseRepo.GetPickupRequest(ctx, pickupUUID)
	if err != nil {
		return nil, err
	}

	var expectedVolume float64
	if pr.ActualVolume != nil {
		expectedVolume = *pr.ActualVolume
	} else {
		expectedVolume = pr.EstimatedVolume
	}

	discrepancyPct := 0.0
	if expectedVolume > 0 {
		discrepancyPct = math.Abs(dto.ScaleReading-expectedVolume) / expectedVolume * 100
	}

	isFlagged := discrepancyPct > 5.0
	status := "ACCEPTED"
	if isFlagged {
		status = "FLAGGED"
	}

	var tankUUID *uuid.UUID
	if dto.TankID != "" {
		parsed, err := uuid.Parse(dto.TankID)
		if err == nil {
			tankUUID = &parsed
		}
	}

	delivery := &entities.InboundDelivery{
		PickupRequestID: pickupUUID,
		CollectorID:     pr.DonorID, // fallback
		WarehouseID:     warehouseAdminID,
		ExpectedVolume:  expectedVolume,
		ScaleReading:    dto.ScaleReading,
		DiscrepancyPct:  discrepancyPct,
		IsFlagged:       isFlagged,
		ScalePhotoURL:   dto.ScalePhotoURL,
		IsQASpotChecked: dto.IsQASpotChecked,
		FFA:             dto.FFA,
		Moisture:        dto.Moisture,
		Grade:           dto.Grade,
		Status:          status,
		TankID:          tankUUID,
	}
	if pr.CollectorID != nil {
		delivery.CollectorID = *pr.CollectorID
	}

	if err := u.warehouseRepo.WeighInTransaction(ctx, delivery, tankUUID); err != nil {
		return nil, err
	}

	return delivery, nil
}

func (u *warehouseUseCase) RejectDelivery(ctx context.Context, dto RejectDTO) (*entities.RejectionLog, error) {
	inboundUUID, err := uuid.Parse(dto.InboundID)
	if err != nil {
		return nil, errors.New("invalid inbound ID format")
	}

	collectorUUID, err := uuid.Parse(dto.CollectorID)
	if err != nil {
		return nil, errors.New("invalid collector ID format")
	}

	log := &entities.RejectionLog{
		InboundID:        inboundUUID,
		CollectorID:      collectorUUID,
		FFA:              dto.FFA,
		Moisture:         dto.Moisture,
		Contaminants:     dto.Contaminants,
		PhotoEvidenceURL: dto.PhotoEvidenceURL,
		Disposition:      dto.Disposition,
	}

	if err := u.warehouseRepo.CreateRejectionLog(ctx, log); err != nil {
		return nil, err
	}

	return log, nil
}

func (u *warehouseUseCase) CreateManifest(ctx context.Context, warehouseAdminID uuid.UUID, dto CreateManifestDTO) (string, error) {
	tankUUID, err := uuid.Parse(dto.TankID)
	if err != nil {
		return "", errors.New("invalid tank ID format")
	}

	tank, err := u.tankRepo.FindByID(ctx, tankUUID)
	if err != nil {
		return "", errors.New("tank not found")
	}

	if tank.CurrentVolume < dto.VolumeLiters {
		return "", errors.New("insufficient volume in tank for dispatch")
	}

	manifestNum := fmt.Sprintf("M-Form10-%d", time.Now().UnixNano())

	manifest := &entities.OutboundManifest{
		ManifestNumber:     manifestNum,
		SourceWarehouseID:  warehouseAdminID,
		DestinationCompany: dto.DestinationCompany,
		DestinationAddress: dto.DestinationAddress,
		Grade:              dto.Grade,
		VolumeLiters:       dto.VolumeLiters,
		WeightKg:           dto.VolumeLiters * 0.92,
		VehicleNumber:      dto.VehicleNumber,
		DriverName:         dto.DriverName,
		DriverLicense:      dto.DriverLicense,
		SealNumber:         dto.SealNumber,
		DigitalSignature:   "SIGNED-WH-ADMIN-" + warehouseAdminID.String(),
	}

	if err := u.warehouseRepo.CreateManifestTransaction(ctx, manifest, tankUUID); err != nil {
		return "", err
	}

	return manifestNum, nil
}

func (u *warehouseUseCase) ListManifests(ctx context.Context) ([]entities.OutboundManifest, error) {
	return u.warehouseRepo.ListManifests(ctx)
}

func (u *warehouseUseCase) SubmitReconciliation(ctx context.Context, operatorID uuid.UUID, dto ReconciliationDTO) (*entities.StockReconciliation, error) {
	tankUUID, err := uuid.Parse(dto.TankID)
	if err != nil {
		return nil, errors.New("invalid tank ID format")
	}

	tank, err := u.tankRepo.FindByID(ctx, tankUUID)
	if err != nil {
		return nil, errors.New("tank not found")
	}

	varianceLiters := dto.PhysicalVolume - tank.CurrentVolume
	variancePct := 0.0
	if tank.CurrentVolume > 0 {
		variancePct = (varianceLiters / tank.CurrentVolume) * 100
	}

	status := "WITHIN_TOLERANCE"
	if math.Abs(variancePct) > 1.0 {
		status = "DISCREPANCY_FLAGGED"
	}

	recon := &entities.StockReconciliation{
		WarehouseID:    tank.WarehouseID,
		TankID:         tankUUID,
		SystemVolume:   tank.CurrentVolume,
		PhysicalVolume: dto.PhysicalVolume,
		VarianceLiters: varianceLiters,
		VariancePct:    variancePct,
		Status:         status,
		OperatorID:     operatorID,
	}

	if err := u.warehouseRepo.CreateReconciliation(ctx, recon); err != nil {
		return nil, err
	}

	return recon, nil
}

func (u *warehouseUseCase) ListReconciliations(ctx context.Context) ([]entities.StockReconciliation, error) {
	return u.warehouseRepo.ListReconciliations(ctx)
}

func (u *warehouseUseCase) LogEmergency(ctx context.Context, reporterID uuid.UUID, dto EmergencyDTO) (*entities.EmergencyIncident, error) {
	incident := &entities.EmergencyIncident{
		WarehouseID: reporterID, // Using reporterID as WarehouseID as per original code
		Type:        dto.Type,
		Description: dto.Description,
		ReporterID:  reporterID,
		ActionTaken: dto.ActionTaken,
	}

	if err := u.warehouseRepo.CreateEmergencyIncident(ctx, incident); err != nil {
		return nil, err
	}

	return incident, nil
}

func (u *warehouseUseCase) SubmitTransfer(ctx context.Context, dto TransferDTO) error {
	sourceUUID, err := uuid.Parse(dto.SourceTankID)
	if err != nil {
		return errors.New("invalid source tank ID format")
	}

	destUUID, err := uuid.Parse(dto.DestTankID)
	if err != nil {
		return errors.New("invalid destination tank ID format")
	}

	srcTank, err := u.tankRepo.FindByID(ctx, sourceUUID)
	if err != nil {
		return errors.New("source tank not found")
	}

	_, err = u.tankRepo.FindByID(ctx, destUUID)
	if err != nil {
		return errors.New("destination tank not found")
	}

	if srcTank.CurrentVolume < dto.VolumeLiters {
		return errors.New("insufficient volume in source tank")
	}

	status := "COMPLETED"
	if dto.Status != "" {
		status = dto.Status
	}

	transfer := &entities.InterWarehouseTransfer{
		SourceTankID:  sourceUUID,
		DestTankID:    destUUID,
		VolumeLiters:  dto.VolumeLiters,
		VehicleNumber: dto.VehicleNumber,
		DriverName:    dto.DriverName,
		Status:        status,
	}

	return u.warehouseRepo.TransferTransaction(ctx, transfer)
}

func (u *warehouseUseCase) ListTransfers(ctx context.Context) ([]entities.InterWarehouseTransfer, error) {
	return u.warehouseRepo.ListTransfers(ctx)
}

func (u *warehouseUseCase) GetStaff(ctx context.Context) ([]entities.User, error) {
	return u.warehouseRepo.GetStaff(ctx)
}

func (u *warehouseUseCase) GetReports(ctx context.Context) (map[string]interface{}, error) {
	return map[string]interface{}{
		"daily_inbound":  500,
		"daily_outbound": 400,
		"active_issues":  2,
	}, nil
}
