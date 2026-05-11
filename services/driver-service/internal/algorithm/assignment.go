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

func FindNearestDriver(candidates []DriverCandidate, order OrderLocation) *DriverCandidate {
	if len(candidates) == 0 {
		return nil
	}
	best := &candidates[0]
	bestDistance := haversineDistance(
		candidates[0].Latitude, candidates[0].Longitude,
		order.Latitude, order.Longitude,
	)
	for i := 1; i < len(candidates); i++ {
		distance := haversineDistance(
			candidates[i].Latitude, candidates[i].Longitude,
			order.Latitude, order.Longitude,
		)

		if distance < bestDistance {
			bestDistance = distance
			best = &candidates[i]
		}
	}
	return best

}

// finding best driver
func scoreDriver(candidate DriverCandidate, order OrderLocation) ScoredDriver {
	distance := haversineDistance(
		candidate.Latitude, candidate.Longitude,
		order.Latitude, order.Longitude,
	)
	const maxRadiusMeters = 5000.0
	distanceScore := 1.0 - (distance / maxRadiusMeters)
	if distanceScore < 0 {
		distanceScore = 0
		// Clamp to 0 — driver further than 5km gets 0 distance score.
		// math.Max(0, value) could also be used.
	}
	ratingScore := candidate.Rating / 5.0

	acceptanceScore := candidate.AcceptanceRate
	finalScore := (distanceScore * 0.5) +
		(ratingScore * 0.3) +
		(acceptanceScore * 0.2)

	return ScoredDriver{
		DriverCandidate: candidate,
		Score:           finalScore,
	}
}

// calculating haversine distance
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
