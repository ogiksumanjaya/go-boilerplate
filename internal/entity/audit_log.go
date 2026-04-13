package entity

import (
	"encoding/json"
	"time"

	"github.com/guregu/null/v6"
)

// AuditLog tracks CRUD actions on the system.
type AuditLog struct {
	ID        int64
	OrgID     int64
	UserID    int64
	Action    string
	TableName string
	RecordID  null.Int
	OldData   json.RawMessage
	NewData   json.RawMessage
	IPAddress null.String
	CreatedAt time.Time
}
