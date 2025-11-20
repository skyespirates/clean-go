package handler

import (
	"clean-go/internal/entity"
	"clean-go/internal/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	uc usecase.AuthUsecase
}

func NewAuthHandler(r *gin.Engine, uc usecase.AuthUsecase) {
	h := &AuthHandler{uc}

	authGroup := r.Group("/auth")
	{
		authGroup.POST("/register", h.Register)
		authGroup.POST("/login", h.Login)
	}

}

func (h *AuthHandler) Register(ctx *gin.Context) {
	var params entity.RegisterParams

	err := ctx.ShouldBindBodyWithJSON(&params)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid input",
		})
		return
	}

	err = h.uc.Register(params.Username, params.Email, params.Password)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"message": "registered"})
}

func (h *AuthHandler) Login(ctx *gin.Context) {
	var params entity.LoginParams

	err := ctx.ShouldBindBodyWithJSON(&params)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid input",
		})
		return
	}

	token, err := h.uc.Login(params.Email, params.Password)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"token": token})
}
