package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/application/usecases"
	"github.com/naren/b2b-backend/pkg/response"
)

type DonorHandler struct {
	useCase usecases.DonorUseCase
}

func NewDonorHandler(useCase usecases.DonorUseCase) *DonorHandler {
	return &DonorHandler{useCase: useCase}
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

	report, err := h.useCase.GetESGReport(c.Request.Context(), userID)
	if err != nil {
		response.InternalServerError(c, "Failed to fetch ESG report")
		return
	}

	response.Success(c, http.StatusOK, "ESG report fetched successfully", report)
}
