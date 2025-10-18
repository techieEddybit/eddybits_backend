package routes

import (
	"github.com/gin-gonic/gin"
	controller "github.com/techieEddybit/eddybits_backend/controllers"
	"github.com/techieEddybit/eddybits_backend/middleware"
)

func user(incomingRoutes *gin.Engine) {
	apiRoutes := incomingRoutes.Group("/user")
	apiRoutes.Use(middleware.Authenticate())
	{
		apiRoutes.GET("/:user_id", controller.GetUserInfoByUserId)
	}
}
