package storage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Database interface {
	Ping(context.Context) error
	Close(context.Context) error
}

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
