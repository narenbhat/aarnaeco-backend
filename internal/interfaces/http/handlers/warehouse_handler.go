package handlers

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/pkg/response"
	"gorm.io/gorm"
)

type WarehouseHandler struct {
	db *gorm.DB
}

func NewWarehouseHandler(db *gorm.DB) *WarehouseHandler {
	return &WarehouseHandler{db: db}
}

type WeighInRequest struct {
	PickupRequestID string   `json:"pickup_request_id" binding:"required"`
	ScaleReading    float64  `json:"scale_reading" binding:"required"`
	ScalePhotoURL   string   `json:"scale_photo_url"`
	IsQASpotChecked bool     `json:"is_qa_spot_checked"`
	FFA             *float64 `json:"ffa"`
	Moisture        *float64 `json:"moisture"`
	Grade           string   `json:"grade"`
	TankID          string   `json:"tank_id"`
}

func (h *WarehouseHandler) WeighIn(c *gin.Context) {
	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}
	warehouseAdminID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	var req WeighInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	pickupUUID, err := uuid.Parse(req.PickupRequestID)
	if err != nil {
		response.BadRequest(c, "Invalid pickup request ID format", nil)
		return
	}

	var pr entities.PickupRequest
	if err := h.db.First(&pr, "id = ?", pickupUUID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "Pickup request not found")
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	var expectedVolume float64
	if pr.ActualVolume != nil {
		expectedVolume = *pr.ActualVolume
	} else {
		expectedVolume = pr.EstimatedVolume
	}

	discrepancyPct := 0.0
	if expectedVolume > 0 {
		discrepancyPct = math.Abs(req.ScaleReading-expectedVolume) / expectedVolume * 100
	}

	isFlagged := discrepancyPct > 5.0
	status := "ACCEPTED"
	if isFlagged {
		status = "FLAGGED"
	}

	var tankUUID *uuid.UUID
	if req.TankID != "" {
		parsed, err := uuid.Parse(req.TankID)
		if err == nil {
			tankUUID = &parsed
		}
	}

	err = h.db.Transaction(func(tx *gorm.DB) error {
		delivery := entities.InboundDelivery{
			PickupRequestID: pickupUUID,
			CollectorID:     pr.DonorID, // fallback to donor/collector
			WarehouseID:     warehouseAdminID,
			ExpectedVolume:  expectedVolume,
			ScaleReading:    req.ScaleReading,
			DiscrepancyPct:  discrepancyPct,
			IsFlagged:       isFlagged,
			ScalePhotoURL:   req.ScalePhotoURL,
			IsQASpotChecked: req.IsQASpotChecked,
			FFA:             req.FFA,
			Moisture:        req.Moisture,
			Grade:           req.Grade,
			Status:          status,
			TankID:          tankUUID,
		}

		if pr.CollectorID != nil {
			delivery.CollectorID = *pr.CollectorID
		}

		if err := tx.Create(&delivery).Error; err != nil {
			return err
		}

		pr.Status = "COMPLETED"
		pr.Discharged = true
		if err := tx.Save(&pr).Error; err != nil {
			return err
		}

		if tankUUID != nil && !isFlagged {
			var tank entities.Tank
			if err := tx.First(&tank, "id = ?", *tankUUID).Error; err == nil {
				newVolume := tank.CurrentVolume + req.ScaleReading
				if newVolume <= tank.Capacity {
					tx.Model(&tank).Update("current_volume", newVolume)
				}
			}
		}

		return nil
	})

	if err != nil {
		response.InternalServerError(c, "Transaction failed: "+err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Weigh-in processed successfully", gin.H{
		"is_flagged":      isFlagged,
		"discrepancy_pct": discrepancyPct,
		"status":          status,
	})
}

type RejectRequest struct {
	InboundID        string  `json:"inbound_id" binding:"required"`
	CollectorID      string  `json:"collector_id" binding:"required"`
	FFA              float64 `json:"ffa"`
	Moisture         float64 `json:"moisture"`
	Contaminants     string  `json:"contaminants"`
	PhotoEvidenceURL string  `json:"photo_evidence_url"`
	Disposition      string  `json:"disposition"`
}

func (h *WarehouseHandler) RejectDelivery(c *gin.Context) {
	var req RejectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	inboundUUID, err := uuid.Parse(req.InboundID)
	if err != nil {
		response.BadRequest(c, "Invalid inbound ID format", nil)
		return
	}

	collectorUUID, err := uuid.Parse(req.CollectorID)
	if err != nil {
		response.BadRequest(c, "Invalid collector ID format", nil)
		return
	}

	log := entities.RejectionLog{
		InboundID:        inboundUUID,
		CollectorID:      collectorUUID,
		FFA:              req.FFA,
		Moisture:         req.Moisture,
		Contaminants:     req.Contaminants,
		PhotoEvidenceURL: req.PhotoEvidenceURL,
		Disposition:      req.Disposition,
	}

	if err := h.db.Create(&log).Error; err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Delivery rejection logged successfully", log)
}

type CreateManifestRequest struct {
	DestinationCompany string  `json:"destination_company" binding:"required"`
	DestinationAddress string  `json:"destination_address" binding:"required"`
	Grade              string  `json:"grade" binding:"required"`
	VolumeLiters       float64 `json:"volume_liters" binding:"required"`
	VehicleNumber      string  `json:"vehicle_number" binding:"required"`
	DriverName         string  `json:"driver_name" binding:"required"`
	DriverLicense      string  `json:"driver_license" binding:"required"`
	SealNumber         string  `json:"seal_number" binding:"required"`
	TankID             string  `json:"tank_id" binding:"required"`
}

func (h *WarehouseHandler) CreateManifest(c *gin.Context) {
	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}
	warehouseAdminID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	var req CreateManifestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	tankUUID, err := uuid.Parse(req.TankID)
	if err != nil {
		response.BadRequest(c, "Invalid tank ID format", nil)
		return
	}

	var tank entities.Tank
	if err := h.db.First(&tank, "id = ?", tankUUID).Error; err != nil {
		response.NotFound(c, "Tank not found")
		return
	}

	if tank.CurrentVolume < req.VolumeLiters {
		response.BadRequest(c, "Insufficient volume in tank for dispatch", nil)
		return
	}

	manifestNum := fmt.Sprintf("M-Form10-%d", time.Now().UnixNano())

	err = h.db.Transaction(func(tx *gorm.DB) error {
		newVol := tank.CurrentVolume - req.VolumeLiters
		if err := tx.Model(&tank).Update("current_volume", newVol).Error; err != nil {
			return err
		}

		manifest := entities.OutboundManifest{
			ManifestNumber:     manifestNum,
			SourceWarehouseID:  warehouseAdminID,
			DestinationCompany: req.DestinationCompany,
			DestinationAddress: req.DestinationAddress,
			Grade:              req.Grade,
			VolumeLiters:       req.VolumeLiters,
			WeightKg:           req.VolumeLiters * 0.92,
			VehicleNumber:      req.VehicleNumber,
			DriverName:         req.DriverName,
			DriverLicense:      req.DriverLicense,
			SealNumber:         req.SealNumber,
			DigitalSignature:   "SIGNED-WH-ADMIN-" + warehouseAdminID.String(),
		}

		if err := tx.Create(&manifest).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		response.InternalServerError(c, "Failed to create manifest: "+err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Form 10 manifest generated successfully", manifestNum)
}

func (h *WarehouseHandler) ListManifests(c *gin.Context) {
	var list []entities.OutboundManifest
	if err := h.db.Order("created_at desc").Find(&list).Error; err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Outbound manifests list retrieved successfully", list)
}

type ReconciliationRequest struct {
	TankID         string  `json:"tank_id" binding:"required"`
	PhysicalVolume float64 `json:"physical_volume" binding:"required"`
}

func (h *WarehouseHandler) SubmitReconciliation(c *gin.Context) {
	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}
	operatorID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	var req ReconciliationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	tankUUID, err := uuid.Parse(req.TankID)
	if err != nil {
		response.BadRequest(c, "Invalid tank ID format", nil)
		return
	}

	var tank entities.Tank
	if err := h.db.First(&tank, "id = ?", tankUUID).Error; err != nil {
		response.NotFound(c, "Tank not found")
		return
	}

	varianceLiters := req.PhysicalVolume - tank.CurrentVolume
	variancePct := 0.0
	if tank.CurrentVolume > 0 {
		variancePct = (varianceLiters / tank.CurrentVolume) * 100
	}

	status := "WITHIN_TOLERANCE"
	if math.Abs(variancePct) > 1.0 {
		status = "DISCREPANCY_FLAGGED"
	}

	recon := entities.StockReconciliation{
		WarehouseID:    tank.WarehouseID,
		TankID:         tankUUID,
		SystemVolume:   tank.CurrentVolume,
		PhysicalVolume: req.PhysicalVolume,
		VarianceLiters: varianceLiters,
		VariancePct:    variancePct,
		Status:         status,
		OperatorID:     operatorID,
	}

	if err := h.db.Create(&recon).Error; err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Reconciliation submitted successfully", recon)
}

func (h *WarehouseHandler) ListReconciliations(c *gin.Context) {
	var list []entities.StockReconciliation
	if err := h.db.Order("created_at desc").Find(&list).Error; err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Reconciliation list retrieved successfully", list)
}

type EmergencyRequest struct {
	Type        string `json:"type" binding:"required"`
	Description string `json:"description"`
	ActionTaken string `json:"action_taken"`
}

func (h *WarehouseHandler) LogEmergency(c *gin.Context) {
	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}
	reporterID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	var req EmergencyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	incident := entities.EmergencyIncident{
		WarehouseID: reporterID,
		Type:        req.Type,
		Description: req.Description,
		ReporterID:  reporterID,
		ActionTaken: req.ActionTaken,
	}

	if err := h.db.Create(&incident).Error; err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Emergency logged successfully", incident)
}

type TransferRequest struct {
	SourceTankID  string  `json:"source_tank_id" binding:"required"`
	DestTankID    string  `json:"dest_tank_id" binding:"required"`
	VolumeLiters  float64 `json:"volume_liters" binding:"required"`
	VehicleNumber string  `json:"vehicle_number" binding:"required"`
	DriverName    string  `json:"driver_name" binding:"required"`
	Status        string  `json:"status"`
}

func (h *WarehouseHandler) SubmitTransfer(c *gin.Context) {
	var req TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	sourceUUID, err := uuid.Parse(req.SourceTankID)
	if err != nil {
		response.BadRequest(c, "Invalid source tank ID format", nil)
		return
	}

	destUUID, err := uuid.Parse(req.DestTankID)
	if err != nil {
		response.BadRequest(c, "Invalid destination tank ID format", nil)
		return
	}

	var srcTank, destTank entities.Tank
	if err := h.db.First(&srcTank, "id = ?", sourceUUID).Error; err != nil {
		response.NotFound(c, "Source tank not found")
		return
	}
	if err := h.db.First(&destTank, "id = ?", destUUID).Error; err != nil {
		response.NotFound(c, "Destination tank not found")
		return
	}

	if srcTank.CurrentVolume < req.VolumeLiters {
		response.BadRequest(c, "Insufficient volume in source tank", nil)
		return
	}

	status := "COMPLETED"
	if req.Status != "" {
		status = req.Status
	}

	err = h.db.Transaction(func(tx *gorm.DB) error {
		transfer := entities.InterWarehouseTransfer{
			SourceTankID:  sourceUUID,
			DestTankID:    destUUID,
			VolumeLiters:  req.VolumeLiters,
			VehicleNumber: req.VehicleNumber,
			DriverName:    req.DriverName,
			Status:        status,
		}

		if err := tx.Create(&transfer).Error; err != nil {
			return err
		}

		if status == "COMPLETED" {
			if err := tx.Model(&srcTank).Update("current_volume", srcTank.CurrentVolume-req.VolumeLiters).Error; err != nil {
				return err
			}
			if err := tx.Model(&destTank).Update("current_volume", destTank.CurrentVolume+req.VolumeLiters).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		response.InternalServerError(c, "Transfer transaction failed: "+err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Warehouse transfer submitted successfully", nil)
}

func (h *WarehouseHandler) ListTransfers(c *gin.Context) {
	var list []entities.InterWarehouseTransfer
	if err := h.db.Order("created_at desc").Find(&list).Error; err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Warehouse transfers list retrieved successfully", list)
}

func (h *WarehouseHandler) GetStaff(c *gin.Context) {
	var staff []entities.User
	if err := h.db.Joins("JOIN user_roles ON user_roles.user_id = users.id").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("roles.name IN (?)", []string{"WAREHOUSE_ADMIN", "WAREHOUSE_OPERATOR", "QA_TECHNICIAN"}).
		Find(&staff).Error; err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Staff retrieved successfully", staff)
}

func (h *WarehouseHandler) GetReports(c *gin.Context) {
	// Stub report response
	response.Success(c, http.StatusOK, "Reports retrieved successfully", gin.H{
		"daily_inbound": 500,
		"daily_outbound": 400,
		"active_issues": 2,
	})
}
