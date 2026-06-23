package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/application/dto"
	"github.com/naren/b2b-backend/internal/application/usecases"
	"github.com/naren/b2b-backend/pkg/response"
	"github.com/naren/b2b-backend/pkg/validator"
)

type AuctionHandler struct {
	auctionUseCase usecases.AuctionUseCase
	validator      *validator.CustomValidator
}

func NewAuctionHandler(auctionUseCase usecases.AuctionUseCase, validator *validator.CustomValidator) *AuctionHandler {
	return &AuctionHandler{
		auctionUseCase: auctionUseCase,
		validator:      validator,
	}
}

func (h *AuctionHandler) CreateAuctionLot(c *gin.Context) {
	var req dto.CreateAuctionLotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	res, err := h.auctionUseCase.CreateAuctionLot(c.Request.Context(), req)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Auction lot created successfully", res)
}

func (h *AuctionHandler) UpdateAuctionStatus(c *gin.Context) {
	idStr := c.Param("id")
	lotID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid auction lot ID format", nil)
		return
	}

	var req dto.UpdateAuctionStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	res, err := h.auctionUseCase.UpdateAuctionStatus(c.Request.Context(), lotID, req)
	if err != nil {
		if errors.Is(err, usecases.ErrLotNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Auction status updated successfully", res)
}

func (h *AuctionHandler) PlaceBid(c *gin.Context) {
	idStr := c.Param("id")
	lotID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid auction lot ID format", nil)
		return
	}

	uID, exists := c.Get("UserID")
	if !exists {
		response.Unauthorized(c, "Session not found")
		return
	}
	recyclerID, ok := uID.(uuid.UUID)
	if !ok {
		response.Unauthorized(c, "Invalid user identifier")
		return
	}

	var req dto.CreateBidRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	res, err := h.auctionUseCase.PlaceBid(c.Request.Context(), lotID, recyclerID, req)
	if err != nil {
		if errors.Is(err, usecases.ErrLotNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, usecases.ErrBidTooLow) || errors.Is(err, usecases.ErrLotClosed) {
			response.BadRequest(c, err.Error(), nil)
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Bid placed successfully", res)
}

func (h *AuctionHandler) GetLotByID(c *gin.Context) {
	idStr := c.Param("id")
	lotID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid auction lot ID format", nil)
		return
	}

	res, err := h.auctionUseCase.GetLotByID(c.Request.Context(), lotID)
	if err != nil {
		if errors.Is(err, usecases.ErrLotNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Auction lot retrieved successfully", res)
}

func (h *AuctionHandler) GetAllLots(c *gin.Context) {
	status := c.Query("status")
	res, err := h.auctionUseCase.GetAllLots(c.Request.Context(), status)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Auction lots retrieved successfully", res)
}
