package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	apperrors "github.com/RajUjjwal30/order-service/internal/apperrors"
	"github.com/RajUjjwal30/order-service/internal/model"
	"github.com/RajUjjwal30/order-service/internal/repository"
)

type orderService struct {
	repo   repository.OrderRepository
	logger *zap.Logger
}

var _ OrderService = (*orderService)(nil)

func NewOrderService(repo repository.OrderRepository, logger *zap.Logger) OrderService {
	return &orderService{
		repo:   repo,
		logger: logger,
	}
}

// CreateOrder — all business decisions live here
//
// Spring Boot equivalent:
//
//	@Service
//	@Transactional
//	public OrderResponse createOrder(CreateOrderRequest req) { ... }
func (s *orderService) CreateOrder(ctx context.Context, req *model.CreateOrderRequest) (*model.OrderResponse, error) {

	// Business rule 1: ID is always server-generated
	// Business rule 2: status always starts as "created"
	// Business rule 3: timestamps are always UTC
	order := &model.Order{
		ID:          uuid.New().String(),
		UserID:      req.UserID,
		Status:      model.StatusCreated,
		TotalAmount: req.TotalAmount,
		Address:     req.Address,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	s.logger.Info("service: creating order",
		zap.String("user_id", req.UserID),
		zap.Float64("amount", req.TotalAmount),
	)

	err := s.repo.Create(ctx, order)
	if err != nil {
		// Business decision: any DB error during create = 500 for client
		// Repository gave us a raw error, we decide it means Internal Server Error
		s.logger.Error("service: order creation failed", zap.Error(err))
		return nil, apperrors.Internal("failed to create order")
	}

	s.logger.Info("service: order created successfully",
		zap.String("order_id", order.ID),
	)

	return order.ToResponse(), nil
}

// GetOrder — service decides what "not found from DB" means
func (s *orderService) GetOrder(ctx context.Context, id string) (*model.OrderResponse, error) {

	// Business rule: empty id is a bad request
	if id == "" {
		return nil, apperrors.BadRequest("order id cannot be empty")
	}

	order, err := s.repo.GetByID(ctx, id)
	if err != nil {
		// Business decision: check WHY it failed
		// errors.Is() unwraps the error chain to find gorm.ErrRecordNotFound
		// even if it is wrapped inside fmt.Errorf("repository.GetByID: %w", err)
		//
		// Spring Boot equivalent:
		//   catch (EntityNotFoundException e) { throw new OrderNotFoundException() }
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Business decision: not found in DB = 404 for client
			return nil, apperrors.NotFound(fmt.Sprintf("order %s not found", id))
		}

		// Business decision: any other DB error = 500 for client
		s.logger.Error("service: failed to get order", zap.Error(err), zap.String("order_id", id))
		return nil, apperrors.Internal("failed to retrieve order")
	}

	return order.ToResponse(), nil
}

// GetUserOrders — service decides if empty result is ok
func (s *orderService) GetUserOrders(ctx context.Context, userID string) ([]*model.OrderResponse, error) {

	if userID == "" {
		return nil, apperrors.BadRequest("user id cannot be empty")
	}

	orders, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		s.logger.Error("service: failed to get user orders", zap.Error(err), zap.String("user_id", userID))
		return nil, apperrors.Internal("failed to retrieve orders")
	}

	// Business decision: empty list is NOT an error
	// It just means this user has placed no orders yet
	// Return empty list with 200 OK — client handles empty state in UI
	responses := make([]*model.OrderResponse, 0, len(orders))
	for _, order := range orders {
		responses = append(responses, order.ToResponse())
	}

	return responses, nil
}

// UpdateOrderStatus — all status validation is a business rule
func (s *orderService) UpdateOrderStatus(ctx context.Context, id string, req *model.UpdateStatusRequest) error {

	// Business rule: only these statuses are valid
	// This is a BUSINESS decision — repository has no idea what statuses are valid
	if _, ok := model.ValidStatuses[req.Status]; !ok {
		return apperrors.BadRequest(
			fmt.Sprintf("invalid status '%s'. valid values are: created, assigned, picked_up, delivered, cancelled", req.Status),
		)
	}

	rowsAffected, err := s.repo.UpdateStatus(ctx, id, req.Status)
	if err != nil {
		s.logger.Error("service: failed to update status", zap.Error(err), zap.String("order_id", id))
		return apperrors.Internal("failed to update order status")
	}

	// Business decision: 0 rows updated means order does not exist
	// Repository returned raw number, service interprets what it means
	// Spring Boot equivalent:
	//   if (updatedCount == 0) throw new EntityNotFoundException("Order not found")
	if rowsAffected == 0 {
		return apperrors.NotFound(fmt.Sprintf("order %s not found", id))
	}

	s.logger.Info("service: order status updated",
		zap.String("order_id", id),
		zap.String("new_status", req.Status),
	)

	return nil
}
