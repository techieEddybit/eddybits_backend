package routes

import (
	"github.com/gin-gonic/gin"
	controller "github.com/techieEddybit/eddybits_backend/controllers"
)

func auth(incomingRoutes *gin.Engine) {
	apiRoutes := incomingRoutes.Group("/auth")
	{
		apiRoutes.POST("/sign-up", controller.Signup)
		apiRoutes.POST("/login", controller.Login)
		apiRoutes.POST("/loginViaPhone", controller.LoginViaPhone)
		apiRoutes.POST("/verifyOtp", controller.VerifyOtp)
	}
}
