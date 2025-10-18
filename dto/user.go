package dto

import "time"

type LoginDetails struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token   string `json:"token"`
	UserId  string `json:"userId"`
	Message string `json:"message"`
}

type User struct {
	ID          string    `json:"_id,omitempty"`
	Name        string    `json:"name"`
	Password    string    `json:"password"`
	Email       string    `json:"email"`
	PhoneNumber string    `json:"phone_number"`
	Otp         string    `json:"otp,omitempty"`
	CreatedAt   time.Time `json:"created_at" `
	UpdatedAt   time.Time `json:"updated_at"`
}
