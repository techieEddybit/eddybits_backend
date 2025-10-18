package services

import (
	"fmt"
	"strconv"
	"time"

	"github.com/techieEddybit/eddybits_backend/dto"
	"github.com/techieEddybit/eddybits_backend/repository"
	"github.com/techieEddybit/eddybits_backend/utils"
)

func GetGeneratorByUserId(userId string) ([]dto.BoardingDetails, error) {
	modelResults, err := repository.GetGeneratorByUserId(userId)
	if err != nil {
		return nil, err
	}

	var dtoResults []dto.BoardingDetails
	for _, model := range modelResults {
		dtoResults = append(dtoResults, dto.BoardingDetails{
			UserId:           model.UserId,
			DeviceID:         model.DeviceID,
			Name:             model.Name,
			GeneratorDetails: dto.GeneratorDetails(model.GeneratorDetails),
			EngineDetails:    dto.EngineDetails(model.EngineDetails),
			InstallationDate: model.InstallationDate,
			DGType:           model.DGType,
			DGRating:         model.DGRating,
			BatteryVolt:      model.BatteryVolt,
			FuelTankDetails:  dto.FuelTankDetails(model.FuelTankDetails),
			CreatedAt:        model.CreatedAt,
		})
	}
	return dtoResults, nil
}

func GetIotData(generatorId string) ([]dto.IotDumpedData, error) {
	last6Months, err := repository.GetIotData(generatorId)
	if err != nil {
		return nil, err
	}

	return last6Months, nil
}

func ProcessMetrics(iotDataList []dto.IotDumpedData, generatorDetails dto.BoardingDetails) []dto.ProcessedMetrics {
	processedResults := []dto.ProcessedMetrics{}
	var sessionMetrics []dto.ProcessedMetrics
	var runStartTime, runEndTime time.Time
	var isRunning bool

	fmt.Printf("ProcessMetrics called with %d IoT data points\n", len(iotDataList))

	for idx, iotData := range iotDataList {
		fmt.Printf("Processing IoT Data Index: %d, DataCollectedAt: %s, Wms: %v\n", idx, iotData.DataCollectedAt, iotData.Wms)

		// --- Calculations ---
		// Fuel
		liveFuelPercent := 0.0
		if iotData.FuelSensor.HeightPer != "" {
			val, err := strconv.ParseFloat(iotData.FuelSensor.HeightPer, 64)
			fmt.Printf("Parsed liveFuelPercent: %v, error: %v\n", val, err)
			if err == nil {
				liveFuelPercent = val
			}
		}
		volumeWorking := generatorDetails.FuelTankDetails.ActualWorkingVolume
		volumeTotal := generatorDetails.FuelTankDetails.TotalTankVolume
		liveFuelLiters := (liveFuelPercent / 100) * volumeWorking
		deadFuelLiters := volumeTotal - volumeWorking
		liveDeadFuelPercentage := 0.0
		if volumeTotal > 0 {
			liveDeadFuelPercentage = (deadFuelLiters / volumeTotal) * 100
		}
		fmt.Printf("Fuel Calculations: liveFuelPercent=%v, liveFuelLiters=%v, deadFuelLiters=%v, liveDeadFuelPercentage=%v\n",
			liveFuelPercent, liveFuelLiters, deadFuelLiters, liveDeadFuelPercentage)

		// Electrical
		LnVoltage, _ := strconv.ParseFloat(iotData.EnersolMeter.VLN, 64)
		LLVoltage, _ := strconv.ParseFloat(iotData.EnersolMeter.VLL, 64)
		AverageCurrent, _ := strconv.ParseFloat(iotData.EnersolMeter.A, 64)
		PowerFactor := iotData.EnersolMeter.PF
		Frequency, _ := strconv.ParseFloat(iotData.EnersolMeter.Hz, 64)
		KVAhGenerated, _ := strconv.ParseFloat(iotData.EnersolMeter.Fwd_VAh, 64)
		KVAhGenerated = KVAhGenerated / 1000
		WhGenerated := iotData.EnersolMeter.Fwd_Wh
		LoadConnectedW := iotData.EnersolMeter.W
		LoadConnectedVAR := iotData.EnersolMeter.VAR
		LoadConnectedVA := iotData.EnersolMeter.VA
		RPM := Frequency * 60
		fmt.Printf("Electrical Calculations: LnVoltage=%v, LLVoltage=%v, AverageCurrent=%v, PowerFactor=%v, Frequency=%v, KVAhGenerated=%v, RPM=%v\n",
			LnVoltage, LLVoltage, AverageCurrent, PowerFactor, Frequency, KVAhGenerated, RPM)

		LoadConnectedVAFloat, _ := strconv.ParseFloat(iotData.EnersolMeter.VA, 64)
		ConnectedLoadPercent := 0.0
		if generatorDetails.DGRating != 0 {
			ConnectedLoadPercent = (LoadConnectedVAFloat / (10 * generatorDetails.DGRating))
		}
		fmt.Printf("ConnectedLoadPercent calculation: %v\n", ConnectedLoadPercent)

		// Service Dates
		lastServiceDate := ""
		nextServiceDate := ""
		if !generatorDetails.GeneratorDetails.LastServiceDate.IsZero() {
			lastServiceDate = generatorDetails.GeneratorDetails.LastServiceDate.Format("02/Jan/06")
			nextServiceDate = generatorDetails.GeneratorDetails.LastServiceDate.AddDate(0, 6, 0).Format("02/Jan/06")
		}
		fmt.Printf("Service Dates: lastServiceDate=%v, nextServiceDate=%v\n", lastServiceDate, nextServiceDate)

		batteryVoltage := generatorDetails.BatteryVolt
		fmt.Printf("BatteryVoltage: %v\n", batteryVoltage)

		// Generator Connected & Running Status
		generatorConnected := false
		collectedAt, _ := utils.ParseTime(iotData.DataCollectedAt)
		if iotData.Wms > 0 && time.Since(collectedAt) <= 10*time.Minute {
			generatorConnected = true
		}
		generatorRunningStatus := iotData.Wms > 0
		fmt.Printf("GeneratorConnected: %v, GeneratorRunningStatus: %v\n", generatorConnected, generatorRunningStatus)

		// --- Running session detection ---
		wms := iotData.Wms
		if wms > 0 && !isRunning {
			runStartTime = collectedAt
			isRunning = true
			sessionMetrics = []dto.ProcessedMetrics{}
			fmt.Printf("Generator started running at: %v\n", runStartTime)
		}
		if isRunning {
			metrics := dto.ProcessedMetrics{
				DataCollectedAt:        utils.FormatDate(iotData.DataCollectedAt),
				LiveFuelPercent:        liveFuelPercent,
				LiveFuelLiters:         liveFuelLiters,
				DeadFuelLiters:         deadFuelLiters,
				LiveDeadFuelPercentage: liveDeadFuelPercentage,
				LnVoltage:              LnVoltage,
				LLVoltage:              LLVoltage,
				AverageCurrent:         AverageCurrent,
				PowerFactor:            PowerFactor,
				Frequency:              iotData.EnersolMeter.Hz,
				KVAhGenerated:          fmt.Sprintf("%f", KVAhGenerated),
				WhGenerated:            WhGenerated,
				LoadConnectedW:         LoadConnectedW,
				LoadConnectedVAR:       LoadConnectedVAR,
				LoadConnectedVA:        LoadConnectedVA,
				ConnectedLoadPercent:   ConnectedLoadPercent,
				LastServiceDate:        lastServiceDate,
				NextServiceDate:        nextServiceDate,
				BatteryVoltage:         batteryVoltage,
				VolumeWorking:          volumeWorking,
				VolumeTotal:            volumeTotal,
				GeneratorConnected:     generatorConnected,
				GeneratorRunningStatus: generatorRunningStatus,
				BV:                     batteryVoltage,
				RPM:                    RPM,
				TotalRuntimeHours:      0, // will be set at session end
				EachDayEnergyGenerated: 0, // set if needed
				TotalHoursLeft:         0, // set if needed

				// Added fields from GeneratorCard
				DeviceID:           generatorDetails.DeviceID,
				Name:               generatorDetails.Name,
				Make:               generatorDetails.GeneratorDetails.Make,
				Rating:             generatorDetails.DGRating,
				EngineSerialNo:     generatorDetails.EngineDetails.SerialNumber,
				GenerationModel:    generatorDetails.GeneratorDetails.Generation,
				EfficiencyKVAhPerL: 0,  // calculated below
				LastRunDuration:    "", // calculated below
				NextServiceDueOn:   nextServiceDate,
				Connected:          generatorConnected,
				Status:             utils.StatusString(generatorRunningStatus),
			}
			// Calculate efficiency
			kvah, err1 := strconv.ParseFloat(metrics.KVAhGenerated, 64)
			if err1 == nil && metrics.LiveFuelLiters > 0 {
				metrics.EfficiencyKVAhPerL = kvah / metrics.LiveFuelLiters
			}
			// Calculate last run duration if possible
			if len(sessionMetrics) > 0 {
				prevTime, err1 := utils.ParseTime(sessionMetrics[len(sessionMetrics)-1].DataCollectedAt)
				currTime, err2 := utils.ParseTime(metrics.DataCollectedAt)
				if err1 == nil && err2 == nil {
					metrics.LastRunDuration = currTime.Sub(prevTime).String()
				}
			}
			sessionMetrics = append(sessionMetrics, metrics)
		}
		if wms == 0 && isRunning {
			runEndTime = collectedAt
			isRunning = false
			duration := runEndTime.Sub(runStartTime).Hours()
			for i := range sessionMetrics {
				sessionMetrics[i].TotalRuntimeHours = duration
			}
			session := dto.GeneratorRunningSession{
				StartTime:   runStartTime,
				EndTime:     runEndTime,
				Metrics:     sessionMetrics,
				GeneratorID: generatorDetails.DeviceID,
			}
			fmt.Printf("Attempting to save running session: GeneratorID=%s, Start=%v, End=%v, MetricsCount=%d\n",
				session.GeneratorID, session.StartTime, session.EndTime, len(session.Metrics))
			err := repository.SaveGeneratorRunningSession(session)
			if err != nil {
				fmt.Printf("Failed to save running session: %v\n", err)
			} else {
				fmt.Printf("Running session saved successfully for GeneratorID=%s\n", session.GeneratorID)
			}
			sessionMetrics = nil
		}

		// Add to processedResults (for API response)
		if isRunning && len(sessionMetrics) > 0 {
			processedResults = append(processedResults, sessionMetrics[len(sessionMetrics)-1])
		} else {
			metrics := dto.ProcessedMetrics{
				DataCollectedAt:        utils.FormatDate(iotData.DataCollectedAt),
				LiveFuelPercent:        liveFuelPercent,
				LiveFuelLiters:         liveFuelLiters,
				DeadFuelLiters:         deadFuelLiters,
				LiveDeadFuelPercentage: liveDeadFuelPercentage,
				LnVoltage:              LnVoltage,
				LLVoltage:              LLVoltage,
				AverageCurrent:         AverageCurrent,
				PowerFactor:            PowerFactor,
				Frequency:              iotData.EnersolMeter.Hz,
				KVAhGenerated:          fmt.Sprintf("%f", KVAhGenerated),
				WhGenerated:            WhGenerated,
				LoadConnectedW:         LoadConnectedW,
				LoadConnectedVAR:       LoadConnectedVAR,
				LoadConnectedVA:        LoadConnectedVA,
				ConnectedLoadPercent:   ConnectedLoadPercent,
				LastServiceDate:        lastServiceDate,
				NextServiceDate:        nextServiceDate,
				BatteryVoltage:         batteryVoltage,
				VolumeWorking:          volumeWorking,
				VolumeTotal:            volumeTotal,
				GeneratorConnected:     generatorConnected,
				GeneratorRunningStatus: generatorRunningStatus,
				BV:                     batteryVoltage,
				RPM:                    RPM,
				TotalRuntimeHours:      0,
				EachDayEnergyGenerated: 0,
				TotalHoursLeft:         0,

				DeviceID:           generatorDetails.DeviceID,
				Name:               generatorDetails.Name,
				Make:               generatorDetails.GeneratorDetails.Make,
				Rating:             generatorDetails.DGRating,
				EngineSerialNo:     generatorDetails.EngineDetails.SerialNumber,
				GenerationModel:    generatorDetails.GeneratorDetails.Generation,
				EfficiencyKVAhPerL: 0,
				LastRunDuration:    "",
				NextServiceDueOn:   nextServiceDate,
				Connected:          generatorConnected,
				Status:             utils.StatusString(generatorRunningStatus),
			}
			kvah, err1 := strconv.ParseFloat(metrics.KVAhGenerated, 64)
			if err1 == nil && metrics.LiveFuelLiters > 0 {
				metrics.EfficiencyKVAhPerL = kvah / metrics.LiveFuelLiters
			}
			processedResults = append(processedResults, metrics)
		}
	}

	fmt.Printf("ProcessMetrics finished, returning %d processed results\n", len(processedResults))
	return processedResults
}

func GetProcessedMetricsByUserId(userId string) ([]dto.ProcessedMetrics, error) {
	generators, err := GetGeneratorByUserId(userId)
	if err != nil {
		return nil, err
	}
	var allMetrics []dto.ProcessedMetrics
	for _, gen := range generators {
		iotDataList, err := GetIotData(gen.DeviceID)
		if err != nil {
			continue
		}
		metrics := ProcessMetrics(iotDataList, gen)
		allMetrics = append(allMetrics, metrics...)
	}
	return allMetrics, nil
}
