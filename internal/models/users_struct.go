package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	Id               uuid.UUID `db:"id"                json:"id"`
	Email            string    `db:"email"             json:"email"`
	PasswordHash     string    `db:"password_hash"     json:"-"`
	Name             string    `db:"name"              json:"name"`
	Surname          string    `db:"surname"           json:"surname"`
	PhoneNumber      string    `db:"phone_number"      json:"phone_number"`
	TelegramUsername string    `db:"telegram_username" json:"telegram_username"`
	TelegramPeerId   int64     `db:"telegram_peer_id"  json:"telegram_peer_id"`
	Address          string    `db:"address"           json:"address"`
	CreatedAt        time.Time `db:"created_at"        json:"created_at"`
	UpdatedAt        time.Time `db:"updated_at"        json:"updated_at"`
}
