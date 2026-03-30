package services

import (
	"Amori/UserService/internal/models"
	"Amori/UserService/internal/repository"
	"Amori/UserService/internal/security"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var (
	ErrEmailAlreadyUsed    = errors.New("email already used")
	ErrInvalidCredentials  = errors.New("incorrect email or password")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
)

type AuthService struct {
	usersRepo   *repository.UsersRepository
	sessionRepo *repository.SessionRepository
	tokenMng    security.TokenManager
}

func NewAuthService(
	usersRepo *repository.UsersRepository,
	sessionRepo *repository.SessionRepository,
	tokenMng security.TokenManager,
) *AuthService {
	return &AuthService{
		usersRepo:   usersRepo,
		sessionRepo: sessionRepo,
		tokenMng:    tokenMng,
	}
}

type UserRegisterInput struct {
	Email       string
	Password    string
	Name        string
	Surname     string
	PhoneNumber string
}

type UserLoginInput struct {
	Email    string
	Password string
}

type UserRegisterResult struct {
	User         models.User
	AccessToken  string
	RefreshToken string
}

type UserLoginResult struct {
	AccessToken  string
	RefreshToken string
}

func (s *AuthService) Register(ctx context.Context, input UserRegisterInput) (UserRegisterResult, error) {
	_, err := s.usersRepo.GetByEmail(ctx, input.Email)

	var userData UserRegisterResult

	if errors.Is(err, sql.ErrNoRows) {
		userData.User.Email = input.Email
		userData.User.Name = input.Name
		userData.User.Surname = input.Surname
		userData.User.PhoneNumber = input.PhoneNumber

		userData.User.PasswordHash, err = security.HashPassword(input.Password)
		if err != nil {
			return UserRegisterResult{}, ErrInternalServerError
		}

		createdUser, err := s.usersRepo.Create(
			ctx,
			userData.User.Name,
			userData.User.Surname,
			userData.User.PhoneNumber,
			userData.User.Email,
			userData.User.PasswordHash,
			"", 0, "",
		)
		if err != nil {
			return UserRegisterResult{}, ErrInternalServerError
		}

		userData.User = createdUser

		access, err := s.tokenMng.NewAccessToken(
			userData.User.Id.String(),
		)
		if err != nil {
			return UserRegisterResult{}, ErrInternalServerError
		}
		userData.AccessToken = access

		refresh, err := s.tokenMng.GenerateRefreshToken()
		if err != nil {
			return UserRegisterResult{}, ErrInternalServerError
		}
		userData.RefreshToken = refresh

		_, err = s.sessionRepo.Create(
			ctx,
			userData.User.Id,
			s.tokenMng.HashRefreshToken(refresh),
			time.Now().UTC().Add(7*24*time.Hour),
		)
		if err != nil {
			return UserRegisterResult{}, ErrInternalServerError
		}

		return userData, nil
	}

	if err == nil {
		return UserRegisterResult{}, ErrEmailAlreadyUsed
	}

	return UserRegisterResult{}, ErrInternalServerError
}

func (s *AuthService) Login(ctx context.Context, input UserLoginInput) (UserLoginResult, error) {
	user, err := s.usersRepo.GetByEmail(ctx, input.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return UserLoginResult{}, ErrInvalidCredentials
	}
	if err != nil {
		return UserLoginResult{}, fmt.Errorf("get user by email: %w", err)
	}

	if !security.CheckPassword(input.Password, user.PasswordHash) {
		return UserLoginResult{}, ErrInvalidCredentials
	}

	refresh, err := s.tokenMng.GenerateRefreshToken()
	if err != nil {
		return UserLoginResult{}, fmt.Errorf("generate refresh token: %w", err)
	}

	access, err := s.tokenMng.NewAccessToken(user.Id.String())
	if err != nil {
		return UserLoginResult{}, fmt.Errorf("generate access token: %w", err)
	}

	if err := s.sessionRepo.DeleteByUserID(ctx, user.Id); err != nil {
		return UserLoginResult{}, fmt.Errorf("delete sessions by user id: %w", err)
	}

	_, err = s.sessionRepo.Create(
		ctx,
		user.Id,
		s.tokenMng.HashRefreshToken(refresh),
		time.Now().UTC().Add(7*24*time.Hour),
	)
	if err != nil {
		return UserLoginResult{}, fmt.Errorf("create session: %w", err)
	}

	return UserLoginResult{
		AccessToken:  access,
		RefreshToken: refresh,
	}, nil
}

func (s *AuthService) RefreshTokens(ctx context.Context, refreshToken string) (string, string, error) {
	refreshHash := s.tokenMng.HashRefreshToken(refreshToken)

	session, err := s.sessionRepo.GetByRefreshHash(ctx, refreshHash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", ErrInvalidRefreshToken
	}
	if err != nil {
		return "", "", fmt.Errorf("refresh: get session by hash: %w", err)
	}
	if session == nil {
		return "", "", ErrInvalidRefreshToken
	}

	if session.Revoked || time.Now().After(session.ExpiresAt) {
		return "", "", ErrInvalidRefreshToken
	}

	user, err := s.usersRepo.GetByID(ctx, session.UserId)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", ErrInvalidRefreshToken
	}
	if err != nil {
		return "", "", fmt.Errorf("refresh: get user by id: %w", err)
	}

	if err := s.sessionRepo.DeleteByID(ctx, session.Id); err != nil {
		return "", "", fmt.Errorf("refresh: delete old session: %w", err)
	}

	newAccessToken, err := s.tokenMng.NewAccessToken(
		user.Id.String(),
	)
	if err != nil {
		return "", "", fmt.Errorf("refresh: new access token: %w", err)
	}

	newRefreshToken, err := s.tokenMng.GenerateRefreshToken()
	if err != nil {
		return "", "", fmt.Errorf("refresh: new refresh token: %w", err)
	}

	_, err = s.sessionRepo.Create(
		ctx,
		user.Id,
		s.tokenMng.HashRefreshToken(newRefreshToken),
		time.Now().UTC().Add(7*24*time.Hour),
	)
	if err != nil {
		return "", "", fmt.Errorf("refresh: create new session: %w", err)
	}

	return newAccessToken, newRefreshToken, nil
}
