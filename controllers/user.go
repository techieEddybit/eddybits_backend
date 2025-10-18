package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	service "github.com/techieEddybit/eddybits_backend/services"
)

func GetUserInfoByUserId(c *gin.Context) {
	userId := c.Param("user_id")
	result, err := service.GetUserInfoByUserId(userId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "data": result, "message": "Successfully fetched"})
}
