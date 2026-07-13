package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/dmitrymack/go-course-project.git/internal/contextKeys"
	storage "github.com/dmitrymack/go-course-project.git/internal/storage/DB"
)

type Credentials struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func (h *Handler) PingDatabase(w http.ResponseWriter, r *http.Request) {
	if h.database == nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if err := h.database.Ping(r.Context()); err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	creds := Credentials{}

	err := json.NewDecoder(r.Body).Decode(&creds)
	if err != nil || creds.Login == "" || creds.Password == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	token, err := h.service.RegisterUser(r.Context(), creds.Login, creds.Password)
	if errors.Is(err, storage.ErrLoginExist) {
		http.Error(w, storage.ErrLoginExist.Error(), http.StatusConflict)
		return
	}

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	h.authorize(w, token)

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	creds := Credentials{}

	err := json.NewDecoder(r.Body).Decode(&creds)
	if err != nil || creds.Login == "" || creds.Password == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	token, err := h.service.LoginUser(r.Context(), creds.Login, creds.Password)
	if errors.Is(err, storage.ErrBadCredentials) {
		http.Error(w, storage.ErrBadCredentials.Error(), http.StatusUnauthorized)
		return
	}

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	h.authorize(w, token)

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) authorize(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     string(contextKeys.UserTokenCookieName),
		Value:    token,
		Path:     "/",
		HttpOnly: true,
	})
}
