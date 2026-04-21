package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/enterprise/workflow-engine/internal/infrastructure/logger"
	pkgerrors "github.com/enterprise/workflow-engine/pkg/errors"
	"github.com/enterprise/workflow-engine/pkg/response"
)

func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error(c.Request.Context(), "Panic recovered", fmt.Errorf("%v", err), map[string]interface{}{
					"path":   c.Request.URL.Path,
					"method": c.Request.Method,
				})

				response.Error(c, pkgerrors.NewInternalError("internal server error", false))
				c.AbortWithStatus(http.StatusInternalServerError)
			}
		}()

		c.Next()
	}
}
