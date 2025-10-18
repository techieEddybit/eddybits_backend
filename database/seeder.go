package database

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func SeedDatabase() {
	fmt.Println("Starting IOT data seeding...")
	client := GetClient()
	ctx := context.TODO()
	SeedIOTDataFromJSON(client, ctx)
	SeedGeneratorDataFromJSON(client, ctx)
	fmt.Println("IOT data seeding completed successfully!")
}

func convertObjectID(doc map[string]interface{}) map[string]interface{} {
	if idInterface, ok := doc["_id"].(map[string]interface{}); ok {
		if oidStr, ok := idInterface["$oid"].(string); ok {
			if objectID, err := primitive.ObjectIDFromHex(oidStr); err == nil {
				doc["_id"] = objectID
			} else {
				delete(doc, "_id")
			}
		}
	}
	return doc
}

func SeedIOTDataFromJSON(client *mongo.Client, ctx context.Context) {
	fmt.Println("Seeding iot_data from dummy1.json and dummy2.json ...")
	collection := client.Database("eddybits").Collection("iot_data")

	jsonFiles := []string{"dummydata/dummy_test.json"}
	for _, filePath := range jsonFiles {
		file, err := os.Open(filePath)
		if err != nil {
			log.Printf("Error opening %s: %v", filePath, err)
			continue
		}
		defer file.Close()

		reader := bufio.NewReader(file)
		dec := json.NewDecoder(reader)

		t, err := dec.Token()
		if err != nil || t != json.Delim('[') {
			log.Printf("%s is not a valid JSON array: %v", filePath, err)
			continue
		}

		batch := make([]interface{}, 0, 1000)
		count := 0
		for dec.More() {
			var doc map[string]interface{}
			if err := dec.Decode(&doc); err != nil {
				log.Printf("Error decoding JSON in %s: %v", filePath, err)
				continue
			}
			doc = convertObjectID(doc)
			batch = append(batch, doc)
			if len(batch) >= 1000 {
				_, err := collection.InsertMany(ctx, batch)
				if err != nil {
					log.Printf("Error inserting batch into iot_data: %v", err)
				} else {
					count += len(batch)
				}
				batch = batch[:0]
			}
		}
		if len(batch) > 0 {
			_, err := collection.InsertMany(ctx, batch)
			if err != nil {
				log.Printf("Error inserting final batch into iot_data: %v", err)
			} else {
				count += len(batch)
			}
		}
		fmt.Printf("Seeded %d documents from %s into iot_data\n", count, filePath)
	}
}

func SeedGeneratorDataFromJSON(client *mongo.Client, ctx context.Context) {
	fmt.Println("Seeding generator data from generator_seed.json ...")
	collection := client.Database("eddybits").Collection("generator")
	filePath := "dummydata/generator_seed.json"
	file, err := os.Open(filePath)
	if err != nil {
		log.Printf("Error opening %s: %v", filePath, err)
		return
	}
	defer file.Close()
	dec := json.NewDecoder(file)
	t, err := dec.Token()
	if err != nil || t != json.Delim('[') {
		log.Printf("%s is not a valid JSON array: %v", filePath, err)
		return
	}
	batch := make([]interface{}, 0, 100)
	count := 0
	for dec.More() {
		var doc map[string]interface{}
		if err := dec.Decode(&doc); err != nil {
			log.Printf("Error decoding JSON in %s: %v", filePath, err)
			continue
		}
		batch = append(batch, doc)
	}
	if len(batch) > 0 {
		_, err := collection.InsertMany(ctx, batch)
		if err != nil {
			log.Printf("Error inserting generator data: %v", err)
		} else {
			count += len(batch)
		}
	}
	fmt.Printf("Seeded %d documents from %s into generator\n", count, filePath)
}
