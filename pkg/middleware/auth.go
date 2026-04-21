package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/enterprise/workflow-engine/internal/infrastructure/logger"
	"github.com/enterprise/workflow-engine/internal/usecase"
	pkgerrors "github.com/enterprise/workflow-engine/pkg/errors"
	"github.com/enterprise/workflow-engine/pkg/response"
)

func AuthMiddleware(authUseCase usecase.AuthUseCase) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, pkgerrors.NewUnauthorizedError("authorization header is required"))
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Error(c, pkgerrors.NewUnauthorizedError("invalid authorization header format"))
			c.Abort()
			return
		}

		token := parts[1]
		claims, err := authUseCase.ValidateToken(c.Request.Context(), token)
		if err != nil {
			response.Error(c, err)
			c.Abort()
			return
		}

		userID, err := uuid.Parse(claims.UserID)
		if err != nil {
			response.Error(c, pkgerrors.NewUnauthorizedError("invalid user ID in token"))
			c.Abort()
			return
		}

		c.Set("user_id", userID)
		c.Set("email", claims.Email)

		ctx := logger.ContextWithUserID(c.Request.Context(), claims.UserID)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

func GetUserID(c *gin.Context) (uuid.UUID, error) {
	userID, exists := c.Get("user_id")
	if !exists {
		return uuid.Nil, pkgerrors.NewUnauthorizedError("user not authenticated")
	}

	uid, ok := userID.(uuid.UUID)
	if !ok {
		return uuid.Nil, pkgerrors.NewUnauthorizedError("invalid user ID")
	}

	return uid, nil
}
