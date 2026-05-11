package repository

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/RajUjjwal30/driver-service/internal/model"
)

type DriverRepository interface {
	Create(ctx context.Context, driver *model.Driver) error
	GetByID(ctx context.Context, id bson.ObjectID) (*model.Driver, error)
	UpdateLocation(ctx context.Context, id bson.ObjectID, location model.DriverLocation) error
	UpdateStatus(ctx context.Context, id bson.ObjectID, status string) (int64, error)
	FindAvailableDriversNear(
		ctx context.Context,
		latitude float64,
		longitude float64,
		radiusMeters float64,
	) ([]*model.Driver, error)
}
