package services

import (
	"Amori/UserService/internal/repository"
	"Amori/UserService/internal/security"
	"context"
	"fmt"
)

type LogoutService struct {
	sessionRepo *repository.SessionRepository
	tokenMng    security.TokenManager
}

func NewLogoutService(
	sessionRepo *repository.SessionRepository,
	tokenMng security.TokenManager) *LogoutService {
	return &LogoutService{
		sessionRepo: sessionRepo,
		tokenMng:    tokenMng,
	}
}

func (l *LogoutService) Logout(ctx context.Context, refreshToken string) error {
	refreshHash := l.tokenMng.HashRefreshToken(refreshToken)

	session, err := l.sessionRepo.GetByRefreshHash(ctx, refreshHash)
	if err != nil {
		return fmt.Errorf("logout: get session by hash: %w", err)
	}

	if session == nil {
		return ErrInvalidRefreshToken
	}

	if err := l.sessionRepo.DeleteByID(ctx, session.Id); err != nil {
		return fmt.Errorf("logout: delete session: %w", err)
	}

	return nil
}
