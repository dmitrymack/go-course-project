package storage

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dmitrymack/go-course-project.git/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFindOrderByNumber(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	p := &Postgres{Pool: mock}
	rows := pgxmock.NewRows([]string{
		"id", "user_id", "number", "status", "accrual", "uploaded_at",
	}).AddRow(
		int64(1),
		int64(2),
		"79927398713",
		model.OrderStatusProcessed,
		new(500.0),
		time.Now(),
	)

	mock.ExpectQuery("SELECT id, user_id").
		WithArgs("79927398713").
		WillReturnRows(rows)

	order, err := p.FindOrderByNumber(context.Background(), "79927398713")

	require.NoError(t, err)
	assert.Equal(t, int64(1), order.ID)
	assert.Equal(t, "79927398713", order.Number)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestFindOrderByNumberNotFound(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	p := &Postgres{Pool: mock}

	mock.ExpectQuery("SELECT id, user_id").
		WithArgs("123").
		WillReturnError(pgx.ErrNoRows)

	_, err := p.FindOrderByNumber(context.Background(), "123")

	assert.ErrorIs(t, err, ErrOrderNotFound)
}

func TestUpdateOrder(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	p := &Postgres{Pool: mock}

	accrual := 100.0

	mock.ExpectExec("UPDATE orders").
		WithArgs(model.OrderStatusProcessed, &accrual, int64(1)).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	err := p.UpdateOrder(context.Background(), model.Order{
		ID:      1,
		Status:  model.OrderStatusProcessed,
		Accrual: &accrual,
	})

	require.NoError(t, err)
}

func TestGetOrdersByUser(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	p := &Postgres{Pool: mock}

	rows := pgxmock.NewRows([]string{
		"id", "user_id", "number", "status", "accrual", "uploaded_at",
	}).AddRow(
		1,
		1,
		"123",
		model.OrderStatusNew,
		nil,
		time.Now(),
	)

	mock.ExpectQuery("SELECT id, user_id").
		WithArgs(int64(1)).
		WillReturnRows(rows)

	orders, err := p.GetOrdersByUser(context.Background(), 1)

	require.NoError(t, err)
	require.Len(t, orders, 1)
}

func TestCreateOrder(t *testing.T) {
	mock, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer mock.Close()

	p := &Postgres{Pool: mock}

	now := time.Now()

	rows := pgxmock.NewRows([]string{
		"id",
		"user_id",
		"number",
		"status",
		"accrual",
		"uploaded_at",
	}).AddRow(
		int64(1),
		int64(5),
		"79927398713",
		model.OrderStatusNew,
		nil,
		now,
	)

	mock.ExpectQuery("INSERT INTO orders").
		WithArgs(int64(5), "79927398713").
		WillReturnRows(rows)

	order, err := p.CreateOrder(context.Background(), "79927398713", 5)

	require.NoError(t, err)

	assert.Equal(t, int64(1), order.ID)
	assert.Equal(t, int64(5), order.UserID)
	assert.Equal(t, "79927398713", order.Number)
	assert.Equal(t, model.OrderStatusNew, order.Status)
	assert.Nil(t, order.Accrual)

	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCreateOrderError(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	p := &Postgres{Pool: mock}

	mock.ExpectQuery("INSERT INTO orders").
		WithArgs(int64(5), "79927398713").
		WillReturnError(errors.New("db error"))

	_, err := p.CreateOrder(context.Background(), "79927398713", 5)

	require.Error(t, err)
}

func TestGetUnfinishedOrders(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	p := &Postgres{Pool: mock}

	rows := pgxmock.NewRows([]string{
		"id",
		"user_id",
		"number",
		"status",
		"accrual",
		"uploaded_at",
	})

	rows.AddRow(
		int64(1),
		int64(10),
		"123",
		model.OrderStatusNew,
		nil,
		time.Now(),
	)

	rows.AddRow(
		int64(2),
		int64(10),
		"456",
		model.OrderStatusProcessing,
		nil,
		time.Now(),
	)

	mock.ExpectQuery("SELECT id, user_id").
		WithArgs(model.GetUnfinishedStatuses()).
		WillReturnRows(rows)

	orders, err := p.GetUnfinishedOrders(context.Background())

	require.NoError(t, err)
	require.Len(t, orders, 2)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestGetUnfinishedOrdersQueryError(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	p := &Postgres{Pool: mock}

	mock.ExpectQuery("SELECT id, user_id").
		WillReturnError(errors.New("db"))

	_, err := p.GetUnfinishedOrders(context.Background())

	require.Error(t, err)
}
