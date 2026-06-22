package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rajanrajac11/go-backend/service/user"
)

type Controller struct {
	service *user.Service
}

func NewController(service *user.Service) *Controller {
	return &Controller{
		service: service,
	}
}

func (c *Controller) Create(ctx *gin.Context) {
	var req CreateUserRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	err := c.service.CreateUser(req.Name, req.Email)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "user created",
	})
}
