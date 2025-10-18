package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/techieEddybit/eddybits_backend/database"
	"github.com/techieEddybit/eddybits_backend/dto"
	"go.mongodb.org/mongo-driver/bson"
)

func GetGeneratorByUserId(userId string) ([]dto.BoardingDetails, error) {
	collection := database.OpenConnection(client, "generator")
	filter := bson.M{"user_id": userId}
	var results []dto.BoardingDetails

	cursor, err := collection.Find(context.TODO(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	if err := cursor.All(context.TODO(), &results); err != nil {
		return nil, err
	}
	return results, nil
}

func GetIotData(generatorId string) ([]dto.IotDumpedData, error) {
	collection := database.OpenConnection(client, "iot_data")
	filter := bson.M{"device_id": generatorId}
	var results []dto.IotDumpedData

	cursor, err := collection.Find(context.TODO(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	if err := cursor.All(context.TODO(), &results); err != nil {
		return nil, err
	}

	var last6Months []dto.IotDumpedData
	now := time.Now()
	sixMonthsAgo := now.AddDate(0, -6, 0)

	var rawDocs []bson.M
	rawCursor, err := collection.Find(context.TODO(), filter)
	if err != nil {
		return nil, err
	}
	defer rawCursor.Close(context.TODO())
	if err := rawCursor.All(context.TODO(), &rawDocs); err != nil {
		return nil, err
	}

	for i, data := range results {
		rawDoc := rawDocs[i]
		if _, ok := rawDoc["enersol_meter_mfrr4210_1"]; !ok {
			continue
		}
		collectedAtStr := data.DataCollectedAt
		collectedAtStr = strings.Replace(collectedAtStr, ":000", ".000", 1)
		collectedAt, err := time.Parse(time.RFC3339, collectedAtStr)
		if err != nil {
			continue
		}
		if collectedAt.After(sixMonthsAgo) {
			last6Months = append(last6Months, data)
		}
	}

	if len(last6Months) > 0 {
		runningCollection := database.OpenConnection(client, "iot_running_data")
		_, err := runningCollection.DeleteMany(context.TODO(), bson.M{"device_id": generatorId})
		if err != nil {
			return nil, err
		}

		var docs []interface{}
		for _, d := range last6Months {
			docs = append(docs, d)
		}
		_, err = runningCollection.InsertMany(context.TODO(), docs)
		if err != nil {
			return nil, err
		}
	}

	return last6Months, nil
}

func SaveGeneratorRunningSession(session dto.GeneratorRunningSession) error {
	collection := database.OpenConnection(client, "generator_running_data")
	filter := bson.M{
		"generator_id": session.GeneratorID,
		"start_time":   session.StartTime,
		"end_time":     session.EndTime,
	}
	count, err := collection.CountDocuments(context.TODO(), filter)
	if err != nil {
		fmt.Printf("Error checking for existing session: %v\n", err)
		return err
	}
	if count > 0 {
		fmt.Printf("Session already exists for GeneratorID: %s, Start: %v, End: %v\n", session.GeneratorID, session.StartTime, session.EndTime)
		return nil // Don't save duplicate
	}
	fmt.Printf("Saving GeneratorRunningSession for GeneratorID: %s, Start: %v, End: %v, MetricsCount: %d\n",
		session.GeneratorID, session.StartTime, session.EndTime, len(session.Metrics))
	res, err := collection.InsertOne(context.TODO(), session)
	if err != nil {
		fmt.Printf("Error saving GeneratorRunningSession: %v\n", err)
		return err
	}
	fmt.Printf("GeneratorRunningSession saved with MongoDB ID: %v\n", res.InsertedID)
	return nil
}
