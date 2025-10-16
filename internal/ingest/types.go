package ingest

import "time"

type MAVLinkMessage struct {
	Timestamp time.Time
	SysID     int
	CompID    int
	MsgID     int
	Payload   any
}
