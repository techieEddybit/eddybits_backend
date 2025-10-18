package routes

import (
	"github.com/gin-gonic/gin"
)

func AllRoutes(router *gin.Engine) {
	auth(router)
	generator(router)
	user(router)
	communications(router)
	router.Static("/download", "./")
}
