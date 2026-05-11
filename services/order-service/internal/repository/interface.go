package repository

import (
	"context"

	"github.com/RajUjjwal30/order-service/internal/model"
)

type OrderRepository interface {
	Create(ctx context.Context, order *model.Order) error

	GetByID(ctx context.Context, id string) (*model.Order, error)

	GetByUserID(ctx context.Context, userID string) ([]*model.Order, error)

	UpdateStatus(ctx context.Context, id string, status string) (int64, error)
}
