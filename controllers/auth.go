package controllers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/techieEddybit/eddybits_backend/dto"
	services "github.com/techieEddybit/eddybits_backend/services"
	"github.com/techieEddybit/eddybits_backend/utils"
)

func Signup(c *gin.Context) {
	var user dto.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid request payload"})
		return
	}
	result, err := services.Signup(user)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "data": result})
}

func Login(c *gin.Context) {
	var loginDetails dto.LoginDetails
	if err := c.ShouldBindJSON(&loginDetails); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid request payload"})
		return
	}
	result, err := services.Login(loginDetails)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "data": result})
}

func LoginViaPhone(c *gin.Context) {
	var smsRequest dto.SmsRequest

	if err := c.ShouldBindJSON(&smsRequest); err != nil {
		log.Printf("services.LoginViaPhone | Error binding JSON: %v", err.Error())

		utils.CreateErrorApiResponse(c, http.StatusInternalServerError, "failure", "Something went wrong", nil)
		return
	}
	_, err := services.LoginViaPhone(smsRequest)
	if err != nil {
		utils.CreateErrorApiResponse(c, http.StatusBadRequest, "failure", err.Error(), nil)
		return
	}
	utils.CreateSuccessApiResponse(c, http.StatusOK, "success", "Successfully sent OTP", nil)
}

func VerifyOtp(c *gin.Context) {
	var smsRequest dto.SmsRequest
	if err := c.ShouldBindJSON(&smsRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid request payload"})
		return
	}
	result, err := services.VerifyOtp(smsRequest)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "success", "data": result})
}
