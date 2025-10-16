// Package ingest
package ingest

import (
	"encoding/json"

	"mavstore/internal/storage"

	"github.com/google/uuid"
)

// Ingests tlog and stores MAVLink messages in db
func IngestTlog(db *storage.DB, sessionID uuid.UUID, path string) (int, error) {
	// use batch inserts for efficiency
	const batchSize = 1000
	batch := make([]storage.Telemetry, 0, batchSize)
	total := 0

	// MAVLink message handler
	err := ParseFile(path, func(m MAVLinkMessage) error {
		payload, err := json.Marshal(m.Payload)
		if err != nil {
			return err
		}

		// build telemetry batch
		batch = append(batch, storage.Telemetry{
			SessionID: sessionID,
			Timestamp: m.Timestamp.UnixMilli(),
			SysID:     m.SysID,
			CompID:    m.CompID,
			MsgID:     m.MsgID,
			Payload:   payload,
		})
		total++

		// insert into db
		if len(batch) >= batchSize {
			if err := db.InsertTelemetry(batch...); err != nil {
				return err
			}
			batch = batch[:0]
		}
		return nil
	})
	if err != nil {
		return total, err
	}

	// insert leftover telemetry
	if len(batch) > 0 {
		if err := db.InsertTelemetry(batch...); err != nil {
			return total, err
		}
	}

	return total, nil
}
