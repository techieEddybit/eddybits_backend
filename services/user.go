package services

import (
	"github.com/techieEddybit/eddybits_backend/dto"
	"github.com/techieEddybit/eddybits_backend/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetUserInfoByUserId(userId string) (dto.User, error) {
	var userInfo dto.User
	objID, err := primitive.ObjectIDFromHex(userId)
	if err != nil {
		return userInfo, err
	}
	userDetail, err := repository.GetUserInfoByUserId(objID)
	if err != nil {
		return userInfo, err
	}
	userInfo.Email = userDetail.Email
	userInfo.Name = userDetail.Name
	return userInfo, nil
}
