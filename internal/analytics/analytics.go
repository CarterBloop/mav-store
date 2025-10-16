// Package Analytics
package analytics

import (
	"errors"
	"math"
	"mavstore/internal/storage"
	"time"

	"github.com/umahmood/haversine"

	"github.com/google/uuid"
)

type FlightMetrics struct {
	SessionID      uuid.UUID          `json:"session_id"`
	NumSamples     int                `json:"num_samples"`
	TotalDistanceM float64            `json:"total_distance_m"`
	AverageSpeedMS float64            `json:"average_speed_m_s"`
	MaxSpeedMS     float64            `json:"max_speed_m_s"`
	MinAltitudeM   float64            `json:"min_altitude_m"`
	MaxAltitudeM   float64            `json:"max_altitude_m"`
	Duration       time.Duration      `json:"duration"`
	Points         []storage.GPSPoint `json:"points"`
}

func GetFlightMetrics(points []storage.GPSPoint) (*FlightMetrics, error) {
	if len(points) < 2 {
		return nil, errors.New("less than two GPS points")
	}

	var totalDist, totalSpeed, maxSpeed float64
	minAlt, maxAlt := points[0].Alt, points[0].Alt
	start, end := points[0].Timestamp, points[len(points)-1].Timestamp

	for i := 1; i < len(points); i++ {
		p1 := haversine.Coord{Lat: points[i-1].Lat, Lon: points[i-1].Lon}
		p2 := haversine.Coord{Lat: points[i].Lat, Lon: points[i].Lon}
		_, km := haversine.Distance(p1, p2)
		totalDist += km * 1000.0

		speed := math.Sqrt(points[i].Vx*points[i].Vx + points[i].Vy*points[i].Vy + points[i].Vz*points[i].Vz)
		totalSpeed += speed
		if speed > maxSpeed {
			maxSpeed = speed
		}
		if points[i].Alt < minAlt {
			minAlt = points[i].Alt
		}
		if points[i].Alt > maxAlt {
			maxAlt = points[i].Alt
		}
	}

	return &FlightMetrics{
		NumSamples:     len(points),
		TotalDistanceM: totalDist,
		AverageSpeedMS: totalSpeed / float64(len(points)),
		MaxSpeedMS:     maxSpeed,
		MinAltitudeM:   minAlt,
		MaxAltitudeM:   maxAlt,
		Duration:       time.Duration(end-start) * time.Millisecond,
		Points:         points,
	}, nil
}
