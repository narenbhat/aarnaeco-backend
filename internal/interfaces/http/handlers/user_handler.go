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

type UserHandler struct {
	userUseCase usecases.UserUseCase
	validator   *validator.CustomValidator
}

func NewUserHandler(userUseCase usecases.UserUseCase, validator *validator.CustomValidator) *UserHandler {
	return &UserHandler{
		userUseCase: userUseCase,
		validator:   validator,
	}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	res, err := h.userUseCase.CreateUser(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, usecases.ErrUserExists) {
			response.Error(c, http.StatusConflict, err.Error(), nil)
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, "User created successfully", res)
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	targetID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid user ID format", nil)
		return
	}

	// RBAC Validation: USER can only update their own profile
	callerIDVal, _ := c.Get("UserID")
	callerID, _ := callerIDVal.(uuid.UUID)
	callerRolesVal, _ := c.Get("Roles")
	callerRoles, _ := callerRolesVal.([]string)

	isSelf := callerID == targetID
	isAdmin := containsRole(callerRoles, "SUPER_ADMIN") || containsRole(callerRoles, "ADMIN")

	if !isSelf && !isAdmin {
		response.Forbidden(c, "You do not have permission to update this profile")
		return
	}

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid input data format", nil)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		response.BadRequest(c, "Validation failed", errs)
		return
	}

	// Security: Standard USER cannot change their own roles or de-activate themselves
	if !isAdmin {
		req.Roles = nil
		req.IsActive = nil
	}

	res, err := h.userUseCase.UpdateUser(c.Request.Context(), targetID, req)
	if err != nil {
		if errors.Is(err, usecases.ErrUserNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "User updated successfully", res)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	targetID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid user ID format", nil)
		return
	}

	err = h.userUseCase.DeleteUser(c.Request.Context(), targetID)
	if err != nil {
		if errors.Is(err, usecases.ErrUserNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "User deleted successfully", nil)
}

func (h *UserHandler) GetUserByID(c *gin.Context) {
	idStr := c.Param("id")
	targetID, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(c, "Invalid user ID format", nil)
		return
	}

	// RBAC Validation: USER can only check their own profile
	callerIDVal, _ := c.Get("UserID")
	callerID, _ := callerIDVal.(uuid.UUID)
	callerRolesVal, _ := c.Get("Roles")
	callerRoles, _ := callerRolesVal.([]string)

	isSelf := callerID == targetID
	isAdmin := containsRole(callerRoles, "SUPER_ADMIN") || containsRole(callerRoles, "ADMIN")

	if !isSelf && !isAdmin {
		response.Forbidden(c, "You do not have permission to view this profile")
		return
	}

	res, err := h.userUseCase.GetUserByID(c.Request.Context(), targetID)
	if err != nil {
		if errors.Is(err, usecases.ErrUserNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "User fetched successfully", res)
}

func (h *UserHandler) GetAllUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	sortBy := c.DefaultQuery("sort_by", "created_at")
	order := c.DefaultQuery("order", "desc")
	search := c.Query("search")
	filter := c.Query("filter")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	users, total, err := h.userUseCase.GetAllUsers(c.Request.Context(), page, limit, sortBy, order, search, filter)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, http.StatusOK, "Users list fetched successfully", gin.H{
		"users": users,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func containsRole(roles []string, target string) bool {
	for _, r := range roles {
		if r == target {
			return true
		}
	}
	return false
}
