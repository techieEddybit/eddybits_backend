package routes

import (
	"github.com/gin-gonic/gin"
	controller "github.com/techieEddybit/eddybits_backend/controllers"
	"github.com/techieEddybit/eddybits_backend/middleware"
)

func generator(incomingRoutes *gin.Engine) {
	apiRoutes := incomingRoutes.Group("/generator")
	apiRoutes.Use(middleware.Authenticate())
	{
		apiRoutes.GET("/:user_id", controller.GetGeneratorByUserId)
		// apiRoutes.GET("/iot/:generator_id", controller.GetIotData)
	}
}
