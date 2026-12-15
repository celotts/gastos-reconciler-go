package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"gastos-reconciler-go/internal/domain/audit"
)

type AuditRepo struct{ Pool *pgxpool.Pool }

func (r AuditRepo) Create(ctx context.Context, l *audit.Log) error {
	var actor any
	if l.ActorID != "" {
		actor = l.ActorID
	}
	_, err := r.Pool.Exec(ctx, `INSERT INTO audit_logs(id,tenant_id,actor_id,actor_name,action,summary) VALUES($1,$2,$3,$4,$5,$6)`,
		l.ID, l.TenantID, actor, l.ActorName, l.Action, l.Summary)
	return err
}
func (r AuditRepo) List(ctx context.Context, tenantID string, limit int) ([]audit.Log, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := r.Pool.Query(ctx, `SELECT id,tenant_id,COALESCE(actor_id::text,''),actor_name,action,summary,created_at FROM audit_logs WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2`, tenantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []audit.Log{}
	for rows.Next() {
		var l audit.Log
		if err := rows.Scan(&l.ID, &l.TenantID, &l.ActorID, &l.ActorName, &l.Action, &l.Summary, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
