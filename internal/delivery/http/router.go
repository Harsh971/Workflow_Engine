package http

import (
	"github.com/enterprise/workflow-engine/config"
	"github.com/enterprise/workflow-engine/internal/infrastructure/database"
	"github.com/enterprise/workflow-engine/internal/infrastructure/redis"
	"github.com/enterprise/workflow-engine/internal/usecase"
	"github.com/enterprise/workflow-engine/pkg/middleware"
	"github.com/gin-gonic/gin"
)

type Router struct {
	authHandler      *AuthHandler
	workflowHandler  *WorkflowHandler
	executionHandler *ExecutionHandler
	webhookHandler   *WebhookHandler
	healthHandler    *HealthHandler
	authUseCase      usecase.AuthUseCase
}

func NewRouter(
	authHandler *AuthHandler,
	workflowHandler *WorkflowHandler,
	executionHandler *ExecutionHandler,
	webhookHandler *WebhookHandler,
	healthHandler *HealthHandler,
	authUseCase usecase.AuthUseCase,
) *Router {
	return &Router{
		authHandler:      authHandler,
		workflowHandler:  workflowHandler,
		executionHandler: executionHandler,
		webhookHandler:   webhookHandler,
		healthHandler:    healthHandler,
		authUseCase:      authUseCase,
	}
}

func (r *Router) Setup(cfg *config.Config, db *database.DB, redisClient *redis.Client) *gin.Engine {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	router.Use(gin.Logger())
	router.Use(middleware.RecoveryMiddleware())
	router.Use(middleware.RequestIDMiddleware())
	router.Use(middleware.CORSMiddleware())

	router.Static("/static", "./web/static")
	router.LoadHTMLGlob("web/templates/*")

	router.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", nil)
	})

	api := router.Group("/api/v1")
	{
		api.GET("/health", r.healthHandler.Health)

		auth := api.Group("/auth")
		{
			auth.POST("/register", r.authHandler.Register)
			auth.POST("/login", r.authHandler.Login)
		}

		// Webhook endpoints (no auth required for GitHub webhooks)
		webhooks := api.Group("/webhooks")
		{
			webhooks.POST("/:workflow_id", r.webhookHandler.HandleGitHubWebhook)
			webhooks.GET("/:workflow_id/info", r.webhookHandler.GetWebhookInfo)
		}

		workflows := api.Group("/workflows")
		workflows.Use(middleware.AuthMiddleware(r.authUseCase))
		{
			workflows.POST("", r.workflowHandler.CreateWorkflow)
			workflows.GET("", r.workflowHandler.GetWorkflows)
			workflows.GET("/:id", r.workflowHandler.GetWorkflow)
			workflows.PUT("/:id", r.workflowHandler.UpdateWorkflow)
			workflows.DELETE("/:id", r.workflowHandler.DeleteWorkflow)
			workflows.POST("/:id/activate", r.workflowHandler.ActivateWorkflow)
			workflows.POST("/:id/deactivate", r.workflowHandler.DeactivateWorkflow)

			// FIXED: Use :id instead of :workflow_id to avoid conflict
			workflows.POST("/:id/trigger", r.executionHandler.TriggerWorkflow)
			workflows.GET("/:id/executions", r.executionHandler.GetWorkflowExecutions)
			workflows.GET("/:id/webhook-info", r.webhookHandler.GetWebhookInfo)
		}

		executions := api.Group("/executions")
		executions.Use(middleware.AuthMiddleware(r.authUseCase))
		{
			executions.GET("/:id", r.executionHandler.GetExecution)
			executions.GET("/:id/logs", r.executionHandler.GetExecutionLogs)
		}
	}

	return router
}
