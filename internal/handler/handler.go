package handler

import (
	"net/http"

	"github.com/dmitrymack/go-course-project.git/internal/storage"
)

type Handler struct {
	database storage.Database
}

func NewHandler(db storage.Database) *Handler {
	return &Handler{
		database: db,
	}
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
