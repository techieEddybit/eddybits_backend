package repository

import (
	"context"
	"time"

	"github.com/techieEddybit/eddybits_backend/database"
	"github.com/techieEddybit/eddybits_backend/dto"
	"github.com/techieEddybit/eddybits_backend/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var client *mongo.Client = database.DBInstance()

func Signup(user models.User) (string, error) {
	var collection = database.OpenConnection(client, "user")

	_, err := collection.InsertOne(context.TODO(), user)
	if err != nil {
		return "", err
	}

	return "Successfully signed up", nil
}

func Login(loginDetails dto.LoginDetails) (models.User, error) {
	var collection = database.OpenConnection(client, "user")
	var user models.User

	err := collection.FindOne(context.TODO(), bson.M{"email": loginDetails.Email}).Decode(&user)
	if err != nil {
		return user, err
	}
	return user, nil
}

func LoginViaPhone(request dto.SmsRequest, otp string) (string, error) {
	var collection = database.OpenConnection(client, "user")
	var user models.User
	err := collection.FindOne(context.TODO(), bson.M{"phone_number": request.PhoneNumber}).Decode(&user)
	if err != nil {
		return "", err
	}
	objUserID, _ := primitive.ObjectIDFromHex(user.ID)

	user.Otp = otp
	update := bson.M{"$set": bson.M{"otp": user.Otp, "updated_at": time.Now()}}

	_, err = collection.UpdateOne(context.TODO(), bson.M{"_id": objUserID}, update)
	if err != nil {
		return "", err
	}

	return "Successfully sent", nil
}
func GetUserByPhoneNumber(phoneNumber string) (models.User, error) {
	var collection = database.OpenConnection(client, "user")
	var user models.User
	err := collection.FindOne(context.TODO(), bson.M{"phone_number": phoneNumber}).Decode(&user)
	if err != nil {
		return user, err
	}
	objUserID, _ := primitive.ObjectIDFromHex(user.ID)
	update := bson.M{
		"$unset": bson.M{"otp": ""},
		"$set":   bson.M{"updated_at": time.Now()},
	}
	collection.UpdateOne(context.TODO(), bson.M{"_id": objUserID}, update)
	return user, nil
}
