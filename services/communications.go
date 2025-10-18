package services

import (
	"fmt"
	"os"

	"github.com/techieEddybit/eddybits_backend/dto"
	"github.com/techieEddybit/eddybits_backend/utils"
	"github.com/twilio/twilio-go"
	api "github.com/twilio/twilio-go/rest/api/v2010"
)

func SendSms(smsRequest dto.SmsRequest) (string, error) {
	if !utils.ValidatePhone(smsRequest.PhoneNumber) {
		return "", fmt.Errorf("Invalid phone number format")
	}
	if len(smsRequest.Message) == 0 {
		return "", fmt.Errorf("Message cannot be empty")
	}
	from := os.Getenv("TWILIO_PHONE_NUMBER")
	if from == "" {
		return "", fmt.Errorf("Twilio phone number not configured")
	}
	client := twilio.NewRestClient()
	params := &api.CreateMessageParams{}
	params.SetBody(smsRequest.Message)
	params.SetFrom(from)
	params.SetTo(smsRequest.PhoneNumber)
	resp, err := client.Api.CreateMessage(params)
	if err != nil {
		return "", fmt.Errorf("Twilio error: %v", err)
	}
	if resp.Body != nil {
		return "Successfully sent SMS", nil
	}
	return "", fmt.Errorf("Unknown error sending SMS")
}
