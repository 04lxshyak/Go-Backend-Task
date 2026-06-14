package service

import (
	"time"

	db "github.com/example/user-dob-api/db/sqlc"
	"github.com/example/user-dob-api/internal/models"
)

func toUserResponse(user db.User) models.UserResponse {
	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  FormatDOB(user.Dob.Time),
	}
}

func toUserWithAgeResponse(user db.User, now time.Time) models.UserWithAgeResponse {
	return models.UserWithAgeResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  FormatDOB(user.Dob.Time),
		Age:  CalculateAge(user.Dob.Time, now),
	}
}
