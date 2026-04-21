package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/enterprise/workflow-engine/config"
	httpdelivery "github.com/enterprise/workflow-engine/internal/delivery/http"
	"github.com/enterprise/workflow-engine/internal/infrastructure/database"
	"github.com/enterprise/workflow-engine/internal/infrastructure/logger"
	"github.com/enterprise/workflow-engine/internal/infrastructure/redis"
	"github.com/enterprise/workflow-engine/internal/infrastructure/worker"
	"github.com/enterprise/workflow-engine/internal/repository"
	"github.com/enterprise/workflow-engine/internal/usecase"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	logger.Init(cfg.Log.Level, cfg.Log.Format)
	logger.Info(ctx, "Starting application", map[string]interface{}{
		"app":     cfg.App.Name,
		"version": cfg.App.Version,
	})

	db, err := database.NewDatabase(cfg.Database)
	if err != nil {
		logger.Fatal(ctx, "Failed to connect to database", err, nil)
	}
	defer db.Close()

	redisClient, err := redis.NewRedisClient(cfg.Redis)
	if err != nil {
		logger.Fatal(ctx, "Failed to connect to Redis", err, nil)
	}
	defer redisClient.Close()

	userRepo := repository.NewUserRepository(db)
	workflowRepo := repository.NewWorkflowRepository(db)
	workflowStepRepo := repository.NewWorkflowStepRepository(db)
	executionRepo := repository.NewExecutionRepository(db)
	executionLogRepo := repository.NewExecutionLogRepository(db)
	webhookEventRepo := repository.NewWebhookEventRepository(db)
	cacheRepo := repository.NewCacheRepository(redisClient)

	_ = cacheRepo

	executor := worker.NewExecutor(executionRepo, executionLogRepo, cfg.Worker)

	// Initialize scheduler
	scheduler := worker.NewScheduler(workflowRepo, workflowStepRepo, executionRepo, executor)
	scheduler.Start(ctx)
	defer scheduler.Stop(ctx)

	authUseCase := usecase.NewAuthUseCase(userRepo, cfg.JWT)
	workflowUseCase := usecase.NewWorkflowUseCase(workflowRepo, workflowStepRepo)
	executionUseCase := usecase.NewExecutionUseCase(workflowRepo, workflowStepRepo, executionRepo, executionLogRepo, executor)

	authHandler := httpdelivery.NewAuthHandler(authUseCase)
	workflowHandler := httpdelivery.NewWorkflowHandler(workflowUseCase)
	executionHandler := httpdelivery.NewExecutionHandler(executionUseCase)
	webhookHandler := httpdelivery.NewWebhookHandler(workflowUseCase, executionUseCase, webhookEventRepo, workflowRepo)
	healthHandler := httpdelivery.NewHealthHandler(db, redisClient, cfg)

	router := httpdelivery.NewRouter(authHandler, workflowHandler, executionHandler, webhookHandler, healthHandler, authUseCase)
	ginEngine := router.Setup(cfg, db, redisClient)

	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port),
		Handler:      ginEngine,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	go func() {
		logger.Info(ctx, "Server starting", map[string]interface{}{
			"address": srv.Addr,
		})
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal(ctx, "Failed to start server", err, nil)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info(ctx, "Server shutting down", nil)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error(ctx, "Server forced to shutdown", err, nil)
	}

	logger.Info(ctx, "Server exited", nil)
}
