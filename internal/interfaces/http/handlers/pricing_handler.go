package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/naren/b2b-backend/internal/application/dto"
	"github.com/naren/b2b-backend/internal/application/usecases"
	"github.com/naren/b2b-backend/pkg/response"
)

type PricingHandler struct {
	pickupUseCase usecases.PickupUseCase
}

func NewPricingHandler(pickupUseCase usecases.PickupUseCase) *PricingHandler {
	return &PricingHandler{pickupUseCase: pickupUseCase}
}

func (h *PricingHandler) GetPricingConfigs(c *gin.Context) {
	configs, err := h.pickupUseCase.GetPricingConfigs(c.Request.Context())
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Pricing configs retrieved successfully", configs)
}

func (h *PricingHandler) UpdatePricingConfigs(c *gin.Context) {
	var req []dto.PricingConfigDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if err := h.pickupUseCase.UpdatePricingConfigs(c.Request.Context(), req); err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Pricing configs updated successfully", nil)
}
