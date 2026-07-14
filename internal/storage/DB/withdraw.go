package storage

import (
	"context"
	"errors"

	"github.com/dmitrymack/go-course-project.git/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrInsufficientFunds = errors.New("insufficient funds")

type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func (p *Postgres) GetUserBalance(ctx context.Context, userID int64) (model.Balance, error) {
	return p.getUserBalance(ctx, p.Pool, userID)
}

func (p *Postgres) GetUserWithdrawals(ctx context.Context, userID int64) ([]model.Withdraw, error) {
	var withdrawals []model.Withdraw

	rows, err := p.Pool.Query(ctx,
		"SELECT o.number, w.sum, w.processed_at "+
			"FROM withdrawals w "+
			"JOIN orders o ON o.id = w.order_id "+
			"WHERE w.user_id = $1 "+
			"ORDER BY w.processed_at DESC;",
		userID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var wd model.Withdraw
		err = rows.Scan(&wd.Order, &wd.Sum, &wd.ProcessedAt)
		if err != nil {
			return nil, err
		}

		withdrawals = append(withdrawals, wd)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return withdrawals, nil
}

func (p *Postgres) CreateWithdraw(ctx context.Context, userID int64, orderNum string, sum float64) error {
	tx, err := p.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx,
		"SELECT id FROM users WHERE id = $1 FOR UPDATE",
		userID,
	).Scan(new(int64))
	if err != nil {
		return err
	}

	balance, err := p.getUserBalance(ctx, tx, userID)
	if err != nil {
		return err
	}

	if balance.Current < sum {
		return ErrInsufficientFunds
	}

	order, err := p.findOrderByNumber(ctx, tx, orderNum)
	if err != nil {
		return err
	}
	if order.UserID != userID {
		return ErrOrderBelongsToAnotherUser
	}

	_, err = tx.Exec(ctx,
		"INSERT INTO withdrawals(user_id, order_id, sum) VALUES($1, $2, $3)",
		userID, order.ID, sum,
	)

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (p *Postgres) getUserBalance(ctx context.Context, q Querier, userID int64) (model.Balance, error) {
	balance := model.Balance{}
	err := q.QueryRow(ctx,
		"SELECT COALESCE(SUM(accrual),0) FROM orders WHERE user_id = $1 AND status = $2",
		userID, model.OrderStatusProcessed,
	).Scan(&balance.Current)

	if err != nil {
		return model.Balance{}, err
	}

	err = q.QueryRow(ctx,
		"SELECT COALESCE(SUM(sum),0) FROM withdrawals WHERE user_id = $1",
		userID,
	).Scan(&balance.Withdrawn)

	if err != nil {
		return model.Balance{}, err
	}
	balance.Current -= balance.Withdrawn

	return balance, nil
}
