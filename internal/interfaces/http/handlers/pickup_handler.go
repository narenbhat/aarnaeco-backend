package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/application/dto"
	"github.com/naren/b2b-backend/internal/application/usecases"
	"github.com/naren/b2b-backend/internal/infrastructure/pubsub"
	"github.com/naren/b2b-backend/pkg/response"
	"github.com/naren/b2b-backend/pkg/validator"
)

type PickupHandler struct {
	pickupUseCase usecases.PickupUseCase
	validator     *validator.CustomValidator
	broker        *pubsub.LocationBroker
}

func NewPickupHandler(pickupUseCase usecases.PickupUseCase, validator *validator.CustomValidator, broker *pubsub.LocationBroker) *PickupHandler {
	return &PickupHandler{
		pickupUseCase: pickupUseCase,
		validator:     validator,
		broker:        broker,
	}
}

func (h *PickupHandler) CreatePickupRequest(c *gin.Context) {
	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}
	donorID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	var req dto.CreatePickupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	res, err := h.pickupUseCase.CreatePickupRequest(c.Request.Context(), donorID, req)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Pickup request created successfully", res)
}

func (h *PickupHandler) AssignPickupRequest(c *gin.Context) {
	idStr := c.Param("id")
	pickupID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid pickup request ID format", nil)
		return
	}

	var req dto.AssignPickupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	res, err := h.pickupUseCase.AssignPickupRequest(c.Request.Context(), pickupID, req.CollectorID)
	if err != nil {
		if errors.Is(err, usecases.ErrPickupNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Pickup request assigned successfully", res)
}

func (h *PickupHandler) UpdatePickupStatus(c *gin.Context) {
	idStr := c.Param("id")
	pickupID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid pickup request ID format", nil)
		return
	}

	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}
	userID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	rolesVal, _ := c.Get("Roles")
	roles, _ := rolesVal.([]string)

	var req dto.UpdatePickupStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	res, err := h.pickupUseCase.UpdatePickupStatus(c.Request.Context(), pickupID, userID, roles, req)
	if err != nil {
		if errors.Is(err, usecases.ErrPickupNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Pickup request status updated successfully", res)
}

func (h *PickupHandler) GetPickupByID(c *gin.Context) {
	idStr := c.Param("id")
	pickupID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid pickup request ID format", nil)
		return
	}

	res, err := h.pickupUseCase.GetPickupByID(c.Request.Context(), pickupID)
	if err != nil {
		if errors.Is(err, usecases.ErrPickupNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Pickup request retrieved successfully", res)
}

func (h *PickupHandler) GetPickupRequests(c *gin.Context) {
	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}
	userID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	rolesVal, _ := c.Get("Roles")
	roles, _ := rolesVal.([]string)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := c.Query("status")

	res, total, err := h.pickupUseCase.GetPickupRequests(c.Request.Context(), userID, roles, page, limit, status)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Pickup requests retrieved successfully",
		"data":    res,
		"meta": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

func (h *PickupHandler) StreamTracking(c *gin.Context) {
	idStr := c.Param("id")
	pickupID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid pickup request ID format", nil)
		return
	}

	// Fetch pickup request to verify it exists and get collector details
	pickup, err := h.pickupUseCase.GetPickupByID(c.Request.Context(), pickupID)
	if err != nil {
		response.NotFound(c, "Pickup request not found")
		return
	}

	// Set headers for SSE stream
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Transfer-Encoding", "chunked")

	// Subscribe to broker
	ch := h.broker.Subscribe(idStr)
	defer h.broker.Unsubscribe(idStr, ch)

	// Stream initial location if available in the database
	if pickup.Collector != nil && pickup.Collector.CurrentLatitude != nil && pickup.Collector.CurrentLongitude != nil {
		initialData := map[string]interface{}{
			"latitude":  *pickup.Collector.CurrentLatitude,
			"longitude": *pickup.Collector.CurrentLongitude,
			"timestamp": time.Now().Format(time.RFC3339),
		}
		bytesData, _ := json.Marshal(initialData)
		c.Writer.Write([]byte("event: location\ndata: " + string(bytesData) + "\n\n"))
		c.Writer.Flush()
	}

	// Loop to stream live coordinate updates
	clientGone := c.Request.Context().Done()
	for {
		select {
		case <-clientGone:
			return
		case data, ok := <-ch:
			if !ok {
				return
			}
			c.Writer.Write([]byte("event: location\ndata: " + data + "\n\n"))
			c.Writer.Flush()
		}
	}
}

func (h *PickupHandler) GetLatestTracking(c *gin.Context) {
	idStr := c.Param("id")
	pickupID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid pickup request ID format", nil)
		return
	}

	pickup, err := h.pickupUseCase.GetPickupByID(c.Request.Context(), pickupID)
	if err != nil {
		response.NotFound(c, "Pickup request not found")
		return
	}

	if pickup.Collector == nil || pickup.Collector.CurrentLatitude == nil || pickup.Collector.CurrentLongitude == nil {
		response.Success(c, http.StatusOK, "No tracking data available yet", nil)
		return
	}

	response.Success(c, http.StatusOK, "Latest location retrieved successfully", map[string]interface{}{
		"latitude":  *pickup.Collector.CurrentLatitude,
		"longitude": *pickup.Collector.CurrentLongitude,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

