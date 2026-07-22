package storage

import (
	"context"

	"github.com/dmitrymack/go-course-project.git/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage interface {
	CreateUser(ctx context.Context, login string, hash []byte) (model.User, error)
	GetUserByLogin(ctx context.Context, login string) (model.User, error)

	CreateOrder(ctx context.Context, number string, userID int64) (model.Order, error)
	FindOrderByNumber(ctx context.Context, number string) (model.Order, error)
	GetOrdersByUser(ctx context.Context, userID int64) ([]model.Order, error)
	GetUnfinishedOrders(ctx context.Context) ([]model.Order, error)
	UpdateOrder(ctx context.Context, order model.Order) error

	GetUserBalance(ctx context.Context, userID int64) (model.Balance, error)
	GetUserWithdrawals(ctx context.Context, userID int64) ([]model.Withdraw, error)
	CreateWithdraw(ctx context.Context, userID int64, orderNum string, sum float64) error
}

type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type DB interface {
	Querier
	Begin(ctx context.Context) (pgx.Tx, error)
	Close()
}

type Postgres struct {
	Pool DB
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
