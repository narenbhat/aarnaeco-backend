package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/naren/b2b-backend/internal/application/dto"
	"github.com/naren/b2b-backend/internal/application/usecases"
	"github.com/naren/b2b-backend/pkg/response"
	"github.com/naren/b2b-backend/pkg/validator"
)

type RoleHandler struct {
	roleUseCase usecases.RoleUseCase
	validator   *validator.CustomValidator
}

func NewRoleHandler(roleUseCase usecases.RoleUseCase, validator *validator.CustomValidator) *RoleHandler {
	return &RoleHandler{
		roleUseCase: roleUseCase,
		validator:   validator,
	}
}

func (h *RoleHandler) CreateRole(c *gin.Context) {
	var req dto.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	res, err := h.roleUseCase.CreateRole(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, usecases.ErrRoleExists) {
			response.Error(c, http.StatusConflict, err.Error(), nil)
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Role created successfully", res)
}

func (h *RoleHandler) UpdateRole(c *gin.Context) {
	idStr := c.Param("id")
	targetID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid role ID format", nil)
		return
	}

	var req dto.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	res, err := h.roleUseCase.UpdateRole(c.Request.Context(), targetID, req)
	if err != nil {
		if errors.Is(err, usecases.ErrRoleNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Role updated successfully", res)
}

func (h *RoleHandler) DeleteRole(c *gin.Context) {
	idStr := c.Param("id")
	targetID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid role ID format", nil)
		return
	}

	err = h.roleUseCase.DeleteRole(c.Request.Context(), targetID)
	if err != nil {
		if errors.Is(err, usecases.ErrRoleNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Role deleted successfully", nil)
}

func (h *RoleHandler) GetAllRoles(c *gin.Context) {
	roles, err := h.roleUseCase.GetAllRoles(c.Request.Context())
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Roles list fetched successfully", roles)
}

func (h *RoleHandler) GetAllPermissions(c *gin.Context) {
	perms, err := h.roleUseCase.GetAllPermissions(c.Request.Context())
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Permissions list fetched successfully", perms)
}

func (h *RoleHandler) CreatePermission(c *gin.Context) {
	var req dto.CreatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	res, err := h.roleUseCase.CreatePermission(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, usecases.ErrPermissionExists) {
			response.Error(c, http.StatusConflict, err.Error(), nil)
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "Permission created successfully", res)
}

func (h *RoleHandler) GetAuditLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	logs, total, err := h.roleUseCase.GetAuditLogs(c.Request.Context(), page, limit)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Audit logs fetched successfully", gin.H{
		"audit_logs": logs,
		"total":      total,
		"page":       page,
		"limit":      limit,
	})
}
