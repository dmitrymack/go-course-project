package storage

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dmitrymack/go-course-project.git/internal/model"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetUserBalance(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	p := &Postgres{Pool: mock}

	mock.ExpectQuery("SELECT COALESCE\\(SUM\\(accrual\\),0\\)").
		WithArgs(int64(1), model.OrderStatusProcessed).
		WillReturnRows(
			pgxmock.NewRows([]string{"sum"}).
				AddRow(1000.0),
		)

	mock.ExpectQuery("SELECT COALESCE\\(SUM\\(sum\\),0\\)").
		WithArgs(int64(1)).
		WillReturnRows(
			pgxmock.NewRows([]string{"sum"}).
				AddRow(250.0),
		)

	balance, err := p.GetUserBalance(context.Background(), 1)

	require.NoError(t, err)
	assert.Equal(t, 750.0, balance.Current)
	assert.Equal(t, 250.0, balance.Withdrawn)
}

func TestGetUserWithdrawals(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	p := &Postgres{Pool: mock}

	now := time.Now()

	mock.ExpectQuery("SELECT order_num").
		WithArgs(int64(1)).
		WillReturnRows(
			pgxmock.NewRows([]string{
				"number",
				"sum",
				"processed_at",
			}).
				AddRow("79927398713", 500.0, now),
		)

	list, err := p.GetUserWithdrawals(context.Background(), 1)

	require.NoError(t, err)
	require.Len(t, list, 1)

	assert.Equal(t, "79927398713", list[0].Order)
	assert.Equal(t, 500.0, list[0].Sum)
}

func TestGetUserWithdrawalsQueryError(t *testing.T) {
	mock, _ := pgxmock.NewPool()
	defer mock.Close()

	p := &Postgres{Pool: mock}

	mock.ExpectQuery("SELECT o.number").
		WillReturnError(errors.New("db"))

	_, err := p.GetUserWithdrawals(context.Background(), 1)

	require.Error(t, err)
}
