package handler

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dmitrymack/go-course-project.git/internal/contextKeys"
	"github.com/dmitrymack/go-course-project.git/internal/model"
	"github.com/dmitrymack/go-course-project.git/internal/service"
	storage "github.com/dmitrymack/go-course-project.git/internal/storage/DB"
)

func TestLoadOrder(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		err    error
		status int
	}{
		{
			name:   "success",
			body:   "79927398713",
			status: http.StatusAccepted,
		},
		{
			name:   "bad request",
			body:   "12abc",
			status: http.StatusBadRequest,
		},
		{
			name:   "invalid luhn",
			body:   "79927398714",
			err:    service.ErrInvalidOrderNumber,
			status: http.StatusUnprocessableEntity,
		},
		{
			name:   "already exists",
			body:   "79927398713",
			err:    storage.ErrOrderExist,
			status: http.StatusOK,
		},
		{
			name:   "belongs another user",
			body:   "79927398713",
			err:    storage.ErrOrderBelongsToAnotherUser,
			status: http.StatusConflict,
		},
		{
			name:   "internal",
			body:   "79927398713",
			err:    errors.New("db"),
			status: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			mock := &mockService{
				createOrderFn: func(ctx context.Context, number string, userID int64) (model.Order, error) {
					return model.Order{}, tt.err
				},
			}

			h := &Handler{
				service: mock,
			}

			req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(tt.body))

			ctx := context.WithValue(req.Context(), contextKeys.UserIDContextKey, int64(1))
			req = req.WithContext(ctx)

			rec := httptest.NewRecorder()

			h.LoadOrder(rec, req)

			if rec.Code != tt.status {
				t.Fatalf("expected %d got %d", tt.status, rec.Code)
			}
		})
	}
}

func TestGetUserOrders(t *testing.T) {

	accrual := 500.0

	mock := &mockService{
		getOrdersFn: func(ctx context.Context, userID int64) ([]model.Order, error) {
			return []model.Order{
				{
					Number:     "79927398713",
					Status:     model.OrderStatusProcessed,
					Accrual:    &accrual,
					UploadedAt: time.Now(),
				},
			}, nil
		},
	}

	h := &Handler{
		service: mock,
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(context.WithValue(req.Context(), contextKeys.UserIDContextKey, int64(1)))

	rec := httptest.NewRecorder()

	h.GetUserOrders(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code)
	}

	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatal("wrong content type")
	}
}

func TestGetUserOrdersEmpty(t *testing.T) {

	mock := &mockService{
		getOrdersFn: func(ctx context.Context, userID int64) ([]model.Order, error) {
			return []model.Order{}, nil
		},
	}

	h := &Handler{service: mock}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(context.WithValue(req.Context(), contextKeys.UserIDContextKey, int64(1)))

	rec := httptest.NewRecorder()

	h.GetUserOrders(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatal(rec.Code)
	}
}

func TestGetUserOrdersError(t *testing.T) {

	mock := &mockService{
		getOrdersFn: func(ctx context.Context, userID int64) ([]model.Order, error) {
			return nil, errors.New("db")
		},
	}

	h := &Handler{service: mock}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(context.WithValue(req.Context(), contextKeys.UserIDContextKey, int64(1)))

	rec := httptest.NewRecorder()

	h.GetUserOrders(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatal(rec.Code)
	}
}
