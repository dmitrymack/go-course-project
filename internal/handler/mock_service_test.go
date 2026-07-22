package handler

import (
	"context"

	"github.com/dmitrymack/go-course-project.git/internal/model"
)

type mockService struct {
	registerUserFn       func(ctx context.Context, login, password string) (string, error)
	loginUserFn          func(ctx context.Context, login, password string) (string, error)
	getOrdersFn          func(ctx context.Context, userID int64) ([]model.Order, error)
	createOrderFn        func(ctx context.Context, number string, userID int64) (model.Order, error)
	getUserBalanceFn     func(ctx context.Context, userID int64) (model.Balance, error)
	getUserWithdrawalsFn func(ctx context.Context, userID int64) ([]model.Withdraw, error)
	withdrawFn           func(ctx context.Context, userID int64, order string, sum float64) error
}

func (m *mockService) RegisterUser(ctx context.Context, login, password string) (string, error) {
	return m.registerUserFn(ctx, login, password)
}

func (m *mockService) LoginUser(ctx context.Context, login, password string) (string, error) {
	return m.loginUserFn(ctx, login, password)
}

func (m *mockService) GetOrders(ctx context.Context, userID int64) ([]model.Order, error) {
	return m.getOrdersFn(ctx, userID)
}

func (m *mockService) CreateOrder(ctx context.Context, number string, userID int64) (model.Order, error) {
	return m.createOrderFn(ctx, number, userID)
}

func (m *mockService) GetUserBalance(ctx context.Context, userID int64) (model.Balance, error) {
	return m.getUserBalanceFn(ctx, userID)
}

func (m *mockService) GetUserWithdrawals(ctx context.Context, userID int64) ([]model.Withdraw, error) {
	return m.getUserWithdrawalsFn(ctx, userID)
}

func (m *mockService) Withdraw(ctx context.Context, userID int64, order string, sum float64) error {
	return m.withdrawFn(ctx, userID, order, sum)
}
