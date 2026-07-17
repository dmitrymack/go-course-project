package service

import (
	"context"

	"github.com/dmitrymack/go-course-project.git/internal/client"
	"github.com/dmitrymack/go-course-project.git/internal/model"
	storage "github.com/dmitrymack/go-course-project.git/internal/storage/DB"
)

type Service interface {
	RegisterUser(ctx context.Context, login, password string) (string, error)
	LoginUser(ctx context.Context, login, password string) (string, error)

	GetOrders(ctx context.Context, userID int64) ([]model.Order, error)
	CreateOrder(ctx context.Context, number string, userID int64) (model.Order, error)

	GetUserBalance(ctx context.Context, userID int64) (model.Balance, error)
	GetUserWithdrawals(ctx context.Context, userID int64) ([]model.Withdraw, error)
	Withdraw(ctx context.Context, userID int64, order string, sum float64) error
}
type GeneralService struct {
	db     storage.Storage
	client client.AccrualClient
}

func NewService(db storage.Storage, client client.AccrualClient) *GeneralService {
	return &GeneralService{
		db:     db,
		client: client,
	}
}
