package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

// DeviceData represents the IoT device data structure
type DeviceData struct {
	ID               string `json:"_id"`
	UserID           string `json:"user_id"`
	DeviceID         string `json:"device_id"`
	SignalStrength   string `json:"signal_strength"`
	ProcessedMetrics struct {
		AverageLLVoltage     float64 `json:"average_L_L_voltage"`
		CurrentVoltage       float64 `json:"current_voltage"`
		AverageCurrent       float64 `json:"average_current"`
		PowerFactor          float64 `json:"power_factor"`
		LoadConnectedW       float64 `json:"load_connected_W"`
		ConnectedLoadPercent float64 `json:"connected_load_percent"`
	} `json:"processed_metrics"`
	FuelSensor struct {
		HeightPercent float64 `json:"height_per"`
	} `json:"fuel_sensor"`
}

func main() {
	// Replace with your actual user ID and device ID
	userID := "your-user-id"
	deviceID := "your-device-id"

	// Example 1: Get processed IoT data for a specific device
	url := fmt.Sprintf("http://your-api-host/processed-data/%s/%s", userID, deviceID)
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Error making request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		return
	}

	var deviceData DeviceData
	if err := json.Unmarshal(body, &deviceData); err != nil {
		fmt.Printf("Error parsing JSON: %v\n", err)
		return
	}

	// Now you can access the IoT data
	fmt.Printf("Device Signal Strength: %s\n", deviceData.SignalStrength)
	fmt.Printf("Current Voltage: %.2f\n", deviceData.ProcessedMetrics.CurrentVoltage)
	fmt.Printf("Average Current: %.2f\n", deviceData.ProcessedMetrics.AverageCurrent)
	fmt.Printf("Power Factor: %.2f\n", deviceData.ProcessedMetrics.PowerFactor)
	fmt.Printf("Load Connected (W): %.2f\n", deviceData.ProcessedMetrics.LoadConnectedW)
	fmt.Printf("Fuel Level %%: %.2f\n", deviceData.FuelSensor.HeightPercent)
}
