package storage

import (
	"context"
	"errors"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Database interface {
	Ping(context.Context) error
	Close(context.Context) error
}

type User struct {
	ID           int64
	Login        string
	PasswordHash []byte
}

var ErrLoginExist = errors.New("this login already exists")
var ErrBadCredentials = errors.New("bad username or password")

type Postgres struct {
	Pool *pgxpool.Pool
}

func (p *Postgres) Close(ctx context.Context) error {
	p.Pool.Close()
	return nil
}

func NewPostgres(ctx context.Context, connString string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, err
	}

	return &Postgres{
		Pool: pool,
	}, nil
}

func (p *Postgres) Ping(ctx context.Context) error {
	return p.Pool.Ping(ctx)
}

func (p *Postgres) CreateUser(ctx context.Context, username string, hashedPassword []byte) (User, error) {
	var pgErr *pgconn.PgError
	var userID int64

	err := p.Pool.QueryRow(ctx,
		"INSERT INTO users(login, password) VALUES($1, $2) RETURNING id",
		username, hashedPassword,
	).Scan(&userID)

	if err != nil {
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return User{}, ErrLoginExist
		}

		return User{}, err
	}

	return User{
		ID:           userID,
		Login:        username,
		PasswordHash: hashedPassword,
	}, nil
}

func (p *Postgres) GetUserByLogin(ctx context.Context, username string) (User, error) {
	var hash string
	var userID int64

	err := p.Pool.QueryRow(ctx,
		"SELECT id, password FROM users WHERE login = $1",
		username,
	).Scan(&userID, &hash)

	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrBadCredentials
	}

	if err != nil {
		return User{}, err
	}

	return User{
		ID:           userID,
		Login:        username,
		PasswordHash: []byte(hash),
	}, nil
}
