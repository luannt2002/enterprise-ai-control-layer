package auth

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

const (
	defaultSessionTTL    = 8 * time.Hour
	defaultDelegationTTL = 1 * time.Hour
	maxDelegationTTL     = defaultSessionTTL
)

var dummyBcryptHash = sync.OnceValue(func() string {
	h, _ := HashPassword("eais-timing-guard-placeholder")
	return h
})

type UserProfile struct {
	UserID      string                `json:"user_id"`
	TenantID    contracts.TenantID    `json:"tenant_id"`
	WorkspaceID contracts.WorkspaceID `json:"workspace_id"`
	DisplayName string                `json:"display_name"`
	Email       string                `json:"email"`
	Department  string                `json:"department,omitempty"`
	AvatarURL   string                `json:"avatar_url,omitempty"`
}

type DirectoryEntry struct {
	Profile      UserProfile
	PasswordHash string
	Principal    contracts.Principal
}

type IdentityDirectory interface {
	FindByEmail(ctx context.Context, email string) (DirectoryEntry, bool, error)
	FindByTenantAndUser(ctx context.Context, tenantID contracts.TenantID, userID string) (DirectoryEntry, bool, error)
}

type tenantUserKey struct {
	tenantID contracts.TenantID
	userID   string
}

type MemoryIdentityDirectory struct {
	byEmail      map[string]DirectoryEntry
	byTenantUser map[tenantUserKey]DirectoryEntry
}

func NewMemoryIdentityDirectory(entries []DirectoryEntry) *MemoryIdentityDirectory {
	byEmail := make(map[string]DirectoryEntry, len(entries))
	byTenantUser := make(map[tenantUserKey]DirectoryEntry, len(entries))
	for _, e := range entries {
		e.Principal = e.Principal.Clone()
		if email := strings.ToLower(strings.TrimSpace(e.Profile.Email)); email != "" {
			if _, exists := byEmail[email]; !exists {
				byEmail[email] = e
			}
		}
		key := tenantUserKey{tenantID: e.Principal.TenantID, userID: e.Principal.ID}
		if _, exists := byTenantUser[key]; !exists {
			byTenantUser[key] = e
		}
	}
	return &MemoryIdentityDirectory{byEmail: byEmail, byTenantUser: byTenantUser}
}

func (d *MemoryIdentityDirectory) FindByEmail(_ context.Context, email string) (DirectoryEntry, bool, error) {
	needle := strings.ToLower(strings.TrimSpace(email))
	if needle == "" {
		return DirectoryEntry{}, false, nil
	}
	entry, ok := d.byEmail[needle]
	if !ok {
		return DirectoryEntry{}, false, nil
	}
	entry.Principal = entry.Principal.Clone()
	return entry, true, nil
}

func (d *MemoryIdentityDirectory) FindByTenantAndUser(_ context.Context, tenantID contracts.TenantID, userID string) (DirectoryEntry, bool, error) {
	entry, ok := d.byTenantUser[tenantUserKey{tenantID: tenantID, userID: userID}]
	if !ok {
		return DirectoryEntry{}, false, nil
	}
	entry.Principal = entry.Principal.Clone()
	return entry, true, nil
}

type SSOLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type SSOLoginResponse struct {
	AccessToken string              `json:"access_token"`
	TokenType   string              `json:"token_type"`
	ExpiresAt   time.Time           `json:"expires_at"`
	Profile     UserProfile         `json:"profile"`
	Principal   contracts.Principal `json:"principal"`
}

type DelegateRequest struct {
	AgentID    string   `json:"agent_id"`
	Scopes     []string `json:"scopes"`
	TTLSeconds int      `json:"ttl_seconds,omitempty"`
}

type DelegateResponse struct {
	AccessToken   string                  `json:"access_token"`
	TokenType     string                  `json:"token_type"`
	ExpiresAt     time.Time               `json:"expires_at"`
	Principal     contracts.Principal     `json:"principal"`
	ExecutionMode contracts.ExecutionMode `json:"execution_mode"`
	AuditIdentity string                  `json:"audit_identity"`
}

type SSOProvider interface {
	Login(ctx context.Context, req SSOLoginRequest) (SSOLoginResponse, error)
	DelegateToAgent(ctx context.Context, subject contracts.Principal, req DelegateRequest) (DelegateResponse, error)
	Logout(ctx context.Context, token string) error
	UserInfo(ctx context.Context, pr contracts.Principal) (UserProfile, error)
}

type DirectorySSOProvider struct {
	signer      TokenCodec
	sessions    SessionStore
	directory   IdentityDirectory
	sessionTTL  time.Duration
	delegateTTL time.Duration
	now         func() time.Time
}

func NewDirectorySSOProvider(signer TokenCodec, sessions SessionStore, directory IdentityDirectory, now func() time.Time) (*DirectorySSOProvider, error) {
	if signer == nil {
		return nil, fmt.Errorf("sso provider: thiếu jwt signer")
	}
	if sessions == nil {
		return nil, fmt.Errorf("sso provider: thiếu session store")
	}
	if directory == nil {
		return nil, fmt.Errorf("sso provider: thiếu identity directory")
	}
	if now == nil {
		now = time.Now
	}
	return &DirectorySSOProvider{
		signer:      signer,
		sessions:    sessions,
		directory:   directory,
		sessionTTL:  defaultSessionTTL,
		delegateTTL: defaultDelegationTTL,
		now:         now,
	}, nil
}

func (p *DirectorySSOProvider) Login(ctx context.Context, req SSOLoginRequest) (SSOLoginResponse, error) {
	email := strings.TrimSpace(req.Email)
	if email == "" || req.Password == "" {
		return SSOLoginResponse{}, contracts.Errorf(contracts.FaultInput, "cần email và password khi đăng nhập")
	}
	entry, ok, err := p.directory.FindByEmail(ctx, email)
	if err != nil {
		return SSOLoginResponse{}, contracts.Label(contracts.FaultCode, err)
	}
	if !ok {
		VerifyPassword(req.Password, dummyBcryptHash())
		return SSOLoginResponse{}, fmt.Errorf("%w: thông tin đăng nhập không hợp lệ", ErrUnauthenticated)
	}
	if !VerifyPassword(req.Password, entry.PasswordHash) {
		return SSOLoginResponse{}, fmt.Errorf("%w: thông tin đăng nhập không hợp lệ", ErrUnauthenticated)
	}

	pr := entry.Principal.Clone()
	if pr.WorkspaceID == "" {
		pr.WorkspaceID = contracts.DefaultWorkspaceID
	}

	token, expiresAt, err := p.issueSessionToken(ctx, pr, p.sessionTTL)
	if err != nil {
		return SSOLoginResponse{}, err
	}

	profile := entry.Profile
	profile.WorkspaceID = pr.WorkspaceID
	return SSOLoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresAt:   expiresAt,
		Profile:     profile,
		Principal:   pr,
	}, nil
}

func (p *DirectorySSOProvider) DelegateToAgent(ctx context.Context, subject contracts.Principal, req DelegateRequest) (DelegateResponse, error) {
	agentID, err := validateDelegation(subject, req)
	if err != nil {
		return DelegateResponse{}, err
	}
	ttl := p.delegateTTL
	if req.TTLSeconds > 0 {
		ttl = min(time.Duration(req.TTLSeconds)*time.Second, maxDelegationTTL)
	}

	delegated := subject.Clone()
	delegated.ActedBy = &contracts.Actor{
		ID:           agentID,
		Kind:         contracts.PrincipalAgent,
		DelegationID: uuid.NewString(),
		Scopes:       slices.Clone(req.Scopes),
	}

	token, expiresAt, err := p.issueSessionToken(ctx, delegated, ttl)
	if err != nil {
		return DelegateResponse{}, err
	}

	return DelegateResponse{
		AccessToken:   token,
		TokenType:     "Bearer",
		ExpiresAt:     expiresAt,
		Principal:     delegated,
		ExecutionMode: delegated.ExecutionMode(),
		AuditIdentity: delegated.AuditIdentity(),
	}, nil
}

func validateDelegation(subject contracts.Principal, req DelegateRequest) (string, error) {
	if err := subject.Validate(); err != nil {
		return "", err
	}
	if subject.ExecutionMode() != contracts.ModeHumanDirect {
		return "", contracts.Errorf(contracts.FaultPolicy, "chỉ nhân viên thao tác trực tiếp mới được ủy quyền cho AI agent")
	}
	agentID := strings.TrimSpace(req.AgentID)
	if agentID == "" {
		return "", contracts.Errorf(contracts.FaultInput, "thiếu agent_id khi cấp token ủy quyền")
	}
	if agentID == subject.ID {
		return "", contracts.Errorf(contracts.FaultPolicy, "agent_id không được trùng id người dùng")
	}
	if req.TTLSeconds < 0 {
		return "", contracts.Errorf(contracts.FaultInput, "ttl_seconds không được âm")
	}
	if len(req.Scopes) == 0 {
		return "", contracts.Errorf(contracts.FaultInput, "bắt buộc khai báo scopes tường minh khi ủy quyền cho AI agent")
	}
	for _, sc := range req.Scopes {
		if strings.TrimSpace(sc) == "" {
			return "", contracts.Errorf(contracts.FaultInput, "scopes ủy quyền không được chứa phần tử rỗng")
		}
		if len(subject.Permissions) > 0 && sc != contracts.ScopeInheritAll && !subject.HasPermission(sc) {
			return "", contracts.Errorf(contracts.FaultPolicy, fmt.Sprintf("không thể ủy quyền scope %q vượt quá quyền của chủ thẻ", sc))
		}
	}
	return agentID, nil
}

func (p *DirectorySSOProvider) Logout(ctx context.Context, token string) error {
	claims, err := p.signer.Verify(token)
	if err != nil {
		return contracts.Label(contracts.FaultPolicy, err)
	}
	if err := p.sessions.Revoke(ctx, claims.SessionID); err != nil {
		return contracts.Label(contracts.FaultCode, err)
	}
	return nil
}

func (p *DirectorySSOProvider) UserInfo(ctx context.Context, pr contracts.Principal) (UserProfile, error) {
	entry, ok, err := p.directory.FindByTenantAndUser(ctx, pr.TenantID, pr.ID)
	if err != nil {
		return UserProfile{}, contracts.Label(contracts.FaultCode, err)
	}
	if !ok {
		return UserProfile{}, contracts.Errorf(contracts.FaultPolicy, "không tìm thấy hồ sơ người dùng")
	}
	profile := entry.Profile
	if pr.WorkspaceID != "" {
		profile.WorkspaceID = pr.WorkspaceID
	}
	return profile, nil
}

func (p *DirectorySSOProvider) issueSessionToken(ctx context.Context, pr contracts.Principal, ttl time.Duration) (string, time.Time, error) {
	issuedAt := p.now().UTC()
	expiresAt := issuedAt.Add(ttl)
	sid := uuid.NewString()

	if err := p.sessions.Save(ctx, Session{
		ID:        sid,
		Principal: pr,
		IssuedAt:  issuedAt,
		ExpiresAt: expiresAt,
	}); err != nil {
		return "", time.Time{}, contracts.Label(contracts.FaultCode, err)
	}

	token, err := p.signer.Sign(TokenClaims{
		SessionID: sid,
		IssuedAt:  issuedAt.Unix(),
		ExpiresAt: expiresAt.Unix(),
	})
	if err != nil {
		return "", time.Time{}, contracts.Label(contracts.FaultCode, err)
	}
	return token, expiresAt, nil
}
