package ingest

import (
	"io"
	"os"

	"github.com/bluenviron/gomavlib/v3/pkg/dialect"
	"github.com/bluenviron/gomavlib/v3/pkg/dialects/ardupilotmega"
	"github.com/bluenviron/gomavlib/v3/pkg/tlog"
)

// ParseFile reads .tlog and streams Telemetry rows into out channel
func ParseFile(path string, handler func(MAVLinkMessage) error) error {
	// open file
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	// tlog dialect defaults to ardupilotmega for now
	dialectRW := &dialect.ReadWriter{Dialect: ardupilotmega.Dialect}
	if err := dialectRW.Initialize(); err != nil {
		return err
	}

	// tlog reader
	reader := tlog.Reader{
		ByteReader: f,
		DialectRW:  dialectRW,
	}
	if err := reader.Initialize(); err != nil {
		return err
	}

	// read entries
	for {
		entry, err := reader.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		msg := entry.Frame.GetMessage()
		m := MAVLinkMessage{
			Timestamp: entry.Time,
			SysID:     int(entry.Frame.GetSystemID()),
			CompID:    int(entry.Frame.GetComponentID()),
			MsgID:     int(msg.GetID()),
			Payload:   msg,
		}

		if err := handler(m); err != nil {
			return err
		}
	}
}
