package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"Amori/UserService/internal/models"
)

type UsersRepository struct {
	db *sqlx.DB
}

func NewUsersRepository(db *sqlx.DB) *UsersRepository { // добавление нового пользователя в бд
	return &UsersRepository{db: db}
}

func (r *UsersRepository) Create(
	ctx context.Context,
	name, surname, phoneNumber, email, passwordHash,
	telegramUsername string,
	telegramPeerID int64,
	address string,
) (models.User, error) {
	var u models.User

	query := `
        INSERT INTO users (
            name,
            surname,
            phone_number,
            email,
            password_hash,
            telegram_username,
            telegram_peer_id,
            address
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        RETURNING
            id,
            name,
            surname,
            phone_number,
            email,
            password_hash,
            telegram_username,
            telegram_peer_id,
            address,
            created_at,
            updated_at
    `

	err := r.db.GetContext(ctx, &u, query,
		name,
		surname,
		phoneNumber,
		email,
		passwordHash,
		telegramUsername,
		telegramPeerID,
		address,
	)

	return u, err
}

func (r *UsersRepository) GetByEmail(ctx context.Context, email string) (models.User, error) { // поиск пользователя по ID в бд
	var u models.User

	query := `
        SELECT
            id,
            name,
            surname,
            phone_number,
            email,
            password_hash,
            telegram_username,
            telegram_peer_id,
            address,
            created_at,
            updated_at
        FROM users
        WHERE email = $1
		LIMIT 1
    `

	err := r.db.GetContext(ctx, &u, query, email)
	return u, err
}

func (r *UsersRepository) GetByID(ctx context.Context, id uuid.UUID) (models.User, error) {
	var u models.User

	query := `
		SELECT
			id,
			name,
			surname,
			phone_number,
			email,
			password_hash,
			telegram_username,
			telegram_peer_id,
			address,
			created_at,
			updated_at
		FROM users
		WHERE id = $1
		LIMIT 1
	`

	err := r.db.GetContext(ctx, &u, query, id)
	return u, err
}

func (r *UsersRepository) EditUser(
	ctx context.Context, id uuid.UUID,
	name, surname, phoneNumber, telegramUsername, address string) (models.User, error) {

	var u models.User

	query := `
		UPDATE users
		SET name = $2,
			surname = $3,
			phone_number = $4,
			telegram_username = $5,
			address = $6,
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, surname, phone_number, telegram_username, address, updated_at
	`

	err := r.db.GetContext(ctx, &u, query, id, name, surname,
		phoneNumber, telegramUsername, address)

	if err != nil {
		return models.User{}, err
	}

	return u, err
}
