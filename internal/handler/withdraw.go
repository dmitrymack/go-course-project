package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	storage "github.com/dmitrymack/go-course-project.git/internal/storage/DB"
)

type WithdrawRequest struct {
	Order string  `json:"order"`
	Sum   float64 `json:"sum"`
}

func (h *Handler) GetUserBalance(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	balance, err := h.service.GetUserBalance(r.Context(), userID)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	respJson, err := json.Marshal(balance)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(respJson)
}

func (h *Handler) GetUserWithdrawals(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	withdrawals, err := h.service.GetUserWithdrawals(r.Context(), userID)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}

	if len(withdrawals) == 0 {
		http.Error(w, http.StatusText(http.StatusNoContent), http.StatusNoContent)
		return
	}

	respJson, err := json.Marshal(withdrawals)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(respJson)
}

func (h *Handler) Withdraw(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())

	var withdrawRequest WithdrawRequest
	err := json.NewDecoder(r.Body).Decode(&withdrawRequest)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err = h.service.Withdraw(r.Context(), userID, withdrawRequest.Order, withdrawRequest.Sum)

	if errors.Is(err, storage.ErrOrderNotFound) || errors.Is(err, storage.ErrOrderBelongsToAnotherUser) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		return
	}

	if errors.Is(err, storage.ErrInsufficientFunds) {
		http.Error(w, storage.ErrInsufficientFunds.Error(), http.StatusPaymentRequired)
		return
	}

	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
