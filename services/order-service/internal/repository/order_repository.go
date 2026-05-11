package repository

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/RajUjjwal30/order-service/internal/model"
)

// GormOrderRepository only talks to the database.
// It knows nothing about HTTP, error codes, or business rules.
// It only knows: run query, return result or return raw error.
//
// Spring Boot equivalent:
//
//	@Repository
//	public class OrderRepositoryImpl implements OrderRepository {
//	    // only JPA calls here, no business logic
//	}
type GormOrderRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

var _ OrderRepository = (*GormOrderRepository)(nil)

func NewGormOrderRepository(db *gorm.DB, logger *zap.Logger) OrderRepository {
	return &GormOrderRepository{
		db:     db,
		logger: logger,
	}
}

// Create inserts a new order.
// If it fails, return the raw database error.
// Service decides what that error means for the business.
func (r *GormOrderRepository) Create(ctx context.Context, order *model.Order) error {
	result := r.db.WithContext(ctx).Create(order)

	if result.Error != nil {
		// Only log here — we are the closest to the database
		// so we know what the raw DB error is
		r.logger.Error("db: failed to insert order",
			zap.Error(result.Error),
			zap.String("order_id", order.ID),
		)
		// Return raw error wrapped with context
		// NOT apperrors.Internal() — that is a business decision
		// Service will decide what to do with this error
		return fmt.Errorf("repository.Create: %w", result.Error)
	}

	r.logger.Info("db: order inserted",
		zap.String("order_id", order.ID),
	)

	return nil
}

// GetByID fetches one order by primary key.
// If not found, returns gorm.ErrRecordNotFound wrapped with context.
// Service decides what "not found" means — maybe 404, maybe a default value.
func (r *GormOrderRepository) GetByID(ctx context.Context, id string) (*model.Order, error) {
	var order model.Order

	result := r.db.WithContext(ctx).First(&order, "id = ?", id)

	if result.Error != nil {
		r.logger.Error("db: failed to get order by id",
			zap.Error(result.Error),
			zap.String("order_id", id),
		)
		// Wrap gorm.ErrRecordNotFound so service can check it with errors.Is()
		// Repository does NOT convert this to apperrors.NotFound()
		// That is the service's job
		return nil, fmt.Errorf("repository.GetByID: %w", result.Error)
	}

	return &order, nil
}

// GetByUserID fetches all orders for a user.
// Returns empty slice if user has no orders — not an error.
func (r *GormOrderRepository) GetByUserID(ctx context.Context, userID string) ([]*model.Order, error) {
	var orders []*model.Order

	result := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&orders)

	if result.Error != nil {
		r.logger.Error("db: failed to get orders by user id",
			zap.Error(result.Error),
			zap.String("user_id", userID),
		)
		return nil, fmt.Errorf("repository.GetByUserID: %w", result.Error)
	}

	// No error if slice is empty
	// Having zero orders is a valid state — not a business error
	// Service decides if empty list is a problem or not
	return orders, nil
}

// UpdateStatus updates the status column.
// Returns RowsAffected so service can decide what 0 means.
// Repository does NOT decide "0 rows = not found" — that is business logic.
//
// We change return type to (int64, error) so service gets raw DB result.
func (r *GormOrderRepository) UpdateStatus(ctx context.Context, id string, status string) (int64, error) {
	result := r.db.WithContext(ctx).
		Model(&model.Order{}).
		Where("id = ?", id).
		Update("status", status)

	if result.Error != nil {
		r.logger.Error("db: failed to update order status",
			zap.Error(result.Error),
			zap.String("order_id", id),
		)
		return 0, fmt.Errorf("repository.UpdateStatus: %w", result.Error)
	}

	// Return raw RowsAffected — service interprets what this number means
	return result.RowsAffected, nil
}
