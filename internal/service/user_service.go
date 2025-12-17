package service

import (
	"time"

	db "ainyx.com/db/sqlc"
	"ainyx.com/internal/models"
)

func CalculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	if now.YearDay() < dob.YearDay() {
		age--
	}
	return age
}

func ToPostResponse(u db.User) models.PostUserResponse {
	dob := u.Dob.Time
	
	return models.PostUserResponse{	
		ID:   u.ID,
		Name: u.Name,
		DOB:  dob,
	}
}

func ToUserResponse(u db.User) models.UserResponse {
	dob := u.Dob.Time

	return models.UserResponse{
		ID:   u.ID,
		Name: u.Name,
		DOB:  dob,
		Age:  CalculateAge(dob),
	}
}