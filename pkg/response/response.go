package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/naren/b2b-backend/pkg/logger"
	"go.uber.org/zap"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

func JSON(c *gin.Context, statusCode int, message string, data interface{}, errors interface{}) {
	c.JSON(statusCode, APIResponse{
		Success: statusCode >= 200 && statusCode < 300,
		Message: message,
		Data:    data,
		Errors:  errors,
	})
}

func Success(c *gin.Context, statusCode int, message string, data interface{}) {
	JSON(c, statusCode, message, data, nil)
}

func Error(c *gin.Context, statusCode int, message string, errors interface{}) {
	JSON(c, statusCode, message, nil, errors)
}

func InternalServerError(c *gin.Context, message string) {
	if logger.Log != nil {
		if reqID, exists := c.Get("RequestID"); exists {
			logger.Log.Error(message, zap.Any("request_id", reqID))
		} else {
			logger.Log.Error(message)
		}
	}
	Error(c, http.StatusInternalServerError, "An unexpected internal error occurred", nil)
}

func BadRequest(c *gin.Context, message string, errors interface{}) {
	Error(c, http.StatusBadRequest, message, errors)
}

func Unauthorized(c *gin.Context, message string) {
	Error(c, http.StatusUnauthorized, message, nil)
}

func Forbidden(c *gin.Context, message string) {
	Error(c, http.StatusForbidden, message, nil)
}

func NotFound(c *gin.Context, message string) {
	Error(c, http.StatusNotFound, message, nil)
}
