package service

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/dmitrymack/go-course-project.git/internal/client"
	"github.com/dmitrymack/go-course-project.git/internal/model"
	storage "github.com/dmitrymack/go-course-project.git/internal/storage/DB"
)

var ErrInvalidOrderNumber = errors.New("invalid order number")

func (s *GeneralService) GetOrders(ctx context.Context, userID int64) ([]model.Order, error) {
	return s.db.GetOrdersByUser(ctx, userID)
}

func (s *GeneralService) CreateOrder(ctx context.Context, number string, userID int64) (model.Order, error) {
	err := LuhnChecking(number)
	if err != nil {
		return model.Order{}, err
	}

	existingOrder, err := s.db.FindOrderByNumber(ctx, number)
	if err != nil {
		if errors.Is(err, storage.ErrOrderNotFound) {
			return s.db.CreateOrder(ctx, number, userID)
		}

		return model.Order{}, err
	}

	if existingOrder.UserID == userID {
		return existingOrder, storage.ErrOrderExist
	}

	return model.Order{}, storage.ErrOrderBelongsToAnotherUser

}

func (s *GeneralService) StartAccrualWorker(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	s.processOrders(ctx)

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			s.processOrders(ctx)
		}
	}
}

func (s *GeneralService) processOrders(ctx context.Context) {
	orders, err := s.db.GetUnfinishedOrders(ctx)
	if err != nil {
		log.Println(err)
		return
	}

	for _, order := range orders {
		s.processOrder(ctx, order)
	}
}

func (s *GeneralService) processOrder(ctx context.Context, order model.Order) {
	info, err := s.client.GetOrder(ctx, order.Number)
	if err != nil {

		if errors.Is(err, client.ErrOrderNotRegistered) || errors.Is(err, client.ErrTooManyRequests) {
			return
		}

		log.Println(err)
		return
	}

	order.Status = info.Status

	if info.Accrual != nil {
		order.Accrual = info.Accrual
	}

	if err := s.db.UpdateOrder(ctx, order); err != nil {
		log.Println(err)
	}
}

func LuhnChecking(number string) error {
	sum := 0
	double := false

	for i := len(number) - 1; i >= 0; i-- {
		digit := int(number[i] - '0')

		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}

		sum += digit
		double = !double
	}

	if sum%10 != 0 {
		return ErrInvalidOrderNumber
	}

	return nil
}
