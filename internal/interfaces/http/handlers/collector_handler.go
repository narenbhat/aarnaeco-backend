package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/application/usecases"
	"github.com/naren/b2b-backend/pkg/response"
	"gorm.io/gorm"
)

type CollectorHandler struct {
	useCase usecases.CollectorUseCase
}

func NewCollectorHandler(useCase usecases.CollectorUseCase) *CollectorHandler {
	return &CollectorHandler{useCase: useCase}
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

	var req usecases.CreateShiftDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	shift, err := h.useCase.CreateShift(c.Request.Context(), collectorID, req)
	if err != nil {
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

	shift, err := h.useCase.GetActiveShift(c.Request.Context(), collectorID)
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

	shift, err := h.useCase.EndShift(c.Request.Context(), collectorID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "No active shift found to end")
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Shift ended successfully", shift)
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

	var req usecases.ReportIssueDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}
	if req.PickupRequestID == "" || req.Category == "" {
		response.BadRequest(c, "Missing required fields", nil)
		return
	}

	issue, err := h.useCase.ReportIssue(c.Request.Context(), collectorID, req)
	if err != nil {
		if err.Error() == "invalid pickup request ID format" {
			response.BadRequest(c, "Invalid pickup request ID format", nil)
			return
		}
		response.InternalServerError(c, err.Error())
		return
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

	if err := h.useCase.UpdateLocation(c.Request.Context(), collectorID, req.Latitude, req.Longitude, req.PickupID); err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Collector location updated successfully", nil)
}

func (h *CollectorHandler) ListTanks(c *gin.Context) {
	tanks, err := h.useCase.ListTanks(c.Request.Context())
	if err != nil {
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

	depositedVolume, newTankVolume, err := h.useCase.DepositOil(c.Request.Context(), collectorID, tankUUID, req.Volume)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "Tank not found")
			return
		}
		if err.Error() == "volume must be greater than zero" || err.Error() == "selected tank does not have enough capacity" || err.Error() == "no completed undeposited oil found to deposit" {
			response.BadRequest(c, err.Error(), nil)
			return
		}
		response.InternalServerError(c, "Transaction failed: "+err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Oil deposited successfully", map[string]interface{}{
		"deposited_volume": depositedVolume,
		"new_tank_volume":  newTankVolume,
	})
}
