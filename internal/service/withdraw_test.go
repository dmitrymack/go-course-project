package service

import (
	"context"
	"errors"
	"testing"

	"github.com/dmitrymack/go-course-project.git/internal/model"
	storage "github.com/dmitrymack/go-course-project.git/internal/storage/DB"
)

func TestWithdraw(t *testing.T) {
	tests := []struct {
		name    string
		mock    *MockStorage
		wantErr error
	}{
		{
			name: "success",
			mock: &MockStorage{
				CreateWithdrawFn: func(ctx context.Context, userID int64, orderNum string, sum float64) error {
					if userID != 1 {
						t.Fatal("wrong userID")
					}
					if orderNum != "79927398713" {
						t.Fatal("wrong order")
					}
					if sum != 500 {
						t.Fatal("wrong sum")
					}
					return nil
				},
			},
		},
		{
			name: "insufficient funds",
			mock: &MockStorage{
				CreateWithdrawFn: func(ctx context.Context, userID int64, orderNum string, sum float64) error {
					return storage.ErrInsufficientFunds
				},
			},
			wantErr: storage.ErrInsufficientFunds,
		},
		{
			name: "order not found",
			mock: &MockStorage{
				CreateWithdrawFn: func(ctx context.Context, userID int64, orderNum string, sum float64) error {
					return storage.ErrOrderNotFound
				},
			},
			wantErr: storage.ErrOrderNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			s := &GeneralService{
				db: tt.mock,
			}

			err := s.Withdraw(context.Background(), 1, "79927398713", 500)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v got %v", tt.wantErr, err)
			}
		})
	}
}

func TestGetBalance(t *testing.T) {

	mock := &MockStorage{
		GetUserBalanceFn: func(ctx context.Context, userID int64) (model.Balance, error) {
			return model.Balance{
				Current:   1000,
				Withdrawn: 250,
			}, nil
		},
	}

	s := &GeneralService{db: mock}

	balance, err := s.GetUserBalance(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}

	if balance.Current != 1000 {
		t.Fatal("wrong current")
	}

	if balance.Withdrawn != 250 {
		t.Fatal("wrong withdrawn")
	}
}

func TestGetWithdrawals(t *testing.T) {

	mock := &MockStorage{
		GetUserWithdrawalsFn: func(ctx context.Context, userID int64) ([]model.Withdraw, error) {
			return []model.Withdraw{
				{
					Order: "79927398713",
					Sum:   500,
				},
			}, nil
		},
	}

	s := &GeneralService{db: mock}

	withdrawals, err := s.GetUserWithdrawals(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}

	if len(withdrawals) != 1 {
		t.Fatal("wrong length")
	}

	if withdrawals[0].Order != "79927398713" {
		t.Fatal("wrong order")
	}

	if withdrawals[0].Sum != 500 {
		t.Fatal("wrong sum")
	}
}
