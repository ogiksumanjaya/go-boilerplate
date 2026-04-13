package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gixtech/go-boilerplate/internal/dto"
	"github.com/gixtech/go-boilerplate/internal/entity"
)

// AuditLogRepository abstracts chronological read/write system action records.
type AuditLogRepository interface {
	Save(ctx context.Context, log *entity.AuditLog) error
	ListByRecord(ctx context.Context, orgID int64, tableName string, recordID int64, params dto.PaginationParams) ([]*entity.AuditLog, int64, error)
	ListByUser(ctx context.Context, orgID int64, userID int64, params dto.PaginationParams) ([]*entity.AuditLog, int64, error)
}

type auditLogRepository struct {
	db *pgxpool.Pool
}

// NewAuditLogRepository creates Postgres abstraction for Audit events.
func NewAuditLogRepository(db *pgxpool.Pool) AuditLogRepository {
	return &auditLogRepository{db: db}
}

func (r *auditLogRepository) Save(ctx context.Context, log *entity.AuditLog) error {
	const q = `
		INSERT INTO audit_logs (org_id, user_id, action, table_name, record_id, old_data, new_data, ip_address)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at`
	return r.db.QueryRow(ctx, q,
		log.OrgID, log.UserID, log.Action, log.TableName,
		log.RecordID, log.OldData, log.NewData, log.IPAddress,
	).Scan(&log.ID, &log.CreatedAt)
}

func (r *auditLogRepository) ListByRecord(ctx context.Context, orgID int64, tableName string, recordID int64, params dto.PaginationParams) ([]*entity.AuditLog, int64, error) {
	return r.list(ctx, params, "org_id = $1 AND table_name = $2 AND record_id = $3", []interface{}{orgID, tableName, recordID})
}

func (r *auditLogRepository) ListByUser(ctx context.Context, orgID int64, userID int64, params dto.PaginationParams) ([]*entity.AuditLog, int64, error) {
	return r.list(ctx, params, "org_id = $1 AND user_id = $2", []interface{}{orgID, userID})
}

func (r *auditLogRepository) list(ctx context.Context, params dto.PaginationParams, filter string, args []interface{}) ([]*entity.AuditLog, int64, error) {
	var total int64

	countQ := fmt.Sprintf(`SELECT COUNT(*) FROM audit_logs WHERE %s`, filter)
	if err := r.db.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	listQ := fmt.Sprintf(`
		SELECT id, org_id, user_id, action, table_name, record_id, old_data, new_data, ip_address, created_at
		FROM audit_logs WHERE %s
		ORDER BY %s %s LIMIT $%d OFFSET $%d`, filter, params.Sort, params.Order, len(args)+1, len(args)+2)

	queryArgs := append(args, params.Limit, (params.Page-1)*params.Limit)

	rows, err := r.db.Query(ctx, listQ, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []*entity.AuditLog
	for rows.Next() {
		var l entity.AuditLog
		if err := rows.Scan(
			&l.ID, &l.OrgID, &l.UserID, &l.Action, &l.TableName,
			&l.RecordID, &l.OldData, &l.NewData, &l.IPAddress, &l.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		logs = append(logs, &l)
	}

	return logs, total, rows.Err()
}
