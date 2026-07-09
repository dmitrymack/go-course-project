package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/dmitrymack/go-course-project.git/internal/contextKeys"
	"github.com/dmitrymack/go-course-project.git/internal/service"
	storage "github.com/dmitrymack/go-course-project.git/internal/storage/DB"
)

type OrderResponse struct {
	Number     string    `json:"number"`
	Status     string    `json:"status"`
	Accrual    *float64  `json:"accrual,omitempty"`
	UploadedAt time.Time `json:"uploaded_at"`
}

func (h *Handler) GetUserOrders(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())

	orders, err := h.service.GetOrders(r.Context(), userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	if len(orders) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	resp := make([]OrderResponse, 0, len(orders))

	for _, order := range orders {
		resp = append(resp, OrderResponse{
			Number:     order.Number,
			Status:     string(order.Status),
			Accrual:    order.Accrual,
			UploadedAt: order.UploadedAt,
		})
	}

	respJson, err := json.Marshal(resp)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(respJson)
}

func (h *Handler) LoadOrder(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())

	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	number := strings.TrimSpace(string(body))
	for _, r := range number {
		if !unicode.IsDigit(r) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	}

	_, err = h.service.CreateOrder(r.Context(), number, userID)

	if err != nil {
		if errors.Is(err, service.ErrInvalidOrderNumber) {
			http.Error(w, service.ErrInvalidOrderNumber.Error(), http.StatusUnprocessableEntity)
			return
		}

		if errors.Is(err, storage.ErrOrderExist) {
			w.WriteHeader(http.StatusOK)
			return
		}

		if errors.Is(err, storage.ErrOrderBelongsToAnotherUser) {
			http.Error(w, storage.ErrOrderBelongsToAnotherUser.Error(), http.StatusConflict)
			return
		}

		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}

func UserIDFromContext(ctx context.Context) int64 {
	return ctx.Value(contextKeys.UserIDContextKey).(int64)
}
