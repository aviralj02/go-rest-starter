package routes

import (
	"go-rest-starter/internal/controllers"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Params struct {
	UserController *controllers.UserController
}

func Register(router *gin.Engine, p Params) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := router.Group("/api")
	registerUserRoutes(v1, p.UserController)
}

func registerUserRoutes(rg *gin.RouterGroup, ctrl *controllers.UserController) {
	users := rg.Group("/users")

	users.GET("", ctrl.List)
	users.GET("/:id", ctrl.GetByID)
	users.POST("", ctrl.Create)
	users.PUT("/:id", ctrl.Update)
	users.DELETE("/:id", ctrl.Delete)
}
