package service

import (
	"github.com/dmitrymack/go-course-project.git/internal/client"
	storage "github.com/dmitrymack/go-course-project.git/internal/storage/DB"
)

type Service struct {
	db     *storage.Postgres
	client *client.Client
}

func NewService(postgres *storage.Postgres, client *client.Client) *Service {
	return &Service{
		db:     postgres,
		client: client,
	}
}
