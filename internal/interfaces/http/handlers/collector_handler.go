package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/internal/infrastructure/pubsub"
	"github.com/naren/b2b-backend/pkg/response"
	"gorm.io/gorm"
)

type CollectorHandler struct {
	db     *gorm.DB
	broker *pubsub.LocationBroker
}

func NewCollectorHandler(db *gorm.DB, broker *pubsub.LocationBroker) *CollectorHandler {
	return &CollectorHandler{db: db, broker: broker}
}

type CreateShiftRequest struct {
	ScaleCalibrated  bool `json:"scale_calibrated"`
	TestStripsQty    int  `json:"test_strips_qty"`
	ContainersLoaded bool `json:"containers_loaded"`
	SafetyGearOK     bool `json:"safety_gear_ok"`
	FuelOK           bool `json:"fuel_ok"`
	BatteryOK        bool `json:"battery_ok"`
}

func (h *CollectorHandler) CreateShift(c *gin.Context) {
	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}
	collectorID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	// End any active shift first
	var active entities.CollectorShift
	if err := h.db.Where("collector_id = ? AND ended_at IS NULL", collectorID).First(&active).Error; err == nil {
		now := time.Now()
		active.EndedAt = &now
		h.db.Save(&active)
	}

	var req CreateShiftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	shift := entities.CollectorShift{
		CollectorID:      collectorID,
		ScaleCalibrated:  req.ScaleCalibrated,
		TestStripsQty:    req.TestStripsQty,
		ContainersLoaded: req.ContainersLoaded,
		SafetyGearOK:     req.SafetyGearOK,
		FuelOK:           req.FuelOK,
		BatteryOK:        req.BatteryOK,
		StartedAt:        time.Now(),
	}

	if err := h.db.Create(&shift).Error; err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Shift checklist submitted successfully", shift)
}

func (h *CollectorHandler) GetActiveShift(c *gin.Context) {
	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}
	collectorID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	var shift entities.CollectorShift
	err := h.db.Where("collector_id = ? AND ended_at IS NULL", collectorID).First(&shift).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Success(c, http.StatusOK, "No active shift", nil)
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Active shift retrieved successfully", shift)
}

func (h *CollectorHandler) EndShift(c *gin.Context) {
	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}
	collectorID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	var shift entities.CollectorShift
	err := h.db.Where("collector_id = ? AND ended_at IS NULL", collectorID).First(&shift).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "No active shift found to end")
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	now := time.Now()
	shift.EndedAt = &now
	if err := h.db.Save(&shift).Error; err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Shift ended successfully", shift)
}

type ReportIssueRequest struct {
	PickupRequestID string  `json:"pickup_request_id" binding:"required"`
	Category        string  `json:"category" binding:"required"`
	Description     string  `json:"description"`
	PhotoURL        string  `json:"photo_url"`
	Latitude        float64 `json:"latitude"`
	Longitude       float64 `json:"longitude"`
}

func (h *CollectorHandler) ReportIssue(c *gin.Context) {
	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}
	collectorID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	var req ReportIssueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	pickupUUID, err := uuid.Parse(req.PickupRequestID)
	if err != nil {
		response.BadRequest(c, "Invalid pickup request ID format", nil)
		return
	}

	issue := entities.CollectorIssue{
		PickupRequestID: pickupUUID,
		CollectorID:     collectorID,
		Category:        req.Category,
		Description:     req.Description,
		PhotoURL:        req.PhotoURL,
		Latitude:        req.Latitude,
		Longitude:       req.Longitude,
	}

	if err := h.db.Create(&issue).Error; err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	// Update pickup request status if contamined or reassign needed
	var pr entities.PickupRequest
	if err := h.db.First(&pr, "id = ?", pickupUUID).Error; err == nil {
		if req.Category == "Contaminated Oil" {
			pr.Status = "DISPUTED"
			h.db.Save(&pr)
		}
	}

	response.Success(c, http.StatusCreated, "Issue reported successfully", issue)
}

type UpdateLocationRequest struct {
	Latitude  float64 `json:"latitude" binding:"required"`
	Longitude float64 `json:"longitude" binding:"required"`
	PickupID  string  `json:"pickup_id"`
}

func (h *CollectorHandler) UpdateLocation(c *gin.Context) {
	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}
	collectorID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	var req UpdateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	err := h.db.Model(&entities.User{}).Where("id = ?", collectorID).Updates(map[string]interface{}{
		"current_latitude":  req.Latitude,
		"current_longitude": req.Longitude,
	}).Error

	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	// Persist history and publish to real-time subscribers if pickup_id is supplied
	if req.PickupID != "" {
		pickupUUID, err := uuid.Parse(req.PickupID)
		if err == nil {
			// 1. Save location log
			logEntry := entities.CollectorLocation{
				CollectorID: collectorID,
				PickupID:    pickupUUID,
				Latitude:    req.Latitude,
				Longitude:   req.Longitude,
			}
			_ = h.db.Create(&logEntry).Error

			// 2. Publish real-time coordinates
			h.broker.Publish(req.PickupID, map[string]interface{}{
				"latitude":  req.Latitude,
				"longitude": req.Longitude,
				"timestamp": time.Now().Format(time.RFC3339),
			})
		}
	}

	response.Success(c, http.StatusOK, "Collector location updated successfully", nil)
}

func (h *CollectorHandler) ListTanks(c *gin.Context) {
	var tanks []entities.Tank
	if err := h.db.Find(&tanks).Error; err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Tanks retrieved successfully", tanks)
}

type DepositOilRequest struct {
	TankID string  `json:"tank_id" binding:"required"`
	Volume float64 `json:"volume" binding:"required"`
}

func (h *CollectorHandler) DepositOil(c *gin.Context) {
	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}
	collectorID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	var req DepositOilRequest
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
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "Tank not found")
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	// Verify enough capacity
	if req.Volume <= 0 {
		response.BadRequest(c, "Volume must be greater than zero", nil)
		return
	}
	if tank.Capacity-tank.CurrentVolume < req.Volume {
		response.BadRequest(c, "Selected tank does not have enough capacity", nil)
		return
	}

	// Calculate undeposited volume for this collector from COMPLETED pickup requests
	var totalVolume float64
	err = h.db.Model(&entities.PickupRequest{}).
		Where("collector_id = ? AND status = 'COMPLETED' AND discharged = false", collectorID).
		Select("COALESCE(SUM(actual_volume), 0)").
		Scan(&totalVolume).Error
	if err != nil {
		response.InternalServerError(c, "Failed to calculate collected volume: "+err.Error())
		return
	}

	if totalVolume <= 0 {
		response.BadRequest(c, "No completed undeposited oil found to deposit", nil)
		return
	}

	// Execute transaction
	err = h.db.Transaction(func(tx *gorm.DB) error {
		// Update tank volume
		newVolume := tank.CurrentVolume + totalVolume
		if err := tx.Model(&tank).Update("current_volume", newVolume).Error; err != nil {
			return err
		}

		// Update pickup requests to discharged = true
		if err := tx.Model(&entities.PickupRequest{}).
			Where("collector_id = ? AND status = 'COMPLETED' AND discharged = false", collectorID).
			Update("discharged", true).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		response.InternalServerError(c, "Transaction failed: "+err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Oil deposited successfully", map[string]interface{}{
		"deposited_volume": totalVolume,
		"new_tank_volume":  tank.CurrentVolume + totalVolume,
	})
}
