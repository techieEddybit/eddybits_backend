package dto

import (
	"time"
)

type GeneratorDetails struct {
	Make              string    `json:"make" bson:"make" binding:"required"`
	Generation        string    `json:"generation" bson:"generation" binding:"required"`
	Controller        string    `json:"controller" bson:"controller"`
	TotalRunningHours float64   `json:"total_running_hours" bson:"total_running_hours"`
	CTRatio           float64   `json:"ct_ratio" bson:"ct_ratio" binding:"required"`
	LastServiceDate   time.Time `json:"last_service_date" bson:"last_service_date" binding:"required"`
}

type EngineDetails struct {
	Make              string    `json:"make" bson:"make" binding:"required"`
	Model             string    `json:"model" bson:"model"`
	SerialNumber      string    `json:"serial_number" bson:"serial_number"`
	DateOfManufacture time.Time `json:"date_of_manufacture" bson:"date_of_manufacture"`
	RPM               float64   `json:"rpm" bson:"rpm"`
}

type FuelTankDetails struct {
	FuelTankType        string  `json:"fuel_tank_type" bson:"fuel_tank_type" binding:"required"`
	FuelCost            float64 `json:"fuel_cost" bson:"fuel_cost" binding:"required"`
	H1                  float64 `json:"h1" bson:"h1"`
	H2                  float64 `json:"h2" bson:"h2"`
	H3                  float64 `json:"h3" bson:"h3"`
	H4                  float64 `json:"h4" bson:"h4"`
	H5                  float64 `json:"h5" bson:"h5"`
	H6                  float64 `json:"h6" bson:"h6"`
	H7                  float64 `json:"h7" bson:"h7"`
	L1                  float64 `json:"l1" bson:"l1"`
	B1                  float64 `json:"b1" bson:"b1"`
	A                   float64 `json:"a" bson:"a"`
	B                   float64 `json:"b" bson:"b"`
	ActualWorkingVolume float64 `json:"actual_working_volume" bson:"actual_working_volume"`
	TotalTankVolume     float64 `json:"total_tank_volume" bson:"total_tank_volume"`
}

type BoardingDetails struct {
	UserId           string           `json:"user_id" bson:"user_id"`
	DeviceID         string           `json:"device_id" bson:"device_id" binding:"required"`
	Name             string           `json:"name" bson:"name" binding:"required"`
	GeneratorDetails GeneratorDetails `json:"generator_details" bson:"generator_details"`
	EngineDetails    EngineDetails    `json:"engine_details" bson:"engine_details"`
	InstallationDate time.Time        `json:"installation_date" bson:"installation_date"`
	DGType           string           `json:"dg_type" bson:"dg_type"`
	DGRating         float64          `json:"dg_rating" bson:"dg_rating"`
	BatteryVolt      float64          `json:"battery_volt" bson:"battery_volt"`
	FuelTankDetails  FuelTankDetails  `json:"fuel_tank_details" bson:"fuel_tank_details"`
	CreatedAt        time.Time        `json:"created_at" bson:"created_at"`
}

type IotDumpedData struct {
	ID              string                 `json:"_id" bson:"_id"`
	SignalStrength  string                 `json:"signal_strength" bson:"signal_strength"`
	DeviceID        string                 `json:"device_id" bson:"device_id"`
	GitHeadCommit   string                 `json:"git_head_commit" bson:"git_head_commit"`
	Wms             float64                `json:"Wms" bson:"Wms"`
	SoftwareVersion string                 `json:"software_version" bson:"software_version"`
	CreatedAt       map[string]interface{} `json:"created_at" bson:"created_at"`
	UpdatedAt       map[string]interface{} `json:"updated_at" bson:"updated_at"`
	EnersolMeter    EnersolMeterMfrr42101  `json:"enersol_meter_mfrr4210_1" bson:"enersol_meter_mfrr4210_1"`
	FuelSensor      FuelSensorTd150        `json:"fuel_sensor_td150" bson:"fuel_sensor_td150"`
	DataCollectedAt string                 `json:"data_collected_at" bson:"data_collected_at"`
}

type EnersolMeterMfrr42101 struct {
	A_y           string `json:"A_y" bson:"A_y"`
	Fwd_Wh        string `json:"Fwd_Wh" bson:"Fwd_Wh"`
	A_r           string `json:"A_r" bson:"A_r"`
	VLN           string `json:"VLN" bson:"VLN"`
	VA_r          string `json:"VA_r" bson:"VA_r"`
	VAR           string `json:"VAR" bson:"VAR"`
	VLLry         string `json:"VLLry" bson:"VLLry"`
	SxNy_Fwd_VARh string `json:"SxNy_Fwd_VARh" bson:"SxNy_Fwd_VARh"`
	VLNy          string `json:"VLNy" bson:"VLNy"`
	VLLbr         string `json:"VLLbr" bson:"VLLbr"`
	W             string `json:"W" bson:"W"`
	VAR_r         string `json:"VAR_r" bson:"VAR_r"`
	PF_y          string `json:"PF_y" bson:"PF_y"`
	VAR_y         string `json:"VAR_y" bson:"VAR_y"`
	W_b           string `json:"W_b" bson:"W_b"`
	A_b           string `json:"A_b" bson:"A_b"`
	W_y           string `json:"W_y" bson:"W_y"`
	PF_b          string `json:"PF_b" bson:"PF_b"`
	VLLyb         string `json:"VLLyb" bson:"VLLyb"`
	VA            string `json:"VA" bson:"VA"`
	PF            string `json:"PF" bson:"PF"`
	VLNb          string `json:"VLNb" bson:"VLNb"`
	W_r           string `json:"W_r" bson:"W_r"`
	A             string `json:"A" bson:"A"`
	VA_y          string `json:"VA_y" bson:"VA_y"`
	VLNr          string `json:"VLNr" bson:"VLNr"`
	VLL           string `json:"VLL" bson:"VLL"`
	PF_r          string `json:"PF_r" bson:"PF_r"`
	Hz            string `json:"Hz" bson:"Hz"`
	Fwd_VAh       string `json:"Fwd_VAh" bson:"Fwd_VAh"`
	VA_b          string `json:"VA_b" bson:"VA_b"`
	VAR_b         string `json:"VAR_b" bson:"VAR_b"`
}

type FuelSensorTd150 struct {
	HeightPer string `json:"height_per" bson:"height_per"`
}

type ProcessedMetrics struct {
	DataCollectedAt        string
	LiveFuelPercent        float64
	LiveFuelLiters         float64
	DeadFuelLiters         float64
	LiveDeadFuelPercentage float64
	LnVoltage              float64
	LLVoltage              float64
	AverageCurrent         float64
	PowerFactor            string
	Frequency              string
	KVAhGenerated          string
	WhGenerated            string
	LoadConnectedW         string
	LoadConnectedVAR       string
	LoadConnectedVA        string
	ConnectedLoadPercent   float64
	LastServiceDate        string
	NextServiceDate        string
	BatteryVoltage         float64
	VolumeWorking          float64
	VolumeTotal            float64
	GeneratorConnected     bool
	GeneratorRunningStatus bool
	BV                     float64
	RPM                    float64
	TotalRuntimeHours      float64
	EachDayEnergyGenerated float64
	TotalHoursLeft         float64
	DeviceID               string
	Name                   string
	Make                   string
	Rating                 float64
	EngineSerialNo         string
	GenerationModel        string
	EfficiencyKVAhPerL     float64
	LastRunDuration        string
	NextServiceDueOn       string
	Connected              bool
	Status                 string
}

type GeneratorRunningSession struct {
	StartTime   time.Time          `bson:"start_time"`
	EndTime     time.Time          `bson:"end_time"`
	Metrics     []ProcessedMetrics `bson:"metrics"`
	GeneratorID string             `bson:"generator_id"`
}
