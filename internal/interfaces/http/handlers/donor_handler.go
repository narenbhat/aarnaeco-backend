package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/domain/entities"
	"github.com/naren/b2b-backend/pkg/response"
	"gorm.io/gorm"
)

type DonorHandler struct {
	db *gorm.DB
}

func NewDonorHandler(db *gorm.DB) *DonorHandler {
	return &DonorHandler{db: db}
}

func (h *DonorHandler) GetESGReport(c *gin.Context) {
	userIDVal, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Unauthenticated request")
		return
	}
	userID, ok := userIDVal.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user session")
		return
	}

	var reqs []entities.PickupRequest
	if err := h.db.Where("donor_id = ? AND status = 'COMPLETED'", userID).Find(&reqs).Error; err != nil {
		response.InternalServerError(c, "Failed to fetch pickup requests")
		return
	}

	var totalVolume float64
	var totalMoney float64
	for _, req := range reqs {
		if req.ActualVolume != nil {
			totalVolume += *req.ActualVolume
		}
		if req.PayoutAmount != nil {
			totalMoney += *req.PayoutAmount
		}
	}

	co2Offset := totalVolume * 2.5

	response.Success(c, http.StatusOK, "ESG report fetched successfully", gin.H{
		"total_volume": totalVolume,
		"co2_offset":   co2Offset,
		"money_earned": totalMoney,
		"pickups":      len(reqs),
	})
}
