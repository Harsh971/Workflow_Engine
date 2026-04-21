package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	pkgerrors "github.com/enterprise/workflow-engine/pkg/errors"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func Success(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Error(c *gin.Context, err error) {
	var appErr *pkgerrors.AppError
	if e, ok := err.(*pkgerrors.AppError); ok {
		appErr = e
	} else {
		appErr = pkgerrors.NewInternalError(err.Error(), false)
	}

	c.JSON(appErr.StatusCode, Response{
		Success: false,
		Error:   appErr.Error(),
	})
}

func JSON(c *gin.Context, statusCode int, data interface{}) {
	c.JSON(statusCode, data)
}

func SuccessWithPagination(c *gin.Context, data interface{}, total, page, pageSize int) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    data,
		"pagination": gin.H{
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}
