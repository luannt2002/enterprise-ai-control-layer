package pgstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/luannt2002/enterprise-ai-control-layer/core/auth"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

const DefaultTablePrefix = "eais_"

func (s *Store) TablePrefix() string {
	if s != nil && s.tablePrefix != "" {
		return s.tablePrefix
	}
	if p := strings.TrimSpace(os.Getenv("EAIS_TABLE_PREFIX")); p != "" && validTablePrefix(p) {
		return p
	}
	return DefaultTablePrefix
}

func (s *Store) SetTablePrefix(prefix string) error {
	if !validTablePrefix(prefix) {
		return contracts.Errorf(contracts.FaultInput, fmt.Sprintf("table prefix không hợp lệ %q: chỉ chấp nhận [a-z0-9_]", prefix))
	}
	s.tablePrefix = prefix
	return nil
}

func validTablePrefix(p string) bool {
	if p == "" {
		return false
	}
	for i := 0; i < len(p); i++ {
		c := p[i]
		isLower := c >= 'a' && c <= 'z'
		isDigit := c >= '0' && c <= '9'
		if !isLower && !isDigit && c != '_' {
			return false
		}
	}
	return true
}

func (s *Store) authUsersTable() string    { return s.TablePrefix() + "auth_users" }
func (s *Store) authSessionsTable() string { return s.TablePrefix() + "auth_sessions" }

// Compile-time assertions: pgstore.Store cài đặt trực tiếp cả IdentityDirectory lẫn SessionStore chuẩn Production.
var (
	_ auth.IdentityDirectory = (*Store)(nil)
	_ auth.SessionStore      = (*Store)(nil)
)

// UpsertUser tạo mới hoặc cập nhật tài khoản doanh nghiệp vào bảng auth_users (1 User → 1 Tenant + 1 Workspace).
func (s *Store) UpsertUser(ctx context.Context, entry auth.DirectoryEntry) error {
	if err := entry.Principal.Validate(); err != nil {
		return err
	}
	ws := entry.Principal.WorkspaceID
	if ws == "" {
		ws = contracts.DefaultWorkspaceID
	}
	email := strings.ToLower(strings.TrimSpace(entry.Profile.Email))
	if email == "" {
		return contracts.Errorf(contracts.FaultInput, "auth_users: thiếu email")
	}
	rolesJSON, err := json.Marshal(entry.Principal.Roles)
	if err != nil {
		return contracts.Label(contracts.FaultCode, err)
	}
	permsJSON, err := json.Marshal(entry.Principal.Permissions)
	if err != nil {
		return contracts.Label(contracts.FaultCode, err)
	}
	attrsJSON, err := json.Marshal(entry.Principal.Attributes)
	if err != nil {
		return contracts.Label(contracts.FaultCode, err)
	}

	_, err = s.pool.Exec(ctx, fmt.Sprintf(`
		INSERT INTO %s (
			tenant_id, user_id, workspace_id, email, display_name, department, avatar_url,
			password_hash, kind, roles, permissions, attributes
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (tenant_id, user_id) DO UPDATE SET
			workspace_id  = EXCLUDED.workspace_id,
			email         = EXCLUDED.email,
			display_name  = EXCLUDED.display_name,
			department    = EXCLUDED.department,
			avatar_url    = EXCLUDED.avatar_url,
			password_hash = EXCLUDED.password_hash,
			kind          = EXCLUDED.kind,
			roles         = EXCLUDED.roles,
			permissions   = EXCLUDED.permissions,
			attributes    = EXCLUDED.attributes
	`, s.authUsersTable()),
		string(entry.Principal.TenantID),
		entry.Principal.ID,
		string(ws),
		email,
		entry.Profile.DisplayName,
		entry.Profile.Department,
		entry.Profile.AvatarURL,
		entry.PasswordHash,
		string(entry.Principal.Kind),
		rolesJSON,
		permsJSON,
		attrsJSON,
	)
	if err != nil {
		return classifyPGError(err)
	}
	return nil
}

// FindByEmail tra tài khoản trong PostgreSQL (auth_users) theo email doanh nghiệp.
func (s *Store) FindByEmail(ctx context.Context, email string) (auth.DirectoryEntry, bool, error) {
	needle := strings.ToLower(strings.TrimSpace(email))
	if needle == "" {
		return auth.DirectoryEntry{}, false, nil
	}
	return s.scanUserRow(s.pool.QueryRow(ctx, fmt.Sprintf(`
		SELECT tenant_id, user_id, workspace_id, email, display_name, department, avatar_url,
		       password_hash, kind, roles, permissions, attributes
		FROM %s
		WHERE lower(email) = $1
	`, s.authUsersTable()), needle))
}

// FindByTenantAndUser tra hồ sơ người dùng trong PostgreSQL theo cặp (tenant_id, user_id).
func (s *Store) FindByTenantAndUser(ctx context.Context, tenantID contracts.TenantID, userID string) (auth.DirectoryEntry, bool, error) {
	return s.scanUserRow(s.pool.QueryRow(ctx, fmt.Sprintf(`
		SELECT tenant_id, user_id, workspace_id, email, display_name, department, avatar_url,
		       password_hash, kind, roles, permissions, attributes
		FROM %s
		WHERE tenant_id = $1 AND user_id = $2
	`, s.authUsersTable()), string(tenantID), userID))
}

func (s *Store) scanUserRow(row pgx.Row) (auth.DirectoryEntry, bool, error) {
	var (
		tenantID, userID, wsID, email, displayName, dept, avatar, pwHash, kind string
		rolesRaw, permsRaw, attrsRaw                                           []byte
	)
	err := row.Scan(
		&tenantID, &userID, &wsID, &email, &displayName, &dept, &avatar,
		&pwHash, &kind, &rolesRaw, &permsRaw, &attrsRaw,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.DirectoryEntry{}, false, nil
	}
	if err != nil {
		return auth.DirectoryEntry{}, false, classifyPGError(err)
	}

	var roles, perms []string
	var attrs map[string]string
	if len(rolesRaw) > 0 {
		if err := json.Unmarshal(rolesRaw, &roles); err != nil {
			return auth.DirectoryEntry{}, false, contracts.Label(contracts.FaultData, err)
		}
	}
	if len(permsRaw) > 0 {
		if err := json.Unmarshal(permsRaw, &perms); err != nil {
			return auth.DirectoryEntry{}, false, contracts.Label(contracts.FaultData, err)
		}
	}
	if len(attrsRaw) > 0 {
		if err := json.Unmarshal(attrsRaw, &attrs); err != nil {
			return auth.DirectoryEntry{}, false, contracts.Label(contracts.FaultData, err)
		}
	}

	return auth.DirectoryEntry{
		Profile: auth.UserProfile{
			UserID:      userID,
			TenantID:    contracts.TenantID(tenantID),
			WorkspaceID: contracts.WorkspaceID(wsID),
			DisplayName: displayName,
			Email:       email,
			Department:  dept,
			AvatarURL:   avatar,
		},
		PasswordHash: pwHash,
		Principal: contracts.Principal{
			ID:          userID,
			TenantID:    contracts.TenantID(tenantID),
			WorkspaceID: contracts.WorkspaceID(wsID),
			Kind:        contracts.PrincipalKind(kind),
			Roles:       roles,
			Permissions: perms,
			Attributes:  attrs,
		},
	}, true, nil
}

// Save lưu phiên đăng nhập / phiên ủy quyền AI Agent vào PostgreSQL (auth_sessions).
func (s *Store) Save(ctx context.Context, sess auth.Session) error {
	if strings.TrimSpace(sess.ID) == "" {
		return contracts.Errorf(contracts.FaultInput, "auth_sessions: thiếu session_id")
	}
	if err := sess.Principal.Validate(); err != nil {
		return err
	}
	prJSON, err := json.Marshal(sess.Principal)
	if err != nil {
		return contracts.Label(contracts.FaultCode, err)
	}
	_, err = s.pool.Exec(ctx, fmt.Sprintf(`
		INSERT INTO %s (session_id, tenant_id, user_id, principal, issued_at, expires_at, revoked)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, s.authSessionsTable()),
		sess.ID,
		string(sess.Principal.TenantID),
		sess.Principal.ID,
		prJSON,
		sess.IssuedAt.UTC(),
		sess.ExpiresAt.UTC(),
		sess.Revoked,
	)
	if err != nil {
		return classifyPGError(err)
	}
	return nil
}

// Get tra cứu phiên còn hiệu lực và chưa bị thu hồi từ PostgreSQL.
func (s *Store) Get(ctx context.Context, sessionID string) (auth.Session, error) {
	if strings.TrimSpace(sessionID) == "" {
		return auth.Session{}, fmt.Errorf("%w: thiếu session_id", auth.ErrUnauthenticated)
	}
	var (
		prRaw    []byte
		issuedAt time.Time
		expAt    time.Time
		revoked  bool
	)
	err := s.pool.QueryRow(ctx, fmt.Sprintf(`
		SELECT principal, issued_at, expires_at, revoked
		FROM %s
		WHERE session_id = $1
	`, s.authSessionsTable()), sessionID).Scan(&prRaw, &issuedAt, &expAt, &revoked)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.Session{}, fmt.Errorf("%w: phiên không tồn tại", auth.ErrUnauthenticated)
	}
	if err != nil {
		return auth.Session{}, classifyPGError(err)
	}
	var pr contracts.Principal
	if err := json.Unmarshal(prRaw, &pr); err != nil {
		return auth.Session{}, contracts.Label(contracts.FaultData, err)
	}
	sess := auth.Session{
		ID:        sessionID,
		Principal: pr,
		IssuedAt:  issuedAt,
		ExpiresAt: expAt,
		Revoked:   revoked,
	}
	if sess.Revoked {
		return auth.Session{}, fmt.Errorf("%w: phiên đã bị thu hồi", auth.ErrUnauthenticated)
	}
	if !sess.IsActive(time.Now()) {
		return auth.Session{}, fmt.Errorf("%w: phiên đã hết hạn", auth.ErrUnauthenticated)
	}
	return sess, nil
}

// Revoke đánh dấu thu hồi phiên tức thì trong PostgreSQL.
func (s *Store) Revoke(ctx context.Context, sessionID string) error {
	if strings.TrimSpace(sessionID) == "" {
		return nil
	}
	_, err := s.pool.Exec(ctx, fmt.Sprintf(`UPDATE %s SET revoked = true WHERE session_id = $1`, s.authSessionsTable()), sessionID)
	if err != nil {
		return classifyPGError(err)
	}
	return nil
}
