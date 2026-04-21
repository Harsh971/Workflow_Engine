package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/enterprise/workflow-engine/config"
	"github.com/enterprise/workflow-engine/internal/infrastructure/database"
	"github.com/enterprise/workflow-engine/internal/infrastructure/redis"
)

type HealthHandler struct {
	db     *database.DB
	redis  *redis.Client
	config *config.Config
}

func NewHealthHandler(db *database.DB, redis *redis.Client, cfg *config.Config) *HealthHandler {
	return &HealthHandler{
		db:     db,
		redis:  redis,
		config: cfg,
	}
}

func (h *HealthHandler) Health(c *gin.Context) {
	dbStatus := "up"
	if err := h.db.HealthCheck(c.Request.Context()); err != nil {
		dbStatus = "down"
	}

	redisStatus := "up"
	if err := h.redis.HealthCheck(c.Request.Context()); err != nil {
		redisStatus = "down"
	}

	status := http.StatusOK
	if dbStatus == "down" || redisStatus == "down" {
		status = http.StatusServiceUnavailable
	}

	c.JSON(status, gin.H{
		"status": "ok",
		"version": h.config.App.Version,
		"services": gin.H{
			"database": dbStatus,
			"redis":    redisStatus,
		},
	})
}
