package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/enterprise/workflow-engine/internal/usecase"
	pkgerrors "github.com/enterprise/workflow-engine/pkg/errors"
	"github.com/enterprise/workflow-engine/pkg/response"
)

type ExecutionHandler struct {
	executionUseCase usecase.ExecutionUseCase
}

func NewExecutionHandler(executionUseCase usecase.ExecutionUseCase) *ExecutionHandler {
	return &ExecutionHandler{
		executionUseCase: executionUseCase,
	}
}

type TriggerWorkflowRequest struct {
	TriggerData map[string]any `json:"trigger_data"`
}

func (h *ExecutionHandler) TriggerWorkflow(c *gin.Context) {
	workflowID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError("invalid workflow ID"))
		return
	}

	var req TriggerWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError(err.Error()))
		return
	}

	execution, err := h.executionUseCase.TriggerWorkflow(c.Request.Context(), workflowID, req.TriggerData)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "Workflow execution triggered", execution)
}

func (h *ExecutionHandler) GetExecution(c *gin.Context) {
	executionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError("invalid execution ID"))
		return
	}

	execution, err := h.executionUseCase.GetExecution(c.Request.Context(), executionID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, "", execution)
}

func (h *ExecutionHandler) GetWorkflowExecutions(c *gin.Context) {
	workflowID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError("invalid workflow ID"))
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	if limit > 100 {
		limit = 100
	}

	executions, err := h.executionUseCase.GetWorkflowExecutions(c.Request.Context(), workflowID, limit, offset)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, "", executions)
}

func (h *ExecutionHandler) GetExecutionLogs(c *gin.Context) {
	executionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError("invalid execution ID"))
		return
	}

	logs, err := h.executionUseCase.GetExecutionLogs(c.Request.Context(), executionID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, "", logs)
}
