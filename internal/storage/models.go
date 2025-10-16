package storage

import (
	"github.com/google/uuid"
)

type Vehicle struct {
	ID        uuid.UUID
	Name      string
	Model     string
	Firmware  string
	CreatedAt int64
}

type Session struct {
	ID           uuid.UUID
	VehicleID    uuid.UUID
	PrimarySysID int
	Source       string
	CreatedAt    int64
}

type Telemetry struct {
	ID        int64
	SessionID uuid.UUID
	Timestamp int64
	SysID     int
	CompID    int
	MsgID     int
	Payload   []byte
}

type GPSPoint struct {
	Timestamp int64
	Lat       float64
	Lon       float64
	Alt       float64
	Vx        float64
	Vy        float64
	Vz        float64
}
