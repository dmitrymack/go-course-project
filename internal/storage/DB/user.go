package storage

import (
	"context"
	"errors"

	"github.com/dmitrymack/go-course-project.git/internal/model"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrLoginExist = errors.New("this login already exists")
var ErrBadCredentials = errors.New("bad username or password")

func (p *Postgres) CreateUser(ctx context.Context, username string, hashedPassword []byte) (model.User, error) {
	var pgErr *pgconn.PgError
	var userID int64

	err := p.Pool.QueryRow(ctx,
		"INSERT INTO users(login, password) VALUES($1, $2) RETURNING id",
		username, hashedPassword,
	).Scan(&userID)

	if err != nil {
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return model.User{}, ErrLoginExist
		}

		return model.User{}, err
	}

	return model.User{
		ID:           userID,
		Login:        username,
		PasswordHash: hashedPassword,
	}, nil
}

func (p *Postgres) GetUserByLogin(ctx context.Context, username string) (model.User, error) {
	var hash string
	var userID int64

	err := p.Pool.QueryRow(ctx,
		"SELECT id, password FROM users WHERE login = $1",
		username,
	).Scan(&userID, &hash)

	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrBadCredentials
	}

	if err != nil {
		return model.User{}, err
	}

	return model.User{
		ID:           userID,
		Login:        username,
		PasswordHash: []byte(hash),
	}, nil
}
