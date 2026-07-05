package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/application/usecases"
	"github.com/naren/b2b-backend/pkg/response"
)

type WarehouseHandler struct {
	useCase usecases.WarehouseUseCase
}

func NewWarehouseHandler(useCase usecases.WarehouseUseCase) *WarehouseHandler {
	return &WarehouseHandler{useCase: useCase}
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

	var req usecases.WeighInDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	delivery, err := h.useCase.WeighIn(c.Request.Context(), warehouseAdminID, req)
	if err != nil {
		if err.Error() == "invalid pickup request ID format" {
			response.BadRequest(c, "Invalid pickup request ID format", nil)
			return
		}
		if err.Error() == "record not found" {
			response.NotFound(c, "Pickup request not found")
			return
		}
		response.InternalServerError(c, "Transaction failed: "+err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Weigh-in processed successfully", gin.H{
		"is_flagged":      delivery.IsFlagged,
		"discrepancy_pct": delivery.DiscrepancyPct,
		"status":          delivery.Status,
	})
}

func (h *WarehouseHandler) RejectDelivery(c *gin.Context) {
	var req usecases.RejectDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	log, err := h.useCase.RejectDelivery(c.Request.Context(), req)
	if err != nil {
		if err.Error() == "invalid inbound ID format" {
			response.BadRequest(c, "Invalid inbound ID format", nil)
			return
		}
		if err.Error() == "invalid collector ID format" {
			response.BadRequest(c, "Invalid collector ID format", nil)
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Delivery rejection logged successfully", log)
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

	var req usecases.CreateManifestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	manifestNum, err := h.useCase.CreateManifest(c.Request.Context(), warehouseAdminID, req)
	if err != nil {
		if err.Error() == "invalid tank ID format" {
			response.BadRequest(c, "Invalid tank ID format", nil)
			return
		}
		if err.Error() == "tank not found" {
			response.NotFound(c, "Tank not found")
			return
		}
		if err.Error() == "insufficient volume in tank for dispatch" {
			response.BadRequest(c, "Insufficient volume in tank for dispatch", nil)
			return
		}
		response.InternalServerError(c, "Failed to create manifest: "+err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Form 10 manifest generated successfully", manifestNum)
}

func (h *WarehouseHandler) ListManifests(c *gin.Context) {
	list, err := h.useCase.ListManifests(c.Request.Context())
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Outbound manifests list retrieved successfully", list)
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

	var req usecases.ReconciliationDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	recon, err := h.useCase.SubmitReconciliation(c.Request.Context(), operatorID, req)
	if err != nil {
		if err.Error() == "invalid tank ID format" {
			response.BadRequest(c, "Invalid tank ID format", nil)
			return
		}
		if err.Error() == "tank not found" {
			response.NotFound(c, "Tank not found")
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Reconciliation submitted successfully", recon)
}

func (h *WarehouseHandler) ListReconciliations(c *gin.Context) {
	list, err := h.useCase.ListReconciliations(c.Request.Context())
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Reconciliation list retrieved successfully", list)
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

	var req usecases.EmergencyDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	incident, err := h.useCase.LogEmergency(c.Request.Context(), reporterID, req)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Emergency logged successfully", incident)
}

func (h *WarehouseHandler) SubmitTransfer(c *gin.Context) {
	var req usecases.TransferDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	err := h.useCase.SubmitTransfer(c.Request.Context(), req)
	if err != nil {
		if err.Error() == "invalid source tank ID format" || err.Error() == "invalid destination tank ID format" {
			response.BadRequest(c, err.Error(), nil)
			return
		}
		if err.Error() == "source tank not found" || err.Error() == "destination tank not found" {
			response.NotFound(c, err.Error())
			return
		}
		if err.Error() == "insufficient volume in source tank" {
			response.BadRequest(c, err.Error(), nil)
			return
		}
		response.InternalServerError(c, "Transfer transaction failed: "+err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Warehouse transfer submitted successfully", nil)
}

func (h *WarehouseHandler) ListTransfers(c *gin.Context) {
	list, err := h.useCase.ListTransfers(c.Request.Context())
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Warehouse transfers list retrieved successfully", list)
}

func (h *WarehouseHandler) GetStaff(c *gin.Context) {
	staff, err := h.useCase.GetStaff(c.Request.Context())
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Staff retrieved successfully", staff)
}

func (h *WarehouseHandler) GetReports(c *gin.Context) {
	reports, err := h.useCase.GetReports(c.Request.Context())
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Reports retrieved successfully", reports)
}
