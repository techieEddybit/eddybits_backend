package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	service "github.com/techieEddybit/eddybits_backend/services"
)

func GetGeneratorByUserId(c *gin.Context) {
	userIDFromToken, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	result, err := service.GetProcessedMetricsByUserId(userIDFromToken.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":           "success",
		"total_generators": len(result),
		"data":             result,
	})
}
