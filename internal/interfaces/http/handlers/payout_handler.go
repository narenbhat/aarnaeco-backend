package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/application/usecases"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/pkg/response"
)

type PayoutHandler struct {
	payoutUseCase usecases.PayoutUseCase
}

func NewPayoutHandler(payoutUseCase usecases.PayoutUseCase) *PayoutHandler {
	return &PayoutHandler{payoutUseCase: payoutUseCase}
}

func (h *PayoutHandler) CreatePayout(c *gin.Context) {
	var req entities.PayoutTransaction
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if err := h.payoutUseCase.CreatePayout(c.Request.Context(), &req); err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Payout created successfully", req)
}

func (h *PayoutHandler) ListPayouts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
    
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

    var donorID *uuid.UUID
	
	isDonor := false
	isAdmin := false
	for _, r := range roles {
		if r == "Donor" {
			isDonor = true
		}
		if r == "Admin" || r == "SuperAdmin" || r == "ZoneManager" {
			isAdmin = true
		}
	}

    if !isAdmin && isDonor {
        donorID = &userID
    }

	payouts, total, err := h.payoutUseCase.GetPayouts(c.Request.Context(), donorID, page, limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Payouts retrieved successfully",
		"data":    payouts,
		"meta": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}
