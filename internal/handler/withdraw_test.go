package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dmitrymack/go-course-project.git/internal/contextKeys"
	"github.com/dmitrymack/go-course-project.git/internal/model"
	storage "github.com/dmitrymack/go-course-project.git/internal/storage/DB"
)

func TestGetUserBalance(t *testing.T) {
	mock := &mockService{
		getUserBalanceFn: func(ctx context.Context, userID int64) (model.Balance, error) {
			return model.Balance{
				Current:   1000,
				Withdrawn: 250,
			}, nil
		},
	}

	h := &Handler{service: mock}

	req := httptest.NewRequest(http.MethodGet, "/api/user/balance", nil)
	req = req.WithContext(context.WithValue(req.Context(), contextKeys.UserIDContextKey, int64(1)))

	rec := httptest.NewRecorder()

	h.GetUserBalance(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rec.Code)
	}

	var balance model.Balance
	if err := json.Unmarshal(rec.Body.Bytes(), &balance); err != nil {
		t.Fatal(err)
	}

	if balance.Current != 1000 {
		t.Fatal("wrong current")
	}

	if balance.Withdrawn != 250 {
		t.Fatal("wrong withdrawn")
	}
}

func TestGetUserBalanceError(t *testing.T) {
	mock := &mockService{
		getUserBalanceFn: func(ctx context.Context, userID int64) (model.Balance, error) {
			return model.Balance{}, errors.New("db")
		},
	}

	h := &Handler{service: mock}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(context.WithValue(req.Context(), contextKeys.UserIDContextKey, int64(1)))

	rec := httptest.NewRecorder()

	h.GetUserBalance(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatal(rec.Code)
	}
}

func TestGetUserWithdrawals(t *testing.T) {
	now := time.Now()

	mock := &mockService{
		getUserWithdrawalsFn: func(ctx context.Context, userID int64) ([]model.Withdraw, error) {
			return []model.Withdraw{
				{
					Order:       "79927398713",
					Sum:         500,
					ProcessedAt: now,
				},
			}, nil
		},
	}

	h := &Handler{service: mock}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(context.WithValue(req.Context(), contextKeys.UserIDContextKey, int64(1)))

	rec := httptest.NewRecorder()

	h.GetUserWithdrawals(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code)
	}

	if !strings.Contains(rec.Body.String(), "79927398713") {
		t.Fatal("wrong response")
	}
}

func TestGetUserWithdrawalsEmpty(t *testing.T) {
	mock := &mockService{
		getUserWithdrawalsFn: func(ctx context.Context, userID int64) ([]model.Withdraw, error) {
			return []model.Withdraw{}, nil
		},
	}

	h := &Handler{service: mock}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(context.WithValue(req.Context(), contextKeys.UserIDContextKey, int64(1)))

	rec := httptest.NewRecorder()

	h.GetUserWithdrawals(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatal(rec.Code)
	}
}

func TestWithdraw(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		err    error
		status int
	}{
		{
			name:   "success",
			body:   `{"order":"79927398713","sum":100}`,
			status: http.StatusOK,
		},
		{
			name:   "bad json",
			body:   `{`,
			status: http.StatusBadRequest,
		},
		{
			name:   "insufficient funds",
			body:   `{"order":"79927398713","sum":100}`,
			err:    storage.ErrInsufficientFunds,
			status: http.StatusPaymentRequired,
		},
		{
			name:   "order not found",
			body:   `{"order":"79927398713","sum":100}`,
			err:    storage.ErrOrderNotFound,
			status: http.StatusUnprocessableEntity,
		},
		{
			name:   "internal",
			body:   `{"order":"79927398713","sum":100}`,
			err:    errors.New("db"),
			status: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			mock := &mockService{
				withdrawFn: func(ctx context.Context, userID int64, order string, sum float64) error {
					return tt.err
				},
			}

			h := &Handler{service: mock}

			req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(tt.body))
			req = req.WithContext(context.WithValue(req.Context(), contextKeys.UserIDContextKey, int64(1)))

			rec := httptest.NewRecorder()

			h.Withdraw(rec, req)

			if rec.Code != tt.status {
				t.Fatalf("expected %d got %d", tt.status, rec.Code)
			}
		})
	}
}
