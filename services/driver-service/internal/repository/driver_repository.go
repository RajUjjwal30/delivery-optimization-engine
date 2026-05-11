package repository

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"

	"github.com/RajUjjwal30/driver-service/internal/model"
)

type MongoDriverRepository struct {
	collection *mongo.Collection
	logger     *zap.Logger
}

var _ DriverRepository = (*MongoDriverRepository)(nil)

func NewMongoDriverRepository(db *mongo.Database, logger *zap.Logger) (DriverRepository, error) {
	collection := db.Collection("drivers")

	repo := &MongoDriverRepository{
		collection: collection,
		logger:     logger,
	}

	if err := repo.createIndexes(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to create driver indexes: %w", err)
	}

	return repo, nil
}

func (r *MongoDriverRepository) createIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "location", Value: "2dsphere"}},
		},
		{
			Keys: bson.D{{Key: "status", Value: 1}},
		},
		{
			Keys: bson.D{
				{Key: "zone_id", Value: 1},
				{Key: "status", Value: 1},
			},
		},
	}

	_, err := r.collection.Indexes().CreateMany(ctx, indexes)
	if err != nil {
		return fmt.Errorf("createIndexes: %w", err)
	}

	r.logger.Info("mongodb: driver indexes created successfully")
	return nil
}

func (r *MongoDriverRepository) Create(ctx context.Context, driver *model.Driver) error {
	_, err := r.collection.InsertOne(ctx, driver)
	if err != nil {
		r.logger.Error("mongodb: failed to insert driver", zap.Error(err))
		return fmt.Errorf("repository.Create: %w", err)
	}

	r.logger.Info("mongodb: driver inserted", zap.String("driver_id", driver.ID.Hex()))
	return nil
}

func (r *MongoDriverRepository) GetByID(ctx context.Context, id bson.ObjectID) (*model.Driver, error) {
	var driver model.Driver

	filter := bson.M{"_id": id}
	err := r.collection.FindOne(ctx, filter).Decode(&driver)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, mongo.ErrNoDocuments
		}
		r.logger.Error("mongodb: failed to get driver", zap.Error(err))
		return nil, fmt.Errorf("repository.GetByID: %w", err)
	}

	return &driver, nil
}

func (r *MongoDriverRepository) UpdateLocation(ctx context.Context, id bson.ObjectID, location model.DriverLocation) error {
	filter := bson.M{"_id": id}
	update := bson.M{
		"$set": bson.M{
			"location":   location,
			"updated_at": time.Now().UTC(),
		},
	}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		r.logger.Error("mongodb: failed to update location", zap.Error(err))
		return fmt.Errorf("repository.UpdateLocation: %w", err)
	}

	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

func (r *MongoDriverRepository) UpdateStatus(ctx context.Context, id bson.ObjectID, status string) (int64, error) {
	filter := bson.M{"_id": id}
	update := bson.M{
		"$set": bson.M{
			"status":     status,
			"updated_at": time.Now().UTC(),
		},
	}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		r.logger.Error("mongodb: failed to update status", zap.Error(err))
		return 0, fmt.Errorf("repository.UpdateStatus: %w", err)
	}

	return result.MatchedCount, nil
}

func (r *MongoDriverRepository) FindAvailableDriversNear(
	ctx context.Context,
	latitude float64,
	longitude float64,
	radiusMeters float64,
) ([]*model.Driver, error) {

	filter := bson.M{
		"location": bson.M{
			"$nearSphere": bson.M{
				"$geometry": bson.M{
					"type":        "Point",
					"coordinates": bson.A{longitude, latitude},
				},
				"$maxDistance": radiusMeters,
			},
		},
		"status": model.StatusAvailable,
	}

	opts := options.Find().SetLimit(20)

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		r.logger.Error("mongodb: geospatial query failed", zap.Error(err))
		return nil, fmt.Errorf("repository.FindAvailableDriversNear: %w", err)
	}
	defer cursor.Close(ctx)

	var drivers []*model.Driver
	if err := cursor.All(ctx, &drivers); err != nil {
		return nil, fmt.Errorf("repository.FindAvailableDriversNear decode: %w", err)
	}

	r.logger.Info("mongodb: found available drivers",
		zap.Int("count", len(drivers)),
	)

	return drivers, nil
}
