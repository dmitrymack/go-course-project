package service

import (
	"context"

	"github.com/dmitrymack/go-course-project.git/internal/model"
)

func (s *GeneralService) GetUserBalance(ctx context.Context, userID int64) (model.Balance, error) {
	return s.db.GetUserBalance(ctx, userID)
}

func (s *GeneralService) GetUserWithdrawals(ctx context.Context, userID int64) ([]model.Withdraw, error) {
	return s.db.GetUserWithdrawals(ctx, userID)
}

func (s *GeneralService) Withdraw(ctx context.Context, userID int64, orderNum string, sum float64) error {
	err := LuhnChecking(orderNum)
	if err != nil {
		return err
	}

	return s.db.CreateWithdraw(ctx, userID, orderNum, sum)
}
