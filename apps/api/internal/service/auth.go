package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	"github.com/bem-fmikom/bem-fmikom-portal/apps/api/internal/config"
	"github.com/bem-fmikom/bem-fmikom-portal/apps/api/internal/domain"
	"github.com/bem-fmikom/bem-fmikom-portal/apps/api/internal/repository"
	"github.com/bem-fmikom/bem-fmikom-portal/apps/api/internal/security"
	"github.com/go-sql-driver/mysql"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthenticated    = errors.New("unauthenticated")
	ErrValidation         = errors.New("validation error")
	ErrConflict           = errors.New("conflict")
	ErrAccountSuspended   = errors.New("account suspended")
	ErrAccountDisabled    = errors.New("account disabled")
	ErrSessionExpired     = errors.New("session expired")
	ErrSessionAnomaly     = errors.New("session anomaly")
)

type AccountSuspendedError struct {
	Until time.Time
	Level int
}

func (e AccountSuspendedError) Error() string {
	return fmt.Sprintf("account suspended until %s (level %d)", e.Until.UTC().Format(time.RFC3339), e.Level)
}

func (e AccountSuspendedError) Unwrap() error {
	return ErrAccountSuspended
}

type AuthInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResult struct {
	AccessToken  string
	ExpiresIn    int64
	RefreshToken string
	User         domain.User
	SessionExpiresIn int64
}

const (
	maxAdminSessionDuration = time.Hour
	maxFailedLoginAttempts  = 5
	maxSuspendLevel         = 3
	maxIPChangesInWindow    = 2
	ipChangeWindow          = 5 * time.Minute
)

type AuthService struct {
	db         *sql.DB
	users      *repository.Users
	sessions   *repository.Sessions
	activities *repository.ActivityLogs
	tokens     *security.TokenService
	cfg        config.Config
	logger     *slog.Logger
	dummyHash  string
	clock      func() time.Time
}

func NewAuthService(db *sql.DB, cfg config.Config, logger *slog.Logger) (*AuthService, error) {
	dummyHash, err := security.NewDummyPasswordHash(cfg.BcryptCost)
	if err != nil {
		return nil, err
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &AuthService{
		db: db, users: repository.NewUsers(db), sessions: repository.NewSessions(db), activities: repository.NewActivityLogs(db),
		tokens: security.NewTokenService(cfg.JWTSecret, "bem-fmikom-api", cfg.AccessTokenTTL), cfg: cfg, logger: logger,
		dummyHash: dummyHash, clock: time.Now,
	}, nil
}

func (service *AuthService) Login(ctx context.Context, input AuthInput, ipAddress, userAgent string) (AuthResult, error) {
	email, err := NormalizeEmail(input.Email)
	if err != nil || input.Password == "" {
		return AuthResult{}, fmt.Errorf("%w: email and password are required and email must be valid", ErrValidation)
	}
	now := service.clock().UTC()
	user, findErr := service.users.FindByEmail(ctx, email)
	if findErr != nil && !errors.Is(findErr, repository.ErrNotFound) {
		return AuthResult{}, findErr
	}
	if findErr == nil {
		if user.Status == domain.StatusInactive {
			service.logger.Warn("auth_login_disabled", slog.Int64("user_id", user.ID), slog.String("source_ip", ipAddress))
			return AuthResult{}, ErrAccountDisabled
		}
		if user.SuspendedUntil != nil && user.SuspendedUntil.After(now) {
			service.logger.Warn("auth_login_suspended", slog.Int64("user_id", user.ID), slog.Int("suspend_level", user.SuspendLevel), slog.String("source_ip", ipAddress))
			return AuthResult{}, AccountSuspendedError{Until: *user.SuspendedUntil, Level: user.SuspendLevel}
		}
	}
	passwordHash := service.dummyHash
	if findErr == nil {
		passwordHash = user.PasswordHash
	}
	passwordOK := security.VerifyPassword(passwordHash, input.Password)
	if findErr != nil {
		service.logger.Warn("auth_login_denied", slog.String("source_ip", ipAddress))
		return AuthResult{}, ErrInvalidCredentials
	}
	if !passwordOK {
		service.logger.Warn("auth_login_denied", slog.Int64("user_id", user.ID), slog.String("source_ip", ipAddress))
		return AuthResult{}, service.recordFailedLoginAttempt(ctx, user.ID, now, ipAddress, userAgent)
	}
	if !HasValidAuthorizationState(user) {
		service.logger.Warn("auth_login_denied", slog.Int64("user_id", user.ID), slog.String("source_ip", ipAddress))
		return AuthResult{}, ErrInvalidCredentials
	}

	refreshToken, err := security.NewRefreshToken()
	if err != nil {
		return AuthResult{}, err
	}
	familyID, err := security.NewSessionFamilyID()
	if err != nil {
		return AuthResult{}, err
	}
	sessionTTL := min(service.cfg.RefreshTokenTTL, maxAdminSessionDuration)
	sessionDeadline := now.Add(sessionTTL)
	accessToken, expiresAt, err := service.tokens.IssueAccessUntilWithSession(user.ID, familyID, now, sessionDeadline)
	if err != nil {
		return AuthResult{}, err
	}
	tx, err := service.db.BeginTx(ctx, nil)
	if err != nil {
		return AuthResult{}, fmt.Errorf("begin login transaction")
	}
	defer func() { _ = tx.Rollback() }()
	currentUser, err := service.users.FindByIDTx(ctx, tx, user.ID)
	if err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}
	if currentUser.Status == domain.StatusInactive {
		return AuthResult{}, ErrAccountDisabled
	}
	if currentUser.SuspendedUntil != nil && currentUser.SuspendedUntil.After(now) {
		return AuthResult{}, AccountSuspendedError{Until: *currentUser.SuspendedUntil, Level: currentUser.SuspendLevel}
	}
	if !HasValidAuthorizationState(currentUser) {
		return AuthResult{}, ErrInvalidCredentials
	}
	if err := service.users.SetLastLogin(ctx, tx, currentUser.ID, now); err != nil {
		return AuthResult{}, err
	}
	if err := service.sessions.Create(ctx, tx, repository.RefreshSession{UserID: currentUser.ID, FamilyID: familyID, ExpiresAt: sessionDeadline}, security.HashRefreshToken(refreshToken), ipAddress, userAgent); err != nil {
		return AuthResult{}, err
	}
	actorID := currentUser.ID
	if err := service.activities.Write(ctx, tx, repository.ActivityEvent{ActorUserID: &actorID, Action: "LOGIN", EntityType: "AUTH_SESSION", IPAddress: ipAddress, UserAgent: userAgent}); err != nil {
		return AuthResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return AuthResult{}, fmt.Errorf("commit login transaction")
	}
	currentUser.LastLoginAt = &now
	currentUser.Permissions = PermissionsForRole(currentUser.Role)
	return AuthResult{AccessToken: accessToken, ExpiresIn: int64(expiresAt.Sub(now).Seconds()), RefreshToken: refreshToken, User: currentUser, SessionExpiresIn: int64(sessionTTL.Seconds())}, nil
}

func (service *AuthService) recordFailedLoginAttempt(ctx context.Context, userID int64, now time.Time, ipAddress, userAgent string) error {
	tx, err := service.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin failed login transaction")
	}
	defer func() { _ = tx.Rollback() }()

	lockedUser, err := service.users.FindByIDTx(ctx, tx, userID)
	if err != nil {
		return ErrInvalidCredentials
	}
	if lockedUser.Status == domain.StatusInactive {
		return ErrAccountDisabled
	}
	if lockedUser.SuspendedUntil != nil && lockedUser.SuspendedUntil.After(now) {
		return AccountSuspendedError{Until: *lockedUser.SuspendedUntil, Level: lockedUser.SuspendLevel}
	}

	failedAttempts := lockedUser.FailedLoginAttempts + 1
	if failedAttempts >= maxFailedLoginAttempts {
		nextLevel := lockedUser.SuspendLevel + 1
		actorID := lockedUser.ID
		if nextLevel > maxSuspendLevel {
			if err := service.users.AutoDisableAccount(ctx, tx, lockedUser.ID, "AUTO_DISABLED_REPEATED_ANOMALY", now); err != nil {
				return err
			}
			if err := service.sessions.RevokeAllUserSessions(ctx, tx, lockedUser.ID, now, "ACCOUNT_AUTO_DISABLED"); err != nil {
				return err
			}
			if err := service.activities.Write(ctx, tx, repository.ActivityEvent{ActorUserID: &actorID, Action: "ACCOUNT_AUTO_DISABLED", EntityType: "USER", IPAddress: ipAddress, UserAgent: userAgent}); err != nil {
				return err
			}
			if err := tx.Commit(); err != nil {
				return fmt.Errorf("commit account auto disable")
			}
			service.logger.Error("auth_account_auto_disabled", slog.Int64("user_id", lockedUser.ID), slog.Int("suspend_level", nextLevel), slog.String("source_ip", ipAddress))
			return ErrAccountDisabled
		}
		until := now.Add(security.SuspendDurationForLevel(nextLevel))
		if err := service.users.RecordFailedLogin(ctx, tx, lockedUser.ID, 0, nextLevel, &until, &now); err != nil {
			return err
		}
		if err := service.activities.Write(ctx, tx, repository.ActivityEvent{ActorUserID: &actorID, Action: "ACCOUNT_SUSPENDED", EntityType: "USER", IPAddress: ipAddress, UserAgent: userAgent}); err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit account suspension")
		}
		service.logger.Warn("auth_account_suspended", slog.Int64("user_id", lockedUser.ID), slog.Int("suspend_level", nextLevel), slog.String("source_ip", ipAddress))
		return AccountSuspendedError{Until: until, Level: nextLevel}
	}

	if err := service.users.RecordFailedLogin(ctx, tx, lockedUser.ID, failedAttempts, lockedUser.SuspendLevel, lockedUser.SuspendedUntil, lockedUser.LastAnomalyAt); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit failed login attempt")
	}
	return ErrInvalidCredentials
}

func (service *AuthService) Refresh(ctx context.Context, refreshToken, ipAddress, userAgent string) (AuthResult, error) {
	if !security.ValidateRefreshToken(refreshToken) {
		return AuthResult{}, ErrUnauthenticated
	}
	now := service.clock().UTC()
	newRawToken, err := security.NewRefreshToken()
	if err != nil {
		return AuthResult{}, err
	}
	tx, err := service.db.BeginTx(ctx, nil)
	if err != nil {
		return AuthResult{}, fmt.Errorf("begin refresh transaction")
	}
	defer func() { _ = tx.Rollback() }()

	oldSession, err := service.sessions.FindByHashForUpdate(ctx, tx, security.HashRefreshToken(refreshToken))
	if errors.Is(err, repository.ErrNotFound) {
		service.logger.Warn("auth_refresh_rejected", slog.String("reason", "unknown_token"), slog.String("source_ip", ipAddress))
		return AuthResult{}, ErrUnauthenticated
	}
	if err != nil {
		return AuthResult{}, err
	}
	if oldSession.RevokedAt.Valid {
		if err := service.sessions.RevokeFamily(ctx, tx, oldSession.FamilyID, now); err != nil {
			return AuthResult{}, err
		}
		if err := tx.Commit(); err != nil {
			return AuthResult{}, fmt.Errorf("commit refresh reuse response")
		}
		service.logger.Error("auth_refresh_token_reuse", slog.Int64("user_id", oldSession.UserID), slog.String("source_ip", ipAddress))
		return AuthResult{}, ErrUnauthenticated
	}
	startedAt, err := service.sessions.FamilyStartedAt(ctx, tx, oldSession.FamilyID)
	if err != nil {
		return AuthResult{}, err
	}
	sessionDeadline := startedAt.Add(maxAdminSessionDuration)
	if oldSession.ExpiresAt.Before(sessionDeadline) {
		sessionDeadline = oldSession.ExpiresAt
	}
	if !sessionDeadline.After(now) {
		if err := service.sessions.RevokeFamilyWithReason(ctx, tx, oldSession.FamilyID, now, "SESSION_EXPIRED"); err != nil {
			return AuthResult{}, err
		}
		if err := tx.Commit(); err != nil {
			return AuthResult{}, fmt.Errorf("commit expired refresh response")
		}
		service.logger.Warn("auth_refresh_rejected", slog.String("reason", "expired"), slog.Int64("user_id", oldSession.UserID), slog.String("source_ip", ipAddress))
		return AuthResult{}, ErrSessionExpired
	}
	if (userAgent != "" && oldSession.UserAgentHash != "" && security.HashUserAgent(userAgent) != oldSession.UserAgentHash) ||
		(ipAddress != "" && oldSession.IPAddress != "" && !security.SameIPSubnet24(oldSession.IPAddress, ipAddress)) {
		if err := service.sessions.RevokeFamilyWithReason(ctx, tx, oldSession.FamilyID, now, "SESSION_ANOMALY_REFRESH"); err != nil {
			return AuthResult{}, err
		}
		actorID := oldSession.UserID
		if err := service.activities.Write(ctx, tx, repository.ActivityEvent{ActorUserID: &actorID, Action: "AUTO_LOGOUT_ANOMALY", EntityType: "AUTH_SESSION", IPAddress: ipAddress, UserAgent: userAgent}); err != nil {
			return AuthResult{}, err
		}
		if err := tx.Commit(); err != nil {
			return AuthResult{}, fmt.Errorf("commit anomaly refresh response")
		}
		service.logger.Warn("auth_refresh_anomaly", slog.Int64("user_id", oldSession.UserID), slog.String("source_ip", ipAddress))
		return AuthResult{}, ErrSessionAnomaly
	}
	user, err := service.users.FindByIDTx(ctx, tx, oldSession.UserID)
	if err != nil || !HasValidAuthorizationState(user) {
		if revokeErr := service.sessions.RevokeFamily(ctx, tx, oldSession.FamilyID, now); revokeErr != nil {
			return AuthResult{}, revokeErr
		}
		if err := tx.Commit(); err != nil {
			return AuthResult{}, fmt.Errorf("commit inactive refresh response")
		}
		service.logger.Warn("auth_refresh_rejected", slog.String("reason", "inactive_or_invalid_account"), slog.Int64("user_id", oldSession.UserID), slog.String("source_ip", ipAddress))
		if err == nil && user.Status == domain.StatusInactive {
			return AuthResult{}, ErrAccountDisabled
		}
		return AuthResult{}, ErrUnauthenticated
	}
	if err := service.sessions.Revoke(ctx, tx, oldSession.ID, now); err != nil {
		return AuthResult{}, err
	}
	rotatedFrom := sql.NullInt64{Int64: oldSession.ID, Valid: true}
	if err := service.sessions.Create(ctx, tx, repository.RefreshSession{UserID: user.ID, FamilyID: oldSession.FamilyID, ExpiresAt: sessionDeadline, RotatedFrom: rotatedFrom}, security.HashRefreshToken(newRawToken), ipAddress, userAgent); err != nil {
		return AuthResult{}, err
	}
	accessToken, expiresAt, err := service.tokens.IssueAccessUntilWithSession(user.ID, oldSession.FamilyID, now, sessionDeadline)
	if err != nil {
		return AuthResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return AuthResult{}, fmt.Errorf("commit refresh rotation")
	}
	user.Permissions = PermissionsForRole(user.Role)
	return AuthResult{AccessToken: accessToken, ExpiresIn: int64(expiresAt.Sub(now).Seconds()), RefreshToken: newRawToken, User: user, SessionExpiresIn: int64(sessionDeadline.Sub(now).Seconds())}, nil
}

func (service *AuthService) Logout(ctx context.Context, refreshToken string, authenticatedUserID *int64, ipAddress, userAgent string) error {
	tx, err := service.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin logout transaction")
	}
	defer func() { _ = tx.Rollback() }()
	actorID := int64(0)
	if refreshToken != "" {
		actorID, err = service.sessions.RevokeHash(ctx, tx, security.HashRefreshToken(refreshToken), service.clock().UTC())
		if err != nil {
			return err
		}
	}
	if actorID == 0 && authenticatedUserID != nil {
		actorID = *authenticatedUserID
	}
	if actorID > 0 {
		if err := service.activities.Write(ctx, tx, repository.ActivityEvent{ActorUserID: &actorID, Action: "LOGOUT", EntityType: "AUTH_SESSION", IPAddress: ipAddress, UserAgent: userAgent}); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit logout transaction")
	}
	return nil
}

func (service *AuthService) CurrentUser(ctx context.Context, rawToken string) (domain.User, error) {
	return service.CurrentUserWithRequest(ctx, rawToken, "", "")
}

func (service *AuthService) CurrentUserWithRequest(ctx context.Context, rawToken, ipAddress, userAgent string) (domain.User, error) {
	now := service.clock().UTC()
	userID, claims, err := service.tokens.ParseAccessClaims(rawToken, now)
	if err != nil {
		return domain.User{}, ErrUnauthenticated
	}
	user, err := service.users.FindByID(ctx, userID)
	if err != nil {
		return domain.User{}, ErrUnauthenticated
	}
	if user.Status == domain.StatusInactive {
		return domain.User{}, ErrAccountDisabled
	}
	if !HasValidAuthorizationState(user) {
		return domain.User{}, ErrUnauthenticated
	}
	if user.SuspendedUntil != nil && user.SuspendedUntil.After(now) {
		return domain.User{}, AccountSuspendedError{Until: *user.SuspendedUntil, Level: user.SuspendLevel}
	}
	if claims.SessionFamilyID != "" {
		session, familyStartedAt, err := service.sessions.FindLatestByFamilyID(ctx, claims.SessionFamilyID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return domain.User{}, ErrSessionExpired
			}
			return domain.User{}, err
		}
		if session.RevokedAt.Valid {
			return domain.User{}, ErrSessionExpired
		}
		if now.Sub(familyStartedAt) > maxAdminSessionDuration {
			service.revokeFamilyAndLog(ctx, claims.SessionFamilyID, user.ID, now, "SESSION_EXPIRED", "", ipAddress, userAgent)
			return domain.User{}, ErrSessionExpired
		}
		if userAgent != "" && session.UserAgentHash != "" && security.HashUserAgent(userAgent) != session.UserAgentHash {
			service.revokeFamilyAndLog(ctx, claims.SessionFamilyID, user.ID, now, "SESSION_ANOMALY_UA", "AUTO_LOGOUT_ANOMALY", ipAddress, userAgent)
			return domain.User{}, ErrSessionAnomaly
		}
		if ipAddress != "" && session.IPAddress != "" && ipAddress != session.LastIPAddress {
			if !security.SameIPSubnet24(session.IPAddress, ipAddress) {
				service.revokeFamilyAndLog(ctx, claims.SessionFamilyID, user.ID, now, "SESSION_ANOMALY_IP", "AUTO_LOGOUT_ANOMALY", ipAddress, userAgent)
				return domain.User{}, ErrSessionAnomaly
			}
			changeCount := 1
			if session.LastIPChangeAt.Valid && now.Sub(session.LastIPChangeAt.Time.UTC()) <= ipChangeWindow {
				changeCount = session.IPChangeCount + 1
			}
			if changeCount > maxIPChangesInWindow {
				service.revokeFamilyAndLog(ctx, claims.SessionFamilyID, user.ID, now, "SESSION_ANOMALY_IP_FLAP", "AUTO_LOGOUT_ANOMALY", ipAddress, userAgent)
				return domain.User{}, ErrSessionAnomaly
			}
			if err := service.sessions.UpdateSessionNetwork(ctx, session.ID, ipAddress, changeCount, now); err != nil {
				return domain.User{}, err
			}
		}
	}
	user.Permissions = PermissionsForRole(user.Role)
	return user, nil
}

func (service *AuthService) revokeFamilyAndLog(ctx context.Context, familyID string, userID int64, now time.Time, reason, action, ipAddress, userAgent string) {
	tx, err := service.db.BeginTx(ctx, nil)
	if err != nil {
		service.logger.Warn("auth_revoke_tx_failed", slog.Int64("user_id", userID), slog.String("reason", reason))
		return
	}
	defer func() { _ = tx.Rollback() }()
	if err := service.sessions.RevokeFamilyWithReason(ctx, tx, familyID, now, reason); err != nil {
		return
	}
	if action != "" {
		actorID := userID
		if err := service.activities.Write(ctx, tx, repository.ActivityEvent{ActorUserID: &actorID, Action: action, EntityType: "AUTH_SESSION", IPAddress: ipAddress, UserAgent: userAgent}); err != nil {
			return
		}
	}
	if err := tx.Commit(); err == nil {
		service.logger.Warn("auth_session_revoked", slog.Int64("user_id", userID), slog.String("reason", reason), slog.String("source_ip", ipAddress))
	}
}

func (service *AuthService) CreateSuperAdmin(ctx context.Context, name, email, password string) (int64, error) {
	return CreateSuperAdmin(ctx, service.db, service.cfg.BcryptCost, name, email, password)
}

func CreateSuperAdmin(ctx context.Context, db *sql.DB, bcryptCost int, name, email, password string) (int64, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 160 {
		return 0, fmt.Errorf("name must contain 1 to 160 characters")
	}
	normalizedEmail, err := NormalizeEmail(email)
	if err != nil {
		return 0, err
	}
	hash, err := security.HashPassword(password, bcryptCost)
	if err != nil {
		return 0, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin admin creation transaction")
	}
	defer func() { _ = tx.Rollback() }()
	id, err := repository.NewUsers(db).Create(ctx, tx, domain.User{Name: name, Email: normalizedEmail, PasswordHash: hash, Role: domain.RoleSuperAdmin, Status: domain.StatusActive})
	if err != nil {
		var mysqlError *mysql.MySQLError
		if errors.As(err, &mysqlError) && mysqlError.Number == 1062 {
			return 0, ErrConflict
		}
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit admin creation transaction")
	}
	return id, nil
}

func NormalizeEmail(value string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if normalized == "" || len(normalized) > 254 {
		return "", fmt.Errorf("email is required and must be valid")
	}
	parsed, err := mail.ParseAddress(normalized)
	if err != nil || parsed.Address != normalized || !strings.Contains(normalized, "@") {
		return "", fmt.Errorf("email is required and must be valid")
	}
	return normalized, nil
}
