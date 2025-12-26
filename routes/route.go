package routes

import (
	"rest-api/controller"

	"github.com/gin-gonic/gin"
)

func Routes(r *gin.Engine) {
	r.GET("/users", controller.GetUser)
	r.GET("/users/:id", controller.GetUserById)
	r.POST("/users", controller.CreateUser)
	r.PUT("/users/:id", controller.UpdateUser)
	r.DELETE("/users/:id", controller.DeleteUser)
}
