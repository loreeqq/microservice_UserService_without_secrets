package repository

import (
	"Amori/UserService/internal/models"
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type SessionRepository struct {
	db *sqlx.DB
}

func NewSessionRepository(db *sqlx.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(
	ctx context.Context,
	userID uuid.UUID,
	refreshHash string,
	expiresAt time.Time,
) (models.Session, error) {

	var s models.Session

	query := `
		INSERT INTO sessions (
			user_id,
			refresh_token_hash,
			expires_at,
			created_at,
			revoked
		)
		VALUES ($1, $2, $3, NOW(), false)
		RETURNING
			id,
			user_id,
			refresh_token_hash,
			expires_at,
			created_at,
			revoked
	`

	err := r.db.GetContext(ctx, &s,
		query,
		userID,
		refreshHash,
		expiresAt,
	)

	return s, err
}

func (r *SessionRepository) GetByRefreshHash(ctx context.Context, hash string) (*models.Session, error) {
	var s models.Session

	query := `
		SELECT
			id,
			user_id,
			refresh_token_hash,
			expires_at,
			created_at,
			revoked
		FROM sessions
		WHERE refresh_token_hash = $1
		LIMIT 1
	`

	err := r.db.GetContext(ctx, &s, query, hash)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &s, nil
}

func (r *SessionRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	query := `
		DELETE FROM sessions
		WHERE id = $1
	`

	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *SessionRepository) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	query := `
		DELETE FROM sessions
		WHERE user_id = $1
	`

	_, err := r.db.ExecContext(ctx, query, userID)
	return err
}
