package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/enterprise/workflow-engine/internal/usecase"
	"github.com/enterprise/workflow-engine/pkg/middleware"
	pkgerrors "github.com/enterprise/workflow-engine/pkg/errors"
	"github.com/enterprise/workflow-engine/pkg/response"
	"github.com/enterprise/workflow-engine/pkg/validator"
)

type WorkflowHandler struct {
	workflowUseCase usecase.WorkflowUseCase
}

func NewWorkflowHandler(workflowUseCase usecase.WorkflowUseCase) *WorkflowHandler {
	return &WorkflowHandler{
		workflowUseCase: workflowUseCase,
	}
}

func (h *WorkflowHandler) CreateWorkflow(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}

	var req usecase.CreateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError(err.Error()))
		return
	}

	if err := validator.Validate(req); err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError(err.Error()))
		return
	}

	workflow, err := h.workflowUseCase.CreateWorkflow(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "Workflow created successfully", workflow)
}

func (h *WorkflowHandler) GetWorkflow(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}

	workflowID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError("invalid workflow ID"))
		return
	}

	workflow, err := h.workflowUseCase.GetWorkflow(c.Request.Context(), workflowID, userID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, "", workflow)
}

func (h *WorkflowHandler) GetWorkflows(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}

	workflows, err := h.workflowUseCase.GetUserWorkflows(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, "", workflows)
}

func (h *WorkflowHandler) UpdateWorkflow(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}

	workflowID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError("invalid workflow ID"))
		return
	}

	var req usecase.UpdateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError(err.Error()))
		return
	}

	if err := validator.Validate(req); err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError(err.Error()))
		return
	}

	workflow, err := h.workflowUseCase.UpdateWorkflow(c.Request.Context(), workflowID, userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Workflow updated successfully", workflow)
}

func (h *WorkflowHandler) DeleteWorkflow(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}

	workflowID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError("invalid workflow ID"))
		return
	}

	if err := h.workflowUseCase.DeleteWorkflow(c.Request.Context(), workflowID, userID); err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Workflow deleted successfully", nil)
}

func (h *WorkflowHandler) ActivateWorkflow(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}

	workflowID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError("invalid workflow ID"))
		return
	}

	if err := h.workflowUseCase.ActivateWorkflow(c.Request.Context(), workflowID, userID); err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Workflow activated successfully", nil)
}

func (h *WorkflowHandler) DeactivateWorkflow(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		response.Error(c, err)
		return
	}

	workflowID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError("invalid workflow ID"))
		return
	}

	if err := h.workflowUseCase.DeactivateWorkflow(c.Request.Context(), workflowID, userID); err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Workflow deactivated successfully", nil)
}
