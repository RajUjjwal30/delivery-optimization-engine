package algorithm

import "math"

type DriverCandidate struct {
	DriverID       string
	Latitude       float64
	Longitude      float64
	Rating         float64 // 0.0 to 5.0
	AcceptanceRate float64 // 0.0 to 1.0
}

type ScoredDriver struct {
	DriverCandidate // embedding — ScoredDriver has all fields of DriverCandidate
	Score           float64
}
type OrderLocation struct {
	Latitude  float64
	Longitude float64
}

func haversineDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusMeters = 6371000.0
	dLat := degreesToRadians(lat2 - lat1)
	dLon := degreesToRadians(lon2 - lon1)

	lat1Rad := degreesToRadians(lat1)
	lat2Rad := degreesToRadians(lat2)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusMeters * c
}

func degreesToRadians(degrees float64) float64 {
	return degrees * math.Pi / 180
}
