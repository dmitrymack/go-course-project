package service

import (
	"context"
	"errors"

	"github.com/dmitrymack/go-course-project.git/internal/model"
	storage "github.com/dmitrymack/go-course-project.git/internal/storage/DB"
)

var ErrInvalidOrderNumber = errors.New("invalid order number")

func (s *Service) GetOrders(ctx context.Context, userID int64) ([]model.Order, error) {
	return s.db.GetOrdersByUser(ctx, userID)
}

func (s *Service) CreateOrder(ctx context.Context, number string, userID int64) (model.Order, error) {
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
