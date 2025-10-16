package storage

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

type DB struct {
	*sql.DB
}

func NewDB(path string) (*DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	_, _ = db.Exec(`PRAGMA foreign_keys = ON;`)
	schema := `
CREATE TABLE IF NOT EXISTS vehicles (
	id BLOB(16) PRIMARY KEY,
    name TEXT,
    model TEXT,
    firmware TEXT,
    created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
	id BLOB(16) PRIMARY KEY,
    vehicle_id BLOB(16) NOT NULL,
	primary_sysid INTEGER,
    source TEXT,
    created_at INTEGER NOT NULL,
	FOREIGN KEY (vehicle_id) REFERENCES vehicles(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_session_vehicle ON sessions(vehicle_id, created_at);

CREATE TABLE IF NOT EXISTS telemetry (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id BLOB(16) NOT NULL,
    timestamp INTEGER NOT NULL,
    sysid INTEGER NOT NULL,
    compid INTEGER NOT NULL,
    msgid INTEGER NOT NULL,
    payload BLOB,
    FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_telemetry_session ON telemetry(session_id, timestamp);
`
	_, err = db.Exec(schema)
	if err != nil {
		return nil, err
	}
	return &DB{db}, nil
}
