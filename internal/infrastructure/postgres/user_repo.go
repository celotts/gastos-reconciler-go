package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"gastos-reconciler-go/internal/domain/auth"
	"gastos-reconciler-go/internal/domain/shared"
)

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return shared.Conflict("ya existe un registro con esos datos")
	}
	if errors.As(err, &pgErr) && (pgErr.Code == "23503" || pgErr.Code == "22P02") {
		return shared.ErrNotFound
	}
	return err
}

type UserRepo struct{ Pool *pgxpool.Pool }

const userCols = `id,tenant_id,name,email,password_hash,role,active,created_at`

func scanUser(row pgx.Row) (*auth.User, error) {
	var u auth.User
	err := row.Scan(&u.ID, &u.TenantID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.Active, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &u, err
}
func (r UserRepo) CreateUser(ctx context.Context, u *auth.User) error {
	_, err := r.Pool.Exec(ctx, `INSERT INTO users(id,tenant_id,name,email,password_hash,role,active) VALUES($1,$2,$3,$4,$5,$6,$7)`,
		u.ID, u.TenantID, u.Name, strings.ToLower(u.Email), u.PasswordHash, u.Role, u.Active)
	return mapErr(err)
}
func (r UserRepo) GetUserByEmail(ctx context.Context, email string) (*auth.User, error) {
	return scanUser(r.Pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE lower(email)=lower($1)`, email))
}
func (r UserRepo) GetUserByID(ctx context.Context, tenantID, id string) (*auth.User, error) {
	return scanUser(r.Pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE tenant_id=$1 AND id=$2`, tenantID, id))
}
func (r UserRepo) ListUsers(ctx context.Context, tenantID string) ([]auth.User, error) {
	rows, err := r.Pool.Query(ctx, `SELECT `+userCols+` FROM users WHERE tenant_id=$1 ORDER BY created_at`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []auth.User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, rows.Err()
}
