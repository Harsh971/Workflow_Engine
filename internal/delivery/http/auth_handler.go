package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/enterprise/workflow-engine/internal/usecase"
	pkgerrors "github.com/enterprise/workflow-engine/pkg/errors"
	"github.com/enterprise/workflow-engine/pkg/response"
	"github.com/enterprise/workflow-engine/pkg/validator"
)

type AuthHandler struct {
	authUseCase usecase.AuthUseCase
}

func NewAuthHandler(authUseCase usecase.AuthUseCase) *AuthHandler {
	return &AuthHandler{
		authUseCase: authUseCase,
	}
}

type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	Name     string `json:"name" validate:"required,min=2"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError(err.Error()))
		return
	}

	if err := validator.Validate(req); err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError(err.Error()))
		return
	}

	user, err := h.authUseCase.Register(c.Request.Context(), req.Email, req.Password, req.Name)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "User registered successfully", user)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError(err.Error()))
		return
	}

	if err := validator.Validate(req); err != nil {
		response.Error(c, pkgerrors.NewInvalidInputError(err.Error()))
		return
	}

	token, user, err := h.authUseCase.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Login successful", gin.H{
		"token": token,
		"user":  user,
	})
}
