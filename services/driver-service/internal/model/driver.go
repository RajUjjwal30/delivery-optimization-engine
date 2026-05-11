package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type driver struct {
	ID             bson.ObjectID  `bson:"_id,omitempty" json:"id"`
	Name           string         `bson:"name" json:"name"`
	Phone          string         `bson:"phone" json:"phone"`
	Email          string         `bson:"email" json:"email"`
	Status         string         `bson:"status" json:"status"`
	Rating         float64        `bson:"rating" json:"rating"`
	AcceptanceRate float64        `bson:"acceptance_rate" json:"acceptance_rate"`
	ZoneID         string         `bson:"zone_id" json:"zone_id"`
	Location       DriverLocation `bson:"location" json:"location"`
	CreatedAt      time.Time      `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time      `bson:"updated_at"  json:"updated_at"`
}

type DriverLocation struct {
	Type        string     `bson:"type"        json:"type"`
	Coordinates [2]float64 `bson:"coordinates" json:"coordinates"`
}

const (
	StatusAvailable = "available"
	StatusBusy      = "busy"
	StatusOffline   = "offline"
)

type RegisterDriverRequest struct {
	Name   string `json:"name"    binding:"required"`
	Phone  string `json:"phone"   binding:"required"`
	Email  string `json:"email"   binding:"required,email"`
	ZoneID string `json:"zone_id" binding:"required"`
}
type UpdateLocationRequest struct {
	Latitude  float64 `json:"latitude"  binding:"required"`
	Longitude float64 `json:"longitude" binding:"required"`
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}
type DriverResponse struct {
	ID             string         `json:"id"`
	Name           string         `json:"name"`
	Phone          string         `json:"phone"`
	Status         string         `json:"status"`
	Rating         float64        `json:"rating"`
	AcceptanceRate float64        `json:"acceptance_rate"`
	ZoneID         string         `json:"zone_id"`
	Location       DriverLocation `json:"location"`
}

//func (d *Driver) ToResponse() *DriverResponse {
//	return &DriverResponse{
//		ID:             d.ID.Hex(),
//		Name:           d.Name,
//		Phone:          d.Phone,
//		Status:         d.Status,
//		Rating:         d.Rating,
//		AcceptanceRate: d.AcceptanceRate,
//		ZoneID:         d.ZoneID,
//		Location:       d.Location,
//	}
//}
