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

type TankHandler struct {
	tankUseCase usecases.TankUseCase
	validator   *validator.CustomValidator
}

func NewTankHandler(tankUseCase usecases.TankUseCase, validator *validator.CustomValidator) *TankHandler {
	return &TankHandler{
		tankUseCase: tankUseCase,
		validator:   validator,
	}
}

func (h *TankHandler) CreateTank(c *gin.Context) {
	var req dto.CreateTankRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	res, err := h.tankUseCase.CreateTank(c.Request.Context(), req)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Tank created successfully", res)
}

func (h *TankHandler) UpdateTankVolume(c *gin.Context) {
	idStr := c.Param("id")
	tankID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid tank ID format", nil)
		return
	}

	var req dto.UpdateTankVolumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	res, err := h.tankUseCase.UpdateTankVolume(c.Request.Context(), tankID, req)
	if err != nil {
		if errors.Is(err, usecases.ErrTankNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Tank volume updated successfully", res)
}

func (h *TankHandler) CleanTank(c *gin.Context) {
	idStr := c.Param("id")
	tankID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid tank ID format", nil)
		return
	}

	res, err := h.tankUseCase.CleanTank(c.Request.Context(), tankID)
	if err != nil {
		if errors.Is(err, usecases.ErrTankNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Tank cleaned successfully", res)
}

func (h *TankHandler) GetTankByID(c *gin.Context) {
	idStr := c.Param("id")
	tankID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid tank ID format", nil)
		return
	}

	res, err := h.tankUseCase.GetTankByID(c.Request.Context(), tankID)
	if err != nil {
		if errors.Is(err, usecases.ErrTankNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Tank retrieved successfully", res)
}

func (h *TankHandler) GetAllTanks(c *gin.Context) {
	res, err := h.tankUseCase.GetAllTanks(c.Request.Context())
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Tanks retrieved successfully", res)
}
