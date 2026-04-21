package worker

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/enterprise/workflow-engine/internal/domain"
	"github.com/enterprise/workflow-engine/internal/infrastructure/logger"
	"github.com/google/uuid"
)

type Scheduler struct {
	workflowRepo     domain.WorkflowRepository
	workflowStepRepo domain.WorkflowStepRepository
	executionRepo    domain.ExecutionRepository
	executor         Executor
	stopChan         chan struct{}
	wg               sync.WaitGroup
	mu               sync.RWMutex
	scheduledJobs    map[uuid.UUID]*ScheduledJob
}

type ScheduledJob struct {
	WorkflowID      uuid.UUID
	IntervalSeconds int
	NextRunTime     time.Time
	Enabled         bool
	CancelFunc      context.CancelFunc
}

func NewScheduler(
	workflowRepo domain.WorkflowRepository,
	workflowStepRepo domain.WorkflowStepRepository,
	executionRepo domain.ExecutionRepository,
	executor Executor,
) *Scheduler {
	return &Scheduler{
		workflowRepo:     workflowRepo,
		workflowStepRepo: workflowStepRepo,
		executionRepo:    executionRepo,
		executor:         executor,
		stopChan:         make(chan struct{}),
		scheduledJobs:    make(map[uuid.UUID]*ScheduledJob),
	}
}

func (s *Scheduler) Start(ctx context.Context) {
	logger.Info(ctx, "Starting scheduler service", nil)

	s.wg.Add(1)
	go s.run(ctx)
}

func (s *Scheduler) Stop(ctx context.Context) {
	logger.Info(ctx, "Stopping scheduler service", nil)
	close(s.stopChan)
	s.wg.Wait()
	logger.Info(ctx, "Scheduler service stopped", nil)
}

func (s *Scheduler) run(ctx context.Context) {
	defer s.wg.Done()

	ticker := time.NewTicker(10 * time.Second) // Check every 10 seconds
	defer ticker.Stop()

	// Initial load of scheduled workflows
	s.loadScheduledWorkflows(ctx)

	for {
		select {
		case <-s.stopChan:
			return
		case <-ticker.C:
			s.loadScheduledWorkflows(ctx)
			s.checkAndExecuteScheduledWorkflows(ctx)
		}
	}
}

func (s *Scheduler) loadScheduledWorkflows(ctx context.Context) {
	workflows, err := s.workflowRepo.GetScheduledWorkflows(ctx)
	if err != nil {
		logger.Error(ctx, "Failed to load scheduled workflows", err, nil)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Remove workflows that are no longer scheduled or active
	for workflowID := range s.scheduledJobs {
		found := false
		for _, workflow := range workflows {
			if workflow.ID == workflowID {
				found = true
				break
			}
		}
		if !found {
			delete(s.scheduledJobs, workflowID)
		}
	}

	// Add or update scheduled workflows
	for _, workflow := range workflows {
		if scheduleConfig, ok := s.getScheduleConfig(workflow.Config); ok && scheduleConfig.Enabled {
			if _, exists := s.scheduledJobs[workflow.ID]; !exists {
				// New scheduled workflow
				nextRun := time.Now().Add(time.Duration(scheduleConfig.IntervalSeconds) * time.Second)
				if scheduleConfig.NextRunTime != nil {
					nextRun = *scheduleConfig.NextRunTime
				}

				s.scheduledJobs[workflow.ID] = &ScheduledJob{
					WorkflowID:      workflow.ID,
					IntervalSeconds: scheduleConfig.IntervalSeconds,
					NextRunTime:     nextRun,
					Enabled:         true,
				}

				logger.Info(ctx, "Scheduled workflow loaded", map[string]interface{}{
					"workflow_id": workflow.ID.String(),
					"interval":    scheduleConfig.IntervalSeconds,
					"next_run":    nextRun,
				})
			}
		}
	}
}

func (s *Scheduler) checkAndExecuteScheduledWorkflows(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()

	for workflowID, job := range s.scheduledJobs {
		if !job.Enabled {
			continue
		}

		if now.After(job.NextRunTime) || now.Equal(job.NextRunTime) {
			// Time to execute
			go s.executeScheduledWorkflow(context.Background(), workflowID, job)

			// Update next run time
			job.NextRunTime = now.Add(time.Duration(job.IntervalSeconds) * time.Second)

			// Update workflow config with new next run time
			go s.updateWorkflowScheduleConfig(context.Background(), workflowID, job.NextRunTime)

			logger.Info(ctx, "Scheduled workflow triggered", map[string]interface{}{
				"workflow_id": workflowID.String(),
				"next_run":    job.NextRunTime,
			})
		}
	}
}

func (s *Scheduler) executeScheduledWorkflow(ctx context.Context, workflowID uuid.UUID, job *ScheduledJob) {
	workflow, err := s.workflowRepo.GetByID(ctx, workflowID)
	if err != nil {
		logger.Error(ctx, "Failed to get workflow for scheduled execution", err, map[string]interface{}{
			"workflow_id": workflowID.String(),
		})
		return
	}

	steps, err := s.workflowStepRepo.GetByWorkflowID(ctx, workflowID)
	if err != nil {
		logger.Error(ctx, "Failed to get workflow steps for scheduled execution", err, map[string]interface{}{
			"workflow_id": workflowID.String(),
		})
		return
	}

	if len(steps) == 0 {
		logger.Error(ctx, "Workflow has no steps", nil, map[string]interface{}{
			"workflow_id": workflowID.String(),
		})
		return
	}

	triggerData := map[string]any{
		"source":        "scheduled",
		"scheduled_at":  time.Now(),
		"interval":      job.IntervalSeconds,
		"workflow_name": workflow.Name,
	}

	execution := &domain.Execution{
		WorkflowID:  workflowID,
		Status:      domain.ExecutionStatusPending,
		TriggerData: triggerData,
		StartedAt:   time.Now(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.executionRepo.Create(ctx, execution); err != nil {
		logger.Error(ctx, "Failed to create execution for scheduled workflow", err, map[string]interface{}{
			"workflow_id": workflowID.String(),
		})
		return
	}

	// Execute workflow asynchronously
	go s.executor.ExecuteWorkflow(context.Background(), execution.ID, steps)
}

func (s *Scheduler) updateWorkflowScheduleConfig(ctx context.Context, workflowID uuid.UUID, nextRunTime time.Time) {
	workflow, err := s.workflowRepo.GetByID(ctx, workflowID)
	if err != nil {
		logger.Error(ctx, "Failed to get workflow for config update", err, map[string]interface{}{
			"workflow_id": workflowID.String(),
		})
		return
	}

	if workflow.Config == nil {
		workflow.Config = make(map[string]any)
	}

	if scheduleConfigRaw, ok := workflow.Config["schedule"]; ok {
		if scheduleMap, ok := scheduleConfigRaw.(map[string]interface{}); ok {
			scheduleMap["last_run_time"] = time.Now()
			scheduleMap["next_run_time"] = nextRunTime
			workflow.Config["schedule"] = scheduleMap
		}
	}

	workflow.UpdatedAt = time.Now()

	if err := s.workflowRepo.Update(ctx, workflow); err != nil {
		logger.Error(ctx, "Failed to update workflow schedule config", err, map[string]interface{}{
			"workflow_id": workflowID.String(),
		})
	}
}

func (s *Scheduler) getScheduleConfig(config map[string]any) (*domain.ScheduleConfig, bool) {
	if config == nil {
		return nil, false
	}

	scheduleRaw, ok := config["schedule"]
	if !ok {
		return nil, false
	}

	// Convert to JSON and back to properly unmarshal
	scheduleJSON, err := json.Marshal(scheduleRaw)
	if err != nil {
		return nil, false
	}

	var scheduleConfig domain.ScheduleConfig
	if err := json.Unmarshal(scheduleJSON, &scheduleConfig); err != nil {
		return nil, false
	}

	return &scheduleConfig, true
}

// AddScheduledWorkflow adds a new scheduled workflow
func (s *Scheduler) AddScheduledWorkflow(workflowID uuid.UUID, intervalSeconds int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	nextRun := time.Now().Add(time.Duration(intervalSeconds) * time.Second)

	s.scheduledJobs[workflowID] = &ScheduledJob{
		WorkflowID:      workflowID,
		IntervalSeconds: intervalSeconds,
		NextRunTime:     nextRun,
		Enabled:         true,
	}
}

// RemoveScheduledWorkflow removes a scheduled workflow
func (s *Scheduler) RemoveScheduledWorkflow(workflowID uuid.UUID) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.scheduledJobs, workflowID)
}

// EnableScheduledWorkflow enables a scheduled workflow
func (s *Scheduler) EnableScheduledWorkflow(workflowID uuid.UUID) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if job, exists := s.scheduledJobs[workflowID]; exists {
		job.Enabled = true
	}
}

// DisableScheduledWorkflow disables a scheduled workflow
func (s *Scheduler) DisableScheduledWorkflow(workflowID uuid.UUID) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if job, exists := s.scheduledJobs[workflowID]; exists {
		job.Enabled = false
	}
}
