package auth

import "time"

const (
	RoleAdmin    = "admin"
	RoleContador = "contador"
	RoleOperador = "operador"
)

func ValidRole(r string) bool {
	return r == RoleAdmin || r == RoleContador || r == RoleOperador
}

type User struct {
	ID                string     `json:"id"`
	TenantID          string     `json:"tenant_id"`
	Name              string     `json:"name"`
	Email             string     `json:"email"`
	PasswordHash      string     `json:"-"`
	Role              string     `json:"role"`
	Active            bool       `json:"active"`
	FailedLogins      int        `json:"-"`
	LockedUntil       *time.Time `json:"-"`
	MFAEnabled        bool       `json:"mfa_enabled"`
	MFASecretEnc      string     `json:"-"`
	MFARecoveryHashes string     `json:"-"`
	CreatedAt         time.Time  `json:"created_at"`
}
