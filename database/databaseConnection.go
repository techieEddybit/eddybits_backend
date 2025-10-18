package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var client *mongo.Client

// Initialize MongoDB connection with proper configuration
func InitMongoDB() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	MongoDb := os.Getenv("MONGO_URL")
	if MongoDb == "" {
		log.Fatal("MONGO_URL environment variable is not set")
	}

	// Configure connection options
	clientOptions := options.Client().ApplyURI(MongoDb)
	clientOptions.SetMaxPoolSize(20)
	clientOptions.SetMinPoolSize(5)
	clientOptions.SetMaxConnIdleTime(30 * time.Second)
	clientOptions.SetConnectTimeout(10 * time.Second)
	clientOptions.SetSocketTimeout(30 * time.Second)

	// Use the modern API instead of deprecated mongo.NewClient
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err = mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}

	// Ping the database to verify connection
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal("Failed to ping MongoDB:", err)
	}

	fmt.Println("MongoDb Connected Successfully")
}

// Get MongoDB client instance
func GetClient() *mongo.Client {
	if client == nil {
		InitMongoDB()
	}
	return client
}

// Legacy function for backward compatibility
func DBInstance() *mongo.Client {
	return GetClient()
}

func OpenConnection(client *mongo.Client, collectionName string) *mongo.Collection {
	var collection *mongo.Collection = client.Database("eddybits").Collection(collectionName)
	return collection
}

// Graceful shutdown function
func DisconnectMongoDB() {
	if client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := client.Disconnect(ctx); err != nil {
			log.Printf("Error disconnecting from MongoDB: %v", err)
		} else {
			fmt.Println("MongoDB connection closed successfully")
		}
	}
}
