package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"gastos-reconciler-go/internal/domain/shared"
	"gastos-reconciler-go/internal/domain/tenant"
)

type TenantRepo struct{ Pool *pgxpool.Pool }

func (r TenantRepo) Create(ctx context.Context, t *tenant.Tenant) error {
	_, err := r.Pool.Exec(ctx, `INSERT INTO tenants(id,name,rfc) VALUES($1,$2,$3)`, t.ID, t.Name, t.RFC)
	return mapErr(err)
}
func (r TenantRepo) GetByID(ctx context.Context, id string) (*tenant.Tenant, error) {
	return r.get(ctx, `SELECT id,name,rfc,created_at FROM tenants WHERE id=$1`, id)
}
func (r TenantRepo) GetByRFC(ctx context.Context, rfc string) (*tenant.Tenant, error) {
	return r.get(ctx, `SELECT id,name,rfc,created_at FROM tenants WHERE rfc=$1`, rfc)
}
func (r TenantRepo) get(ctx context.Context, q, arg string) (*tenant.Tenant, error) {
	var t tenant.Tenant
	err := r.Pool.QueryRow(ctx, q, arg).Scan(&t.ID, &t.Name, &t.RFC, &t.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &t, err
}

func (r TenantRepo) Update(ctx context.Context, t *tenant.Tenant) error {
	_, err := r.Pool.Exec(ctx, `UPDATE tenants SET name=$2, rfc=$3 WHERE id=$1`, t.ID, t.Name, t.RFC)
	return mapErr(err)
}
