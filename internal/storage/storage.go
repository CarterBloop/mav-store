// Package storage
package storage

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// --- Vehicle ---

func (db *DB) InsertVehicle(name, model, firmware string) (uuid.UUID, error) {
	id := uuid.New()
	createdAt := time.Now().UnixMilli()

	_, err := db.Exec(`
		INSERT INTO vehicles (id, name, model, firmware, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		id[:], name, model, firmware, createdAt)
	return id, err
}

func (db *DB) GetVehicle(id uuid.UUID) (*Vehicle, error) {
	row := db.QueryRow(`
		SELECT id, name, model, firmware, created_at
		FROM vehicles WHERE id = ?`, id[:])

	var v Vehicle
	var rawID []byte

	err := row.Scan(&rawID, &v.Name, &v.Model, &v.Firmware, &v.CreatedAt)
	if err != nil {
		return nil, err
	}

	v.ID, err = uuid.FromBytes(rawID)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (db *DB) GetAllVehicles() ([]Vehicle, error) {
	rows, err := db.Query(`
		SELECT id, name, model, firmware, created_at
		FROM vehicles
		ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vehicles []Vehicle
	for rows.Next() {
		var v Vehicle
		var rawID []byte
		if err := rows.Scan(&rawID, &v.Name, &v.Model, &v.Firmware, &v.CreatedAt); err != nil {
			return nil, err
		}
		v.ID, err = uuid.FromBytes(rawID)
		if err != nil {
			return nil, err
		}
		vehicles = append(vehicles, v)
	}
	return vehicles, rows.Err()
}

func (db *DB) UpdateVehicle(id uuid.UUID, name, model, firmware string) error {
	res, err := db.Exec(`
		UPDATE vehicles
		SET name = ?, model = ?, firmware = ?
		WHERE id = ?`,
		name, model, firmware, id[:],
	)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("vehicle not found: %s", id)
	}

	return nil
}

func (db *DB) DeleteVehicle(id uuid.UUID) error {
	res, err := db.Exec(`DELETE FROM vehicles WHERE id = ?`, id[:])
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("vehicle not found: %s", id)
	}

	return nil
}

// --- Session ---

func (db *DB) InsertSession(vehicleID uuid.UUID, primarySysID int, source string) (uuid.UUID, error) {
	id := uuid.New()
	createdAt := time.Now().UnixMilli()

	_, err := db.Exec(`
		INSERT INTO sessions (id, vehicle_id, primary_sysid, source, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		id[:], vehicleID[:], primarySysID, source, createdAt)
	return id, err
}

func (db *DB) GetSession(id uuid.UUID) (*Session, error) {
	row := db.QueryRow(`
		SELECT id, vehicle_id, primary_sysid, source, created_at
		FROM sessions WHERE id = ?`, id[:])

	var session Session
	var rawID, rawVehicleID []byte

	err := row.Scan(
		&rawID,
		&rawVehicleID,
		&session.PrimarySysID,
		&session.Source,
		&session.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if session.ID, err = uuid.FromBytes(rawID); err != nil {
		return nil, err
	}

	if session.VehicleID, err = uuid.FromBytes(rawVehicleID); err != nil {
		return nil, err
	}

	return &session, nil
}

func (db *DB) GetSessionsForVehicle(vehicleID uuid.UUID) ([]Session, error) {
	rows, err := db.Query(`
		SELECT id, vehicle_id, primary_sysid, source, created_at
		FROM sessions
		WHERE vehicle_id = ?
		ORDER BY created_at DESC`, vehicleID[:])
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		var m Session
		var rawID, rawVehicleID []byte

		err := rows.Scan(
			&rawID,
			&rawVehicleID,
			&m.PrimarySysID,
			&m.Source,
			&m.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if m.ID, err = uuid.FromBytes(rawID); err != nil {
			return nil, err
		}

		if m.VehicleID, err = uuid.FromBytes(rawVehicleID); err != nil {
			return nil, err
		}

		sessions = append(sessions, m)
	}

	return sessions, rows.Err()
}

func (db *DB) UpdateSession(id uuid.UUID, primarySysID int, source string) error {
	res, err := db.Exec(`
		UPDATE sessions
		SET primary_sysid = ?, source = ?
		WHERE id = ?`,
		primarySysID, source, id[:],
	)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("session not found: %s", id)
	}

	return nil
}

func (db *DB) DeleteSession(id uuid.UUID) error {
	res, err := db.Exec(`DELETE FROM sessions WHERE id = ?`, id[:])
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("session not found: %s", id)
	}

	return nil
}

// --- Telemetry ---

func (db *DB) InsertTelemetry(rows ...Telemetry) error {
	if len(rows) == 0 {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	stmt, err := tx.Prepare(`
		INSERT INTO telemetry (session_id, timestamp, sysid, compid, msgid, payload)
		VALUES (?, ?, ?, ?, ?, ?)`,
	)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, t := range rows {
		_, err := stmt.Exec(
			t.SessionID[:],
			t.Timestamp,
			t.SysID,
			t.CompID,
			t.MsgID,
			t.Payload,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (db *DB) GetTelemetryFiltered(
	sessionID uuid.UUID,
	msgid int,
	start, end int64,
	limit int,
) ([]Telemetry, error) {
	query := `
		SELECT id, session_id, timestamp, sysid, compid, msgid, payload
		FROM telemetry
		WHERE session_id = ?`
	args := []any{sessionID[:]}

	if msgid > 0 {
		query += " AND msgid = ?"
		args = append(args, msgid)
	}
	if start > 0 {
		query += " AND timestamp >= ?"
		args = append(args, start)
	}
	if end > 0 {
		query += " AND timestamp <= ?"
		args = append(args, end)
	}

	query += " ORDER BY timestamp ASC"
	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Telemetry
	for rows.Next() {
		var t Telemetry
		var rawSessionID []byte
		if err := rows.Scan(
			&t.ID,
			&rawSessionID,
			&t.Timestamp,
			&t.SysID,
			&t.CompID,
			&t.MsgID,
			&t.Payload,
		); err != nil {
			return nil, err
		}
		t.SessionID, err = uuid.FromBytes(rawSessionID)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// --- Analytics ---

func (db *DB) GetGlobalPositionData(sessionID uuid.UUID) ([]GPSPoint, error) {
	rows, err := db.GetTelemetryFiltered(sessionID, 33, 0, 0, 0)
	if err != nil {
		return nil, err
	}

	points := make([]GPSPoint, 0, len(rows))
	for _, r := range rows {
		var payload struct {
			Lat         int `json:"Lat"`
			Lon         int `json:"Lon"`
			Alt         int `json:"Alt"`
			RelativeAlt int `json:"RelativeAlt"`
			Vx          int `json:"Vx"`
			Vy          int `json:"Vy"`
			Vz          int `json:"Vz"`
		}
		if err := json.Unmarshal(r.Payload, &payload); err != nil {
			continue // skip invalid payloads
		}

		points = append(points, GPSPoint{
			Timestamp: r.Timestamp,
			Lat:       float64(payload.Lat) / 1e7, // degE7 -> deg
			Lon:       float64(payload.Lon) / 1e7,
			Alt:       float64(payload.RelativeAlt) / 1000.0, // mm -> m
			Vx:        float64(payload.Vx) / 100.0,           // cm/s -> m/s
			Vy:        float64(payload.Vy) / 100.0,
			Vz:        float64(payload.Vz) / 100.0,
		})
	}
	return points, nil
}
