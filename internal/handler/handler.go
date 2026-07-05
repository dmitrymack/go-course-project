package handler

import (
	"github.com/dmitrymack/go-course-project.git/internal/service"
	"github.com/dmitrymack/go-course-project.git/internal/storage/DB"
)

type Handler struct {
	database storage.Database
	service  *service.Service
}

func NewHandler(db storage.Database, service *service.Service) *Handler {
	return &Handler{
		database: db,
		service:  service,
	}
}
