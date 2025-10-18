package models

import (
	"time"
)

type User struct {
	ID                string    `bson:"_id,omitempty"`
	Name              string    `bson:"name"`
	Password          string    `bson:"password"`
	Email             string    `bson:"email"`
	PhoneNumber       string    `bson:"phone_number"`
	Otp               string    `bson:"otp,omitempty"`
	OtpExpiry         time.Time `bson:"otp_expiry,omitempty"`
	OtpFailedAttempts int       `bson:"otp_failed_attempts,omitempty"`
	CreatedAt         time.Time `bson:"created_at" `
	UpdatedAt         time.Time `bson:"updated_at"`
}

type LoginDetails struct {
	Email    string `bson:"email"`
	Password string `bson:"password"`
}

type LoginResponse struct {
	Token   string `bson:"token"`
	UserId  string `bson:"userId"`
	Message string `bson:"message"`
}
