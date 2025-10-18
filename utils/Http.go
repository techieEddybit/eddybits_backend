package utils

import (
	"github.com/gin-gonic/gin"
	"github.com/techieEddybit/eddybits_backend/dto"
)

func CreateSuccessApiResponse(c *gin.Context, code int, status string, message string, data interface{}) {
	c.JSON(code, dto.ApiResponse{
		Status:  status,
		Message: message,
		Data:    data,
	})
}

func CreateErrorApiResponse(c *gin.Context, code int, status string, message string, data interface{}) {
	c.JSON(code, dto.ApiResponse{
		Status:  status,
		Message: message,
		Data:    data,
	})
}
