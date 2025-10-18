package services

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/techieEddybit/eddybits_backend/dto"
	"github.com/techieEddybit/eddybits_backend/models"
	"github.com/techieEddybit/eddybits_backend/repository"
	"github.com/techieEddybit/eddybits_backend/utils"
)

func getJWTSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Println("WARNING: JWT_SECRET environment variable not set. Using default insecure secret.")
		secret = "default_insecure_secret"
	}
	return []byte(secret)
}

func Signup(user dto.User) (dto.LoginResponse, error) {
	var resp dto.LoginResponse
	if !utils.ValidateEmail(user.Email) {
		return resp, fmt.Errorf("Invalid email format")
	}
	if !utils.ValidatePhone(user.PhoneNumber) {
		return resp, fmt.Errorf("Invalid phone number format")
	}
	if !utils.ValidatePasswordStrength(user.Password) {
		return resp, fmt.Errorf("Password must be at least 8 characters and contain both letters and numbers")
	}
	if _, err := repository.GetUserByEmail(user.Email); err == nil {
		return resp, fmt.Errorf("Email already registered")
	}
	if _, err := repository.GetUserByPhone(user.PhoneNumber); err == nil {
		return resp, fmt.Errorf("Phone number already registered")
	}
	hashPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		return resp, fmt.Errorf("Failed to hash password")
	}
	var userModel models.User
	userModel.Name = user.Name
	userModel.Email = user.Email
	userModel.Password = hashPassword
	userModel.PhoneNumber = user.PhoneNumber
	userModel.CreatedAt = time.Now().Local()
	userModel.UpdatedAt = time.Now().Local()
	_, err = repository.Signup(userModel)
	if err != nil {
		return resp, fmt.Errorf("Failed to signup user")
	}

	claims := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.StandardClaims{
		Issuer:    userModel.ID,
		ExpiresAt: time.Now().Add(time.Hour * 24).Unix(),
	})
	privateKey := getJWTSecret()
	token, err := claims.SignedString(privateKey)
	if err != nil {
		return resp, fmt.Errorf("Failed to sign token")
	}
	resp.UserId = userModel.ID
	resp.Token = token
	resp.Message = "Signup successful"
	return resp, nil
}

func Login(loginDetails dto.LoginDetails) (dto.LoginResponse, error) {
	var loginResponse dto.LoginResponse
	userDetail, err := repository.Login(loginDetails)
	if err != nil {
		return loginResponse, fmt.Errorf("Invalid credentials")
	}
	if !utils.VerifyPassword(loginDetails.Password, string(userDetail.Password)) {
		return loginResponse, fmt.Errorf("Invalid credentials")
	}
	claims := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.StandardClaims{
		Issuer:    userDetail.ID,
		ExpiresAt: time.Now().Add(time.Hour * 24).Unix(),
	})
	privateKey := getJWTSecret()
	token, err := claims.SignedString(privateKey)
	if err != nil {
		return loginResponse, fmt.Errorf("Failed to sign token")
	}
	loginResponse.UserId = userDetail.ID
	loginResponse.Token = token
	loginResponse.Message = "Successfully logged in"
	return loginResponse, nil
}

func LoginViaPhone(request dto.SmsRequest) (string, error) {
	otp := utils.GenerateRandomNumber()
	_, err := repository.LoginViaPhone(request, otp)
	if err != nil {
		return "", err
	}
	message := fmt.Sprintf("Otp for login from Eddybits Innovation %s", otp)
	request.Message = message
	res, err := SendSms(request)
	if err != nil {
		return "", err
	}
	return res, nil
}

func VerifyOtp(smsRequest dto.SmsRequest) (dto.LoginResponse, error) {
	var otpResponse dto.LoginResponse
	user, err := repository.GetUserByPhoneNumber(smsRequest.PhoneNumber)
	if err != nil {
		return otpResponse, fmt.Errorf("Invalid phone number or OTP")
	}
	if user.OtpExpiry.IsZero() || time.Now().After(user.OtpExpiry) {
		return otpResponse, fmt.Errorf("OTP expired. Please request a new one.")
	}
	if smsRequest.Otp != user.Otp {
		return otpResponse, fmt.Errorf("Invalid phone number or OTP")
	}
	claims := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.StandardClaims{
		Issuer:    user.ID,
		ExpiresAt: time.Now().Add(time.Hour * 24).Unix(),
	})
	privateKey := getJWTSecret()
	token, err := claims.SignedString(privateKey)
	if err != nil {
		return otpResponse, fmt.Errorf("Failed to sign token")
	}
	otpResponse.UserId = user.ID
	otpResponse.Token = token
	otpResponse.Message = "Successfully Verified"
	return otpResponse, nil
}
