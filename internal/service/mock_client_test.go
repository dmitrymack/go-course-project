package service

import (
	"context"

	"github.com/dmitrymack/go-course-project.git/internal/model"
)

type mockClient struct {
	getOrderFn func(context.Context, string) (model.AccrualInfo, error)
}

func (m *mockClient) GetOrder(ctx context.Context, number string) (model.AccrualInfo, error) {
	return m.getOrderFn(ctx, number)
}
