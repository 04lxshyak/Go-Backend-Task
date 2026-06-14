package service

import (
	"context"
	"errors"
	"time"

	"github.com/example/user-dob-api/internal/models"
	"github.com/example/user-dob-api/internal/repository"
)

var (
	ErrInvalidDOB = errors.New("dob must be a valid date in YYYY-MM-DD format")
	ErrFutureDOB  = errors.New("dob cannot be in the future")
)

type UserService struct {
	repo *repository.UserRepository
	now  func() time.Time
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{
		repo: repo,
		now:  time.Now,
	}
}

func (s *UserService) CreateUser(ctx context.Context, req models.UserRequest) (models.UserResponse, error) {
	dob, err := parseAndValidateDOB(req.DOB, s.now())
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.Create(ctx, req.Name, dob)
	if err != nil {
		return models.UserResponse{}, err
	}
	return toUserResponse(user), nil
}

func (s *UserService) GetUser(ctx context.Context, id int32) (models.UserWithAgeResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.UserWithAgeResponse{}, err
	}
	return toUserWithAgeResponse(user, s.now()), nil
}

func (s *UserService) UpdateUser(ctx context.Context, id int32, req models.UserRequest) (models.UserResponse, error) {
	dob, err := parseAndValidateDOB(req.DOB, s.now())
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.Update(ctx, id, req.Name, dob)
	if err != nil {
		return models.UserResponse{}, err
	}
	return toUserResponse(user), nil
}

func (s *UserService) DeleteUser(ctx context.Context, id int32) error {
	return s.repo.Delete(ctx, id)
}

func (s *UserService) ListUsers(ctx context.Context, page, limit int32) ([]models.UserWithAgeResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	users, err := s.repo.List(ctx, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}

	responses := make([]models.UserWithAgeResponse, 0, len(users))
	now := s.now()
	for _, user := range users {
		responses = append(responses, toUserWithAgeResponse(user, now))
	}
	return responses, nil
}

func parseAndValidateDOB(value string, now time.Time) (time.Time, error) {
	dob, err := ParseDOB(value)
	if err != nil {
		return time.Time{}, ErrInvalidDOB
	}
	if dob.After(now) {
		return time.Time{}, ErrFutureDOB
	}
	return dob, nil
}
