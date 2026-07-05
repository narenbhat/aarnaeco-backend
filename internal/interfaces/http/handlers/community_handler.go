package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/application/usecases"
	"github.com/naren/b2b-backend/pkg/response"
)

type CommunityHandler struct {
	useCase usecases.CommunityUseCase
}

func NewCommunityHandler(useCase usecases.CommunityUseCase) *CommunityHandler {
	return &CommunityHandler{useCase: useCase}
}

func (h *CommunityHandler) GetCommunitySummary(c *gin.Context) {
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

	summary, err := h.useCase.GetCommunitySummary(c.Request.Context(), userID)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Community summary retrieved successfully", summary)
}

func (h *CommunityHandler) GetCommunityLeaderboard(c *gin.Context) {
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

	leaderboard, err := h.useCase.GetCommunityLeaderboard(c.Request.Context(), userID)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Community leaderboard retrieved successfully", leaderboard)
}

func (h *CommunityHandler) GetCommunityStream(c *gin.Context) {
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

	stream, err := h.useCase.GetCommunityStream(c.Request.Context(), userID)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Community stream retrieved successfully", stream)
}
