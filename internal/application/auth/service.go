package auth

import (
	"context"
	"fmt"
	"strings"
	"time"

	domauth "gastos-reconciler-go/internal/domain/auth"
	"gastos-reconciler-go/internal/domain/reconciliation"
	"gastos-reconciler-go/internal/domain/shared"
	"gastos-reconciler-go/internal/domain/tenant"
	"gastos-reconciler-go/internal/infrastructure/security"
)

type Service struct {
	Tenants    tenant.Repository
	Users      domauth.Repository
	Hasher     security.PasswordHasher
	JWT        security.JWTManager
	RefreshTTL time.Duration
	Audit      func(ctx context.Context, tenantID, actorID, actorName, action, summary string)
}

func (s Service) audit(ctx context.Context, tenantID, actorID, actorName, action, summary string) {
	if s.Audit != nil {
		s.Audit(ctx, tenantID, actorID, actorName, action, summary)
	}
}

func (s Service) startSession(ctx context.Context, user *domauth.User, device string) (*SessionTokens, error) {
	if device == "" {
		device = "web"
	}
	refresh := security.RandomToken()
	jti := security.NewID()
	sess := &domauth.Session{
		ID: security.NewID(), TenantID: user.TenantID, UserID: user.ID, Device: device,
		RefreshHash: security.HashToken(refresh), AccessJTI: jti,
		ExpiresAt: time.Now().Add(s.RefreshTTL),
	}
	if err := s.Users.CreateSession(ctx, sess); err != nil {
		return nil, err
	}
	access, err := s.JWT.Issue(security.Claims{
		Subject: user.ID, TenantID: user.TenantID, Role: user.Role,
		Email: user.Email, Name: user.Name, JTI: jti,
	})
	if err != nil {
		return nil, err
	}
	return &SessionTokens{AccessToken: access, RefreshToken: refresh, ExpiresAt: sess.ExpiresAt}, nil
}

func (s Service) Register(ctx context.Context, companyName, rfc, name, email, password string) (*domauth.User, *tenant.Tenant, *SessionTokens, error) {
	rfc = reconciliation.NormalizeRFC(rfc)
	if strings.TrimSpace(companyName) == "" || strings.TrimSpace(name) == "" {
		return nil, nil, nil, shared.Validation("el nombre de la empresa y tu nombre son obligatorios")
	}
	if !reconciliation.ValidRFC(rfc) {
		return nil, nil, nil, shared.Validation("el RFC de la empresa no tiene un formato válido (ejemplo: ABC010101AA1)")
	}
	if !strings.Contains(email, "@") {
		return nil, nil, nil, shared.Validation("el correo no es válido")
	}
	if len(password) < 8 {
		return nil, nil, nil, shared.Validation("la contraseña debe tener al menos 8 caracteres")
	}
	t := &tenant.Tenant{ID: security.NewID(), Name: strings.TrimSpace(companyName), RFC: rfc}
	if err := s.Tenants.Create(ctx, t); err != nil {
		if err == shared.ErrConflict || strings.Contains(err.Error(), "ya existe") {
			return nil, nil, nil, shared.Conflict("ya existe una empresa registrada con ese RFC")
		}
		return nil, nil, nil, err
	}
	hash, err := s.Hasher.Hash(password)
	if err != nil {
		return nil, nil, nil, err
	}
	u := &domauth.User{
		ID: security.NewID(), TenantID: t.ID, Name: strings.TrimSpace(name),
		Email: strings.ToLower(strings.TrimSpace(email)), PasswordHash: hash,
		Role: domauth.RoleAdmin, Active: true,
	}
	if err := s.Users.CreateUser(ctx, u); err != nil {
		return nil, nil, nil, shared.Conflict("ya existe una cuenta con ese correo")
	}
	tokens, err := s.startSession(ctx, u, "web")
	if err != nil {
		return nil, nil, nil, err
	}
	s.audit(ctx, t.ID, u.ID, u.Name, "empresa_registrada", fmt.Sprintf("%s registró la empresa %s (%s) y quedó como administrador.", u.Name, t.Name, t.RFC))
	return u, t, tokens, nil
}

func (s Service) Login(ctx context.Context, email, password, device string) (*domauth.User, *tenant.Tenant, *SessionTokens, error) {
	u, err := s.Users.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil || !u.Active || !s.Hasher.Compare(u.PasswordHash, password) {
		return nil, nil, nil, fmt.Errorf("%w: correo o contraseña incorrectos", shared.ErrUnauthorized)
	}
	t, err := s.Tenants.GetByID(ctx, u.TenantID)
	if err != nil {
		return nil, nil, nil, err
	}
	tokens, err := s.startSession(ctx, u, device)
	if err != nil {
		return nil, nil, nil, err
	}
	s.audit(ctx, u.TenantID, u.ID, u.Name, "inicio_sesion", fmt.Sprintf("%s inició sesión desde %s.", u.Name, deviceOr(device)))
	return u, t, tokens, nil
}
func deviceOr(d string) string {
	if d == "" {
		return "web"
	}
	return d
}

// Refresh rotates the refresh token: the old one stops working immediately.
func (s Service) Refresh(ctx context.Context, refreshToken string) (*SessionTokens, error) {
	sess, err := s.Users.GetSessionByRefreshHash(ctx, security.HashToken(refreshToken))
	if err != nil || sess.RevokedAt != nil || time.Now().After(sess.ExpiresAt) {
		return nil, fmt.Errorf("%w: la sesión expiró, inicia sesión de nuevo", shared.ErrUnauthorized)
	}
	u, err := s.Users.GetUserByID(ctx, sess.TenantID, sess.UserID)
	if err != nil || !u.Active {
		return nil, shared.ErrUnauthorized
	}
	newRefresh := security.RandomToken()
	jti := security.NewID()
	if err := s.Users.UpdateSessionTokens(ctx, sess.ID, security.HashToken(newRefresh), jti); err != nil {
		return nil, err
	}
	access, err := s.JWT.Issue(security.Claims{
		Subject: u.ID, TenantID: u.TenantID, Role: u.Role, Email: u.Email, Name: u.Name, JTI: jti,
	})
	if err != nil {
		return nil, err
	}
	return &SessionTokens{AccessToken: access, RefreshToken: newRefresh, ExpiresAt: sess.ExpiresAt}, nil
}

func (s Service) CreateUser(ctx context.Context, tenantID, name, email, password, role string) (*domauth.User, error) {
	if !domauth.ValidRole(role) {
		return nil, shared.Validation("el rol debe ser admin, contador u operador")
	}
	if !strings.Contains(email, "@") {
		return nil, shared.Validation("el correo no es válido")
	}
	if len(password) < 8 {
		return nil, shared.Validation("la contraseña debe tener al menos 8 caracteres")
	}
	hash, err := s.Hasher.Hash(password)
	if err != nil {
		return nil, err
	}
	u := &domauth.User{
		ID: security.NewID(), TenantID: tenantID, Name: strings.TrimSpace(name),
		Email: strings.ToLower(strings.TrimSpace(email)), PasswordHash: hash, Role: role, Active: true,
	}
	if err := s.Users.CreateUser(ctx, u); err != nil {
		return nil, shared.Conflict("ya existe una cuenta con ese correo")
	}
	return u, nil
}
