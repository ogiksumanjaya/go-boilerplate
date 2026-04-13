package audit

import (
	"context"
	"encoding/json"

	"github.com/gixtech/go-boilerplate/internal/entity"
	"github.com/gixtech/go-boilerplate/internal/middleware"
	"github.com/gixtech/go-boilerplate/internal/repository"
	"github.com/guregu/null/v6"
)

// LogAction is a generalized helper to format and persist audit trail logs
// gracefully extracting environmental properties directly from request context.
func LogAction(
	ctx context.Context,
	auditRepo repository.AuditLogRepository,
	action string,
	tableName string,
	recordID int64,
	oldData interface{},
	newData interface{},
) error {
	var oldJSON, newJSON json.RawMessage

	if oldData != nil {
		if b, err := json.Marshal(oldData); err == nil {
			oldJSON = b
		}
	}
	if newData != nil {
		if b, err := json.Marshal(newData); err == nil {
			newJSON = b
		}
	}

	logEntry := &entity.AuditLog{
		OrgID:     middleware.GetOrgID(ctx),
		UserID:    middleware.GetUserID(ctx),
		Action:    action,
		TableName: tableName,
		OldData:   oldJSON,
		NewData:   newJSON,
	}

	if recordID > 0 {
		logEntry.RecordID = null.IntFrom(recordID)
	}

	return auditRepo.Save(context.WithoutCancel(ctx), logEntry) // Use non-cancellable context to ensure audit is saved even if request is aborted
}
