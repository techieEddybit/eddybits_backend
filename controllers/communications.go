package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/techieEddybit/eddybits_backend/dto"
	service "github.com/techieEddybit/eddybits_backend/services"
)

func SendSms(c *gin.Context) {
	var smsRequest dto.SmsRequest
	if err := c.ShouldBindJSON(&smsRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid request payload"})
		return
	}
	result, err := service.SendSms(smsRequest)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Failed to send SMS"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": result})
}
