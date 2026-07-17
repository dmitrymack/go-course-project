package service

import (
	"context"

	"github.com/dmitrymack/go-course-project.git/internal/model"
)

type MockStorage struct {
	// users
	CreateUserFn     func(ctx context.Context, login string, hash []byte) (model.User, error)
	GetUserByLoginFn func(ctx context.Context, login string) (model.User, error)

	// orders
	CreateOrderFn         func(ctx context.Context, number string, userID int64) (model.Order, error)
	FindOrderByNumberFn   func(ctx context.Context, number string) (model.Order, error)
	GetOrdersByUserFn     func(ctx context.Context, userID int64) ([]model.Order, error)
	GetUnfinishedOrdersFn func(ctx context.Context) ([]model.Order, error)
	UpdateOrderFn         func(ctx context.Context, order model.Order) error

	// balance
	GetUserBalanceFn     func(ctx context.Context, userID int64) (model.Balance, error)
	GetUserWithdrawalsFn func(ctx context.Context, userID int64) ([]model.Withdraw, error)
	CreateWithdrawFn     func(ctx context.Context, userID int64, orderNum string, sum float64) error
}

func (m *MockStorage) CreateUser(ctx context.Context, login string, hash []byte) (model.User, error) {
	return m.CreateUserFn(ctx, login, hash)
}

func (m *MockStorage) GetUserByLogin(ctx context.Context, login string) (model.User, error) {
	return m.GetUserByLoginFn(ctx, login)
}

func (m *MockStorage) CreateOrder(ctx context.Context, number string, userID int64) (model.Order, error) {
	return m.CreateOrderFn(ctx, number, userID)
}

func (m *MockStorage) FindOrderByNumber(ctx context.Context, number string) (model.Order, error) {
	return m.FindOrderByNumberFn(ctx, number)
}

func (m *MockStorage) GetOrdersByUser(ctx context.Context, userID int64) ([]model.Order, error) {
	return m.GetOrdersByUserFn(ctx, userID)
}

func (m *MockStorage) GetUnfinishedOrders(ctx context.Context) ([]model.Order, error) {
	return m.GetUnfinishedOrdersFn(ctx)
}

func (m *MockStorage) UpdateOrder(ctx context.Context, order model.Order) error {
	return m.UpdateOrderFn(ctx, order)
}

func (m *MockStorage) GetUserBalance(ctx context.Context, userID int64) (model.Balance, error) {
	return m.GetUserBalanceFn(ctx, userID)
}

func (m *MockStorage) GetUserWithdrawals(ctx context.Context, userID int64) ([]model.Withdraw, error) {
	return m.GetUserWithdrawalsFn(ctx, userID)
}

func (m *MockStorage) CreateWithdraw(ctx context.Context, userID int64, orderNum string, sum float64) error {
	return m.CreateWithdrawFn(ctx, userID, orderNum, sum)
}
