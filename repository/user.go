package repository

import (
	"context"
	"log"

	"github.com/techieEddybit/eddybits_backend/database"
	"github.com/techieEddybit/eddybits_backend/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetUserInfoByUserId(userId primitive.ObjectID) (models.User, error) {
	var collection = database.OpenConnection(client, "user")
	var user models.User
	err := collection.FindOne(context.TODO(), bson.M{"_id": userId}).Decode(&user)
	if err != nil {
		log.Printf("Error finding user: %v", err)
		return user, err
	}

	return user, nil
}

func GetUserByEmail(email string) (models.User, error) {
	var collection = database.OpenConnection(client, "user")
	var user models.User
	err := collection.FindOne(context.TODO(), bson.M{"email": email}).Decode(&user)
	return user, err
}

func GetUserByPhone(phone string) (models.User, error) {
	var collection = database.OpenConnection(client, "user")
	var user models.User
	err := collection.FindOne(context.TODO(), bson.M{"phone_number": phone}).Decode(&user)
	return user, err
}
