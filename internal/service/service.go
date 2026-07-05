package service

import storage "github.com/dmitrymack/go-course-project.git/internal/storage/DB"

type Service struct {
	db *storage.Postgres
}

func NewService(postgres *storage.Postgres) *Service {
	return &Service{
		db: postgres,
	}
}
