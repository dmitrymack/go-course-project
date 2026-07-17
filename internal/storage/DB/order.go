package storage

import (
	"context"
	"errors"

	"github.com/dmitrymack/go-course-project.git/internal/model"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrOrderNotFound = errors.New("order not found")
var ErrOrderExist = errors.New("order already exists")
var ErrOrderBelongsToAnotherUser = errors.New("order belongs to another user")

func (p *Postgres) FindOrderByNumber(ctx context.Context, number string) (model.Order, error) {
	return p.findOrderByNumber(ctx, p.Pool, number)
}

func (p *Postgres) GetOrdersByUser(ctx context.Context, userID int64) ([]model.Order, error) {
	rows, err := p.Pool.Query(ctx,
		"SELECT id, user_id, number, status, accrual, uploaded_at FROM orders WHERE user_id = $1 ORDER BY uploaded_at DESC",
		userID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return proceedOrderRows(rows)
}

func (p *Postgres) CreateOrder(ctx context.Context, number string, userID int64) (model.Order, error) {
	var order model.Order
	var pgErr *pgconn.PgError

	err := p.Pool.QueryRow(ctx,
		"INSERT INTO orders(user_id, number)"+
			"VALUES($1, $2)"+
			"RETURNING id, user_id, number, status, accrual, uploaded_at",
		userID, number,
	).Scan(&order.ID, &order.UserID, &order.Number, &order.Status, &order.Accrual, &order.UploadedAt)

	if err != nil {
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return model.Order{}, ErrOrderExist
		}

		return model.Order{}, err
	}

	return order, nil
}

func (p *Postgres) GetUnfinishedOrders(ctx context.Context) ([]model.Order, error) {
	rows, err := p.Pool.Query(ctx,
		"SELECT id, user_id, number, status, accrual, uploaded_at FROM orders WHERE status = ANY($1)",
		model.GetUnfinishedStatuses(),
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return proceedOrderRows(rows)
}

func (p *Postgres) UpdateOrder(ctx context.Context, order model.Order) error {
	_, err := p.Pool.Exec(ctx,
		"UPDATE orders SET status = $1, accrual = $2 WHERE id = $3",
		order.Status, order.Accrual, order.ID,
	)

	return err
}

func proceedOrderRows(rows pgx.Rows) ([]model.Order, error) {
	var orders []model.Order

	for rows.Next() {
		var order model.Order

		err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.Number,
			&order.Status,
			&order.Accrual,
			&order.UploadedAt,
		)
		if err != nil {
			return nil, err
		}

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return orders, nil
}

func (p *Postgres) findOrderByNumber(ctx context.Context, q Querier, number string) (model.Order, error) {
	var order model.Order

	err := q.QueryRow(ctx,
		"SELECT id, user_id, number, status, accrual, uploaded_at FROM orders WHERE number = $1",
		number,
	).Scan(&order.ID, &order.UserID, &order.Number, &order.Status, &order.Accrual, &order.UploadedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Order{}, ErrOrderNotFound
	}

	if err != nil {
		return model.Order{}, err
	}

	return order, nil
}
