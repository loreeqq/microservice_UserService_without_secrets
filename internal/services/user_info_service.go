package services

import (
	"Amori/UserService/internal/repository"
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
)

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrInvalidUserId       = errors.New("invalid request")
	ErrInternalServerError = errors.New("internal server error")
)

type UserService struct {
	usersRepo *repository.UsersRepository
}

func NewUserService(usersRepo *repository.UsersRepository) *UserService {
	return &UserService{usersRepo: usersRepo}
}

type UserInfoInput struct {
	UserId string
}

type UserInfoResult struct {
	Email            string
	Name             string
	Surname          string
	PhoneNumber      string
	TelegramUsername string
	Address          string
}

type EditUserInput struct {
	Name             string
	Surname          string
	PhoneNumber      string
	TelegramUsername string
	Address          string
}

type EditUserResult struct {
	Name             string
	Surname          string
	PhoneNumber      string
	TelegramUsername string
	Address          string
}

func (s *UserService) ShowUserInfo(ctx context.Context, input UserInfoInput) (*UserInfoResult, error) {
	userId, err := uuid.Parse(input.UserId)
	if err != nil {
		return &UserInfoResult{}, ErrInvalidUserId
	}

	user, err := s.usersRepo.GetByID(ctx, userId)
	if errors.Is(err, sql.ErrNoRows) {
		return &UserInfoResult{}, ErrUserNotFound
	}
	if err != nil {
		return &UserInfoResult{}, ErrInternalServerError
	}

	return &UserInfoResult{
		Email:       user.Email,
		Name:        user.Name,
		Surname:     user.Surname,
		PhoneNumber: user.PhoneNumber,
	}, nil
}

func (s *UserService) EditUserInfo(ctx context.Context, userIdInput string, input EditUserInput) (EditUserResult, error) {
	userId, err := uuid.Parse(userIdInput)
	if err != nil {
		return EditUserResult{}, ErrInvalidUserId
	}

	userData, err := s.usersRepo.EditUser(
		ctx,
		userId,
		input.Name,
		input.Surname,
		input.PhoneNumber,
		input.TelegramUsername,
		input.Address,
	)
	if err != nil {
		return EditUserResult{}, ErrInternalServerError
	}

	return EditUserResult{
		Name:             userData.Name,
		Surname:          userData.Surname,
		PhoneNumber:      userData.PhoneNumber,
		TelegramUsername: userData.TelegramUsername,
		Address:          userData.Address,
	}, nil
}
