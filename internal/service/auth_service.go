package service

import (
	"context"

	"github.com/11DingKing/linguaflow/internal/auth"
	"github.com/11DingKing/linguaflow/internal/domain"
	"github.com/11DingKing/linguaflow/internal/id"
	"github.com/11DingKing/linguaflow/internal/repository"
)

// RegisterInput captures the fields required to create an account.
type RegisterInput struct {
	Email       string
	Password    string
	DisplayName string
	Role        domain.Role
	RequestID   string
}

// Register creates a new account. The email is normalized and checked for
// uniqueness; the password is bcrypt-hashed before storage. The role defaults
// to customer when empty and must be a known role.
func (s *Service) Register(ctx context.Context, in RegisterInput) (*domain.User, error) {
	email := domain.EmailNormalize(in.Email)
	if !domain.ValidEmail(email) {
		return nil, domain.ErrInvalidInput
	}
	if len(in.DisplayName) == 0 {
		return nil, domain.ErrInvalidInput
	}
	role := in.Role
	if role == "" {
		role = domain.RoleCustomer
	}
	if !role.Valid() {
		return nil, domain.ErrInvalidRole
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}

	now := s.Now().UTC()
	user := &domain.User{
		Email:        email,
		PasswordHash: hash,
		DisplayName:  in.DisplayName,
		Role:         role,
		Status:       domain.UserStatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
		Version:      1,
	}

	err = s.store.WithinTx(ctx, func(tx repository.Tx) error {
		if err := tx.Users().Create(ctx, user); err != nil {
			return err
		}
		return s.recordAudit(ctx, tx.Audits(), user.ID, domain.AuditUserRegistered,
			"user", user.ID, "success", in.RequestID)
	})
	if err != nil {
		return nil, err
	}
	return user, nil
}

// Login authenticates a user and issues a revocable session token. On success
// it returns the persisted session and the raw token (which is not stored).
func (s *Service) Login(ctx context.Context, email, password, ip, userAgent, requestID string) (*domain.Session, string, error) {
	user, err := s.store.Users().GetByEmail(ctx, domain.EmailNormalize(email))
	if err != nil {
		// Avoid leaking which emails exist: report a uniform auth failure.
		return nil, "", domain.ErrUnauthenticated
	}
	if !user.Active() {
		return nil, "", domain.ErrUnauthenticated
	}
	if err := auth.VerifyPassword(user.PasswordHash, password); err != nil {
		return nil, "", domain.ErrUnauthenticated
	}

	raw, err := id.Token()
	if err != nil {
		return nil, "", err
	}
	now := s.Now().UTC()
	session := &domain.Session{
		UserID:     user.ID,
		TokenHash:  auth.HashToken(raw),
		ExpiresAt:  now.Add(s.tokenTTL),
		LastSeenAt: now,
		CreatedAt:  now,
		IPAddress:  ip,
		UserAgent:  userAgent,
	}
	if err := s.store.Sessions().Create(ctx, session); err != nil {
		return nil, "", err
	}
	if err := s.store.Audits().Record(ctx, &domain.AuditEvent{
		ActorID:    user.ID,
		Action:     domain.AuditUserLogin,
		ObjectType: "session",
		ObjectID:   session.ID,
		Result:     "success",
		RequestID:  requestID,
		CreatedAt:  now,
	}); err != nil {
		// The session was created but audit logging failed; revoke to avoid a
		// usable session with no audit trail.
		_ = s.store.Sessions().Revoke(ctx, session.ID, now)
		return nil, "", err
	}
	return session, raw, nil
}

// Logout revokes the caller's session so the token can no longer be used.
func (s *Service) Logout(ctx context.Context, actor Actor) error {
	if err := s.store.Sessions().Revoke(ctx, actor.SessionID, s.Now().UTC()); err != nil {
		return err
	}
	return s.recordAudit(ctx, s.store.Audits(), actor.UserID, domain.AuditUserLogout,
		"session", actor.SessionID, "success", actor.RequestID)
}

// Authenticate validates a raw bearer token and returns the user and session it
// resolves to. Expired or revoked sessions are rejected.
func (s *Service) Authenticate(ctx context.Context, rawToken string) (*domain.User, *domain.Session, error) {
	session, err := s.store.Sessions().GetByTokenHash(ctx, auth.HashToken(rawToken))
	if err != nil {
		return nil, nil, domain.ErrUnauthenticated
	}
	now := s.Now().UTC()
	if session.Revoked() {
		return nil, nil, domain.ErrRevoked
	}
	if session.Expired(now) {
		return nil, nil, domain.ErrExpired
	}
	user, err := s.store.Users().GetByID(ctx, session.UserID)
	if err != nil {
		return nil, nil, domain.ErrUnauthenticated
	}
	if !user.Active() {
		return nil, nil, domain.ErrUnauthenticated
	}
	// Refresh the last-seen timestamp opportunistically.
	_ = s.store.Sessions().TouchLastSeen(ctx, session.ID, now)
	return user, session, nil
}
