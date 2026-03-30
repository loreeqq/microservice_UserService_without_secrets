package models

import (
	"time"

	"github.com/google/uuid"
)

type Session struct {
	Id               uuid.UUID `db:"id"                 json:"id"`
	UserId           uuid.UUID `db:"user_id"            json:"user_id"`
	RefreshTokenHash string    `db:"refresh_token_hash" json:"refresh_token_hash"`
	ExpiresAt        time.Time `db:"expires_at"         json:"expires_at"`
	CreatedAt        time.Time `db:"created_at"         json:"created_at"`
	Revoked          bool      `db:"revoked"            json:"revoked"`
}
