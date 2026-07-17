package service

import (
	"context"
	"errors"
	"testing"

	"github.com/dmitrymack/go-course-project.git/internal/client"
	"github.com/dmitrymack/go-course-project.git/internal/model"
	storage "github.com/dmitrymack/go-course-project.git/internal/storage/DB"
)

func TestLuhnChecking(t *testing.T) {
	tests := []struct {
		name    string
		number  string
		wantErr bool
	}{
		{
			name:    "valid visa",
			number:  "5454545454545454",
			wantErr: false,
		},
		{
			name:    "valid luhn",
			number:  "79927398713",
			wantErr: false,
		},
		{
			name:    "invalid",
			number:  "79927398714",
			wantErr: true,
		},
		{
			name:    "single digit",
			number:  "1",
			wantErr: true,
		},
		{
			name:    "zero",
			number:  "0",
			wantErr: false,
		},
		{
			name:    "long valid",
			number:  "54545454545454545454545454545454545454545454545454545454545454545454545454545454",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := LuhnChecking(tt.number)

			if tt.wantErr && err == nil {
				t.Fatal("expected error")
			}

			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestCreateOrder(t *testing.T) {
	tests := []struct {
		name    string
		number  string
		mock    *MockStorage
		wantErr error
	}{
		{
			name:   "success",
			number: "79927398713",
			mock: &MockStorage{
				FindOrderByNumberFn: func(ctx context.Context, number string) (model.Order, error) {
					return model.Order{}, storage.ErrOrderNotFound
				},
				CreateOrderFn: func(ctx context.Context, number string, userID int64) (model.Order, error) {
					return model.Order{
						UserID: userID,
						Number: number,
					}, nil
				},
			},
		},
		{
			name:   "already exists",
			number: "79927398713",
			mock: &MockStorage{
				FindOrderByNumberFn: func(ctx context.Context, number string) (model.Order, error) {
					return model.Order{
						UserID: 1,
						Number: number,
					}, nil
				},
			},
			wantErr: storage.ErrOrderExist,
		},
		{
			name:   "belongs to another user",
			number: "79927398713",
			mock: &MockStorage{
				FindOrderByNumberFn: func(ctx context.Context, number string) (model.Order, error) {
					return model.Order{
						UserID: 2,
						Number: number,
					}, nil
				},
			},
			wantErr: storage.ErrOrderBelongsToAnotherUser,
		},
		{
			name:    "invalid luhn",
			number:  "79927398714",
			mock:    &MockStorage{},
			wantErr: ErrInvalidOrderNumber,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			s := &GeneralService{
				db: tt.mock,
			}

			_, err := s.CreateOrder(context.Background(), tt.number, 1)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v got %v", tt.wantErr, err)
			}
		})
	}
}

func TestGetOrders(t *testing.T) {

	expected := []model.Order{
		{
			ID:     1,
			UserID: 5,
			Number: "79927398713",
		},
	}

	mock := MockStorage{
		GetOrdersByUserFn: func(ctx context.Context, userID int64) ([]model.Order, error) {
			return expected, nil
		},
	}

	s := &GeneralService{
		db: &mock,
	}

	orders, err := s.GetOrders(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}

	if len(orders) != 1 {
		t.Fatal("wrong count")
	}

	if orders[0].UserID != 5 {
		t.Fatal("wrong user")
	}

	if orders[0].Number != "79927398713" {
		t.Fatal("wrong number")
	}
}

func TestProcessOrder(t *testing.T) {

	accrual := 500.0

	tests := []struct {
		name         string
		clientFn     func(context.Context, string) (model.AccrualInfo, error)
		updateCalled bool
	}{
		{
			name: "processed",
			clientFn: func(ctx context.Context, number string) (model.AccrualInfo, error) {
				return model.AccrualInfo{
					Status:  model.OrderStatusProcessed,
					Accrual: &accrual,
				}, nil
			},
			updateCalled: true,
		},
		{
			name: "registered",
			clientFn: func(ctx context.Context, number string) (model.AccrualInfo, error) {
				return model.AccrualInfo{
					Status: model.OrderStatusRegistered,
				}, nil
			},
			updateCalled: true,
		},
		{
			name: "not registered",
			clientFn: func(ctx context.Context, number string) (model.AccrualInfo, error) {
				return model.AccrualInfo{}, client.ErrOrderNotRegistered
			},
		},
		{
			name: "too many requests",
			clientFn: func(ctx context.Context, number string) (model.AccrualInfo, error) {
				return model.AccrualInfo{}, client.ErrTooManyRequests
			},
		},
		{
			name: "client error",
			clientFn: func(ctx context.Context, number string) (model.AccrualInfo, error) {
				return model.AccrualInfo{}, errors.New("network")
			},
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			updateCalled := false

			s := &GeneralService{
				db: &MockStorage{
					UpdateOrderFn: func(ctx context.Context, order model.Order) error {
						updateCalled = true
						return nil
					},
				},
				client: &mockClient{
					getOrderFn: tt.clientFn,
				},
			}

			s.processOrder(context.Background(), model.Order{
				Number: "79927398713",
			})

			if updateCalled != tt.updateCalled {
				t.Fatalf("expected update=%v got %v", tt.updateCalled, updateCalled)
			}
		})
	}
}

func TestProcessOrders(t *testing.T) {

	called := 0

	s := &GeneralService{
		db: &MockStorage{
			GetUnfinishedOrdersFn: func(ctx context.Context) ([]model.Order, error) {
				return []model.Order{
					{Number: "1"},
					{Number: "2"},
				}, nil
			},
			UpdateOrderFn: func(ctx context.Context, order model.Order) error {
				called++
				return nil
			},
		},
		client: &mockClient{
			getOrderFn: func(ctx context.Context, number string) (model.AccrualInfo, error) {
				return model.AccrualInfo{
					Status: model.OrderStatusRegistered,
				}, nil
			},
		},
	}

	s.processOrders(context.Background())

	if called != 2 {
		t.Fatalf("expected 2 updates got %d", called)
	}
}

func TestProcessOrdersError(t *testing.T) {

	s := &GeneralService{
		db: &MockStorage{
			GetUnfinishedOrdersFn: func(ctx context.Context) ([]model.Order, error) {
				return nil, errors.New("db")
			},
		},
	}

	s.processOrders(context.Background())
}
