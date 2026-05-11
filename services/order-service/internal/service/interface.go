package service

import (
	"context"

	"github.com/RajUjjwal30/order-service/internal/model"
)

// OrderService defines all business operations for orders.
type OrderService interface {
	CreateOrder(ctx context.Context, req *model.CreateOrderRequest) (*model.OrderResponse, error)
	GetOrder(ctx context.Context, id string) (*model.OrderResponse, error)
	GetUserOrders(ctx context.Context, userID string) ([]*model.OrderResponse, error)
	UpdateOrderStatus(ctx context.Context, id string, req *model.UpdateStatusRequest) error
}
