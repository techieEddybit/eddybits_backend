package dto

type SmsRequest struct {
	PhoneNumber string `json:"phone"`
	Message     string `json:"message"`
	Otp         string `json:"otp,omitempty"`
}
