package model

import (
	"time"

	"gorm.io/gorm"
)

type Order struct {
	ID          string         `gorm:"type:varchar(36);primaryKey" json:"id"`
	UserID      string         `gorm:"type:varchar(36);not null;index" json:"user_id"`
	Status      string         `gorm:"type:varchar(20);not null;default:'created'" json:"status"`
	TotalAmount float64        `gorm:"type:decimal(10,2);not null" json:"total_amount"`
	Address     string         `gorm:"type:text;not null" json:"address"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Order) TableName() string {
	return "orders"
}

const (
	StatusCreated   = "created"
	StatusAssigned  = "assigned"
	StatusPickedUp  = "picked_up"
	StatusDelivered = "delivered"
	StatusCancelled = "cancelled"
)

var ValidStatuses = map[string]struct{}{
	StatusCreated:   {},
	StatusAssigned:  {},
	StatusPickedUp:  {},
	StatusDelivered: {},
	StatusCancelled: {},
}

//=============Request DTOs=====================

type CreateOrderRequest struct {
	UserID      string  `json:"user_id" binding:"required"`
	Address     string  `json:"address" binding:"required"`
	TotalAmount float64 `json:"total_amount" binding:"required,gt=0"`
}

// body for PATCH /orders/:id/status
type UpdateStatusRequest struct {
	// binding:"required" → status field must be present
	Status string `json:"status" binding:"required"`
}

// ============================Response DTOs=======================
type OrderResponse struct {
	ID          string  `json:"id"`
	UserID      string  `json:"user_id"`
	Status      string  `json:"status"`
	TotalAmount float64 `json:"total_amount"`
	Address     string  `json:"address"`
	CreatedAt   string  `json:"created_at"` // formatted string, not raw time
}

// converting an Order entity to an OrderResponse DTO
func (o *Order) ToResponse() *OrderResponse {
	return &OrderResponse{
		ID:          o.ID,
		UserID:      o.UserID,
		Status:      o.Status,
		TotalAmount: o.TotalAmount,
		Address:     o.Address,
		CreatedAt:   o.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}
