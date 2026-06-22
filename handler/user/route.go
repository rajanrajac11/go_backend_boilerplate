package user

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.RouterGroup, controller *Controller) {
	users := r.Group("/users")

	users.POST("/", controller.Create)
}
