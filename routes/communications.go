package routes

import (
	"github.com/gin-gonic/gin"
	controller "github.com/techieEddybit/eddybits_backend/controllers"
	"github.com/techieEddybit/eddybits_backend/middleware"
)

func communications(incomingRoutes *gin.Engine) {

	apiRoutes := incomingRoutes.Group("/communication")
	apiRoutes.Use(middleware.Authenticate())
	{
		apiRoutes.POST("/sendSms", controller.SendSms)
	}
}
