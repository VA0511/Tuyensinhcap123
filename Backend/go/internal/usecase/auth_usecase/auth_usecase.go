package auth_usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

var (
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrAccountDisabled      = errors.New("account is disabled")
	ErrTokenExpired         = errors.New("token expired")
	ErrTokenInvalid         = errors.New("invalid token")
	ErrAccountLocked        = errors.New("account is locked")
	ErrProvinceUnavailable  = errors.New("selected province is unavailable")
	ErrProvinceAccessDenied = errors.New("account has no role in the selected province")
	ErrProvinceRequired     = errors.New("province is required for this account")
	// ErrProvinceSelectionRequired is wrapped by ProvinceChoiceError when an
	// account holds roles in several provinces and none was chosen.
	ErrProvinceSelectionRequired = errors.New("account belongs to several provinces; choose one")
)

// ProvinceChoiceError lists the provinces an account may sign in to when it
// cannot be inferred. It is only returned after the password was verified.
type ProvinceChoiceError struct {
	Provinces []entity.Province
}

func (e *ProvinceChoiceError) Error() string { return ErrProvinceSelectionRequired.Error() }

func (e *ProvinceChoiceError) Is(target error) bool { return target == ErrProvinceSelectionRequired }

// RouteResolver checks that a province and academic year are routed to a
// usable database node and returns the academic year the session will use.
type RouteResolver interface {
	ResolveYear(ctx context.Context, provinceCode, yearCode string) (string, error)
}

type AuthUseCase interface {
	// Login signs in to a province (and optional academic year). Without a
	// province, a global system administrator signs in to the gateway, a shared
	// student account reopens the province it used last (or none yet) and any
	// other account signs in to the province its roles belong to.
	Login(ctx context.Context, username, password, provinceCode, yearCode, ipAddress, userAgent string) (*LoginResult, error)
	// SelectProvince moves the session of a refresh token to another province
	// (current academic year). A shared student account is enrolled in the
	// province the first time it chooses it.
	SelectProvince(ctx context.Context, refreshToken, provinceCode string) (*LoginResult, error)
	ListAvailableProvinces(ctx context.Context) ([]entity.Province, error)
	Logout(ctx context.Context, tokenHash []byte) error
	RefreshToken(ctx context.Context, refreshToken string) (*LoginResult, error)
	ValidateToken(ctx context.Context, tokenString string) (*entity.AccountWithRoles, error)
	HashPassword(password string) (string, error)
	VerifyPassword(password, hash string) bool
}

type LoginResult struct {
	AccessToken  string                   `json:"access_token"`
	RefreshToken string                   `json:"refresh_token"`
	ExpiresIn    int64                    `json:"expires_in"`
	Account      *entity.AccountWithRoles `json:"account"`
	// ProvinceCode is the province the session is bound to (empty for the gateway).
	ProvinceCode string `json:"province_code"`
	// Permissions granted by the roles active in the signed-in province.
	Permissions []string `json:"permissions"`
}

// PermissionSource reads the permissions granted to role codes.
type PermissionSource interface {
	ListRolePermissions(ctx context.Context, roleCodes []string) ([]string, error)
}

// AuditLogger records system events in the gateway audit log.
type AuditLogger interface {
	WriteAuditLog(ctx context.Context, entry repository.AuditEntry) error
}

// StudentProvinces enrolls shared student accounts in provinces. Its errors
// are returned unchanged.
type StudentProvinces interface {
	// EnrollStudent makes sure the province node holds the student's record
	// and marks the province as the one used last.
	EnrollStudent(ctx context.Context, accountID uuid.UUID, provinceCode string) error
	// LastStudentProvince returns the available province used last, or "".
	LastStudentProvince(ctx context.Context, accountID uuid.UUID) (string, error)
}

// Option configures optional collaborators of the auth use case.
type Option func(*authUseCase)

// WithPermissionSource puts the caller's permissions in issued tokens.
func WithPermissionSource(source PermissionSource) Option {
	return func(u *authUseCase) { u.permissions = source }
}

// WithStudentProvinces lets shared student accounts choose their province.
func WithStudentProvinces(students StudentProvinces) Option {
	return func(u *authUseCase) { u.students = students }
}

// WithAuditLogger records sign-in attempts.
func WithAuditLogger(logger AuditLogger) Option {
	return func(u *authUseCase) { u.audit = logger }
}

type authUseCase struct {
	accountRepo repository.AccountRepository
	sessionRepo repository.SessionRepository
	jwtSecret   string
	jwtExpiry   time.Duration
	routes      RouteResolver
	permissions PermissionSource
	audit       AuditLogger
	students    StudentProvinces
}

// NewAuthUseCase creates the authentication use case. routes may be nil, in
// which case every active province is accepted without an academic year.
func NewAuthUseCase(
	accountRepo repository.AccountRepository,
	sessionRepo repository.SessionRepository,
	jwtSecret string,
	jwtExpiry time.Duration,
	routes RouteResolver,
	options ...Option,
) AuthUseCase {
	u := &authUseCase{
		accountRepo: accountRepo,
		sessionRepo: sessionRepo,
		jwtSecret:   jwtSecret,
		jwtExpiry:   jwtExpiry,
		routes:      routes,
	}
	for _, option := range options {
		option(u)
	}
	return u
}

func (u *authUseCase) ListAvailableProvinces(ctx context.Context) ([]entity.Province, error) {
	provinces, err := u.accountRepo.ListActiveProvinces(ctx)
	if err != nil {
		return nil, err
	}
	if u.routes == nil {
		return provinces, nil
	}

	available := make([]entity.Province, 0, len(provinces))
	for _, province := range provinces {
		if _, err := u.routes.ResolveYear(ctx, province.Code, ""); err == nil {
			available = append(available, province)
		}
	}
	return available, nil
}

func (u *authUseCase) Login(ctx context.Context, username, password, provinceCode, yearCode, ipAddress, userAgent string) (*LoginResult, error) {
	result, err := u.login(ctx, username, password, provinceCode, yearCode, ipAddress, userAgent)
	auditProvince := strings.ToUpper(strings.TrimSpace(provinceCode))
	if result != nil {
		auditProvince = result.ProvinceCode
	}
	u.auditLogin(ctx, username, auditProvince, ipAddress, result, err)
	return result, err
}

// auditLogin records successful and rejected sign-ins in the gateway log.
func (u *authUseCase) auditLogin(ctx context.Context, username, provinceCode, ipAddress string, result *LoginResult, loginErr error) {
	if u.audit == nil {
		return
	}
	entry := repository.AuditEntry{
		ProvinceCode: optionalString(provinceCode), EntityType: "account",
		IPAddress: ipAddress, Details: map[string]any{"username": username},
	}
	if loginErr == nil && result != nil && result.Account != nil {
		entry.Action = "auth.login"
		entry.ActorAccountID = result.Account.ID
		entry.EntityID = result.Account.ID.String()
	} else {
		entry.Action = "auth.login_failed"
		if loginErr != nil {
			entry.Details["reason"] = loginErr.Error()
		}
	}
	if err := u.audit.WriteAuditLog(ctx, entry); err != nil {
		log.Printf("Unable to write sign-in audit log: %v", err)
	}
}

// effectivePermissions lists the permissions of the global roles and of the
// roles held in the signed-in province.
func (u *authUseCase) effectivePermissions(ctx context.Context, roles []entity.AccountRole, provinceCode string) ([]string, error) {
	if u.permissions == nil {
		return []string{}, nil
	}
	codes := make([]string, 0, len(roles))
	for _, role := range roles {
		if role.Scope == entity.RoleScopeGlobal ||
			(provinceCode != "" && role.ProvinceCode != nil && strings.EqualFold(*role.ProvinceCode, provinceCode)) {
			codes = append(codes, role.RoleCode)
		}
	}
	return u.permissions.ListRolePermissions(ctx, codes)
}

func (u *authUseCase) login(ctx context.Context, username, password, provinceCode, yearCode, ipAddress, userAgent string) (*LoginResult, error) {
	provinceCode = strings.ToUpper(strings.TrimSpace(provinceCode))
	resolvedYear := ""
	if provinceCode != "" {
		year, err := u.resolveProvinceYear(ctx, provinceCode, yearCode)
		if err != nil {
			return nil, err
		}
		resolvedYear = year
	}

	// Get account by username
	account, err := u.accountRepo.GetByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, repository.ErrAccountNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	// Check account status
	if account.Status == entity.AccountStatusDisabled {
		return nil, ErrAccountDisabled
	}
	if account.Status == entity.AccountStatusLocked {
		return nil, ErrAccountLocked
	}

	// Verify password
	if !u.VerifyPassword(password, account.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	// Get account roles
	roles, err := u.accountRepo.GetRoles(ctx, account.ID)
	if err != nil {
		return nil, err
	}
	switch {
	case provinceCode != "" || isSystemAdmin(roles):
		// Gateway administration (system admin without a province) touches no node.
	case isSharedStudent(roles):
		// A shared student account reopens the province it used last; before
		// its first application it signs in without a province.
		last, err := u.lastStudentProvince(ctx, account.ID)
		if err != nil {
			return nil, err
		}
		if last != "" {
			if year, err := u.resolveProvinceYear(ctx, last, yearCode); err == nil {
				provinceCode, resolvedYear = last, year
			}
		}
	default:
		// No province chosen: use the province the account belongs to.
		inferred, err := u.inferProvince(ctx, roles)
		if err != nil {
			return nil, err
		}
		year, err := u.resolveProvinceYear(ctx, inferred, yearCode)
		if err != nil {
			return nil, err
		}
		provinceCode, resolvedYear = inferred, year
	}
	if provinceCode != "" {
		if err := u.authorizeProvince(ctx, account.ID, roles, provinceCode); err != nil {
			return nil, err
		}
	}

	permissions, err := u.effectivePermissions(ctx, roles, provinceCode)
	if err != nil {
		return nil, err
	}

	// Generate tokens
	accessToken, err := u.generateAccessToken(account, roles, provinceCode, resolvedYear, permissions)
	if err != nil {
		return nil, err
	}

	refreshToken, err := u.generateRefreshToken()
	if err != nil {
		return nil, err
	}

	// Hash refresh token for storage
	refreshTokenHash := u.hashToken(refreshToken)
	log.Printf("DEBUG Login: created session with token hash: %x", refreshTokenHash)

	// Create session
	session := &entity.Session{
		AccountID:    account.ID,
		TokenHash:    refreshTokenHash,
		ProvinceCode: optionalString(provinceCode),
		YearCode:     optionalString(resolvedYear),
		ExpiresAt:    time.Now().Add(u.jwtExpiry),
		IPAddress:    &ipAddress,
		UserAgent:    &userAgent,
	}
	if err := u.sessionRepo.Create(ctx, session); err != nil {
		log.Printf("DEBUG Login: session creation error: %v", err)
		return nil, err
	}
	log.Printf("DEBUG Login: session created with ID: %s", session.ID)

	// Update last login
	if err := u.accountRepo.UpdateLastLogin(ctx, account.ID); err != nil {
		// Log error but don't fail login
	}

	return &LoginResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(u.jwtExpiry.Seconds()),
		Account: &entity.AccountWithRoles{
			Account: *account,
			Roles:   roles,
		},
		ProvinceCode: provinceCode,
		Permissions:  permissions,
	}, nil
}

// inferProvince picks the province of an account's province-scoped roles.
// Accounts with roles in several active provinces must choose one.
func (u *authUseCase) inferProvince(ctx context.Context, roles []entity.AccountRole) (string, error) {
	seen := map[string]struct{}{}
	codes := make([]string, 0, 1)
	for _, role := range roles {
		if role.Scope != entity.RoleScopeProvince || role.ProvinceCode == nil {
			continue
		}
		code := strings.ToUpper(strings.TrimSpace(*role.ProvinceCode))
		if _, ok := seen[code]; code == "" || ok {
			continue
		}
		seen[code] = struct{}{}
		codes = append(codes, code)
	}
	if len(codes) == 0 {
		return "", ErrProvinceRequired
	}
	if len(codes) == 1 {
		return codes[0], nil
	}

	provinces, err := u.accountRepo.ListActiveProvinces(ctx)
	if err != nil {
		return "", err
	}
	choices := make([]entity.Province, 0, len(codes))
	for _, province := range provinces {
		if _, ok := seen[strings.ToUpper(province.Code)]; ok {
			choices = append(choices, province)
		}
	}
	switch len(choices) {
	case 0:
		return "", ErrProvinceUnavailable
	case 1:
		return strings.ToUpper(choices[0].Code), nil
	}
	return "", &ProvinceChoiceError{Provinces: choices}
}

func (u *authUseCase) Logout(ctx context.Context, tokenHash []byte) error {
	return u.sessionRepo.Revoke(ctx, tokenHash)
}

func (u *authUseCase) RefreshToken(ctx context.Context, refreshToken string) (*LoginResult, error) {
	// Hash the provided refresh token
	tokenHash := u.hashToken(refreshToken)
	log.Printf("DEBUG RefreshToken: looking up session with token hash: %x", tokenHash)

	// Get session
	session, err := u.sessionRepo.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		log.Printf("DEBUG RefreshToken: session lookup error: %v", err)
		if errors.Is(err, repository.ErrSessionNotFound) {
			return nil, ErrTokenExpired
		}
		return nil, err
	}
	log.Printf("DEBUG RefreshToken: found session for account: %s", session.AccountID)

	// Get account
	account, err := u.accountRepo.GetByID(ctx, session.AccountID)
	if err != nil {
		return nil, err
	}

	// Check account status
	if account.Status != entity.AccountStatusActive {
		// Revoke the session
		u.sessionRepo.Revoke(ctx, tokenHash)
		return nil, ErrAccountDisabled
	}

	// Get roles
	roles, err := u.accountRepo.GetRoles(ctx, account.ID)
	if err != nil {
		return nil, err
	}
	provinceCode, resolvedYear := "", ""
	if session.ProvinceCode == nil || *session.ProvinceCode == "" {
		if !isSystemAdmin(roles) && !isSharedStudent(roles) {
			return nil, ErrProvinceUnavailable
		}
	} else {
		provinceCode = *session.ProvinceCode
		requestedYear := ""
		if session.YearCode != nil {
			requestedYear = *session.YearCode
		}
		resolvedYear, err = u.resolveProvinceYear(ctx, provinceCode, requestedYear)
		if err != nil {
			return nil, err
		}
		// A shared student was enrolled when the session chose the province.
		if !hasProvinceAccess(roles, provinceCode) && !isSharedStudent(roles) {
			return nil, ErrProvinceAccessDenied
		}
	}
	return u.rotateSession(ctx, session, tokenHash, account, roles, provinceCode, resolvedYear)
}

func (u *authUseCase) SelectProvince(ctx context.Context, refreshToken, provinceCode string) (*LoginResult, error) {
	tokenHash := u.hashToken(refreshToken)
	session, err := u.sessionRepo.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, repository.ErrSessionNotFound) {
			return nil, ErrTokenExpired
		}
		return nil, err
	}
	account, err := u.accountRepo.GetByID(ctx, session.AccountID)
	if err != nil {
		return nil, err
	}
	if account.Status != entity.AccountStatusActive {
		u.sessionRepo.Revoke(ctx, tokenHash)
		return nil, ErrAccountDisabled
	}
	roles, err := u.accountRepo.GetRoles(ctx, account.ID)
	if err != nil {
		return nil, err
	}

	provinceCode = strings.ToUpper(strings.TrimSpace(provinceCode))
	if provinceCode == "" {
		return nil, ErrProvinceUnavailable
	}
	resolvedYear, err := u.resolveProvinceYear(ctx, provinceCode, "")
	if err != nil {
		return nil, err
	}
	if err := u.authorizeProvince(ctx, account.ID, roles, provinceCode); err != nil {
		return nil, err
	}
	result, err := u.rotateSession(ctx, session, tokenHash, account, roles, provinceCode, resolvedYear)
	if u.audit != nil && err == nil {
		if auditErr := u.audit.WriteAuditLog(ctx, repository.AuditEntry{
			ActorAccountID: account.ID, ProvinceCode: &provinceCode, Action: "auth.select_province",
			EntityType: "account", EntityID: account.ID.String(),
		}); auditErr != nil {
			log.Printf("Unable to write province selection audit log: %v", auditErr)
		}
	}
	return result, err
}

// authorizeProvince lets an account into a province: a role there (or global
// system administration), or a shared student account, which is enrolled in
// the province the first time it enters it.
func (u *authUseCase) authorizeProvince(ctx context.Context, accountID uuid.UUID, roles []entity.AccountRole, provinceCode string) error {
	if hasProvinceAccess(roles, provinceCode) {
		return nil
	}
	if !isSharedStudent(roles) || u.students == nil {
		return ErrProvinceAccessDenied
	}
	return u.students.EnrollStudent(ctx, accountID, provinceCode)
}

func (u *authUseCase) lastStudentProvince(ctx context.Context, accountID uuid.UUID) (string, error) {
	if u.students == nil {
		return "", nil
	}
	return u.students.LastStudentProvince(ctx, accountID)
}

// rotateSession issues tokens for provinceCode and replaces the session of
// tokenHash with a new one.
func (u *authUseCase) rotateSession(
	ctx context.Context, session *entity.Session, tokenHash []byte, account *entity.Account,
	roles []entity.AccountRole, provinceCode, resolvedYear string,
) (*LoginResult, error) {
	permissions, err := u.effectivePermissions(ctx, roles, provinceCode)
	if err != nil {
		return nil, err
	}

	// Generate new access token
	accessToken, err := u.generateAccessToken(account, roles, provinceCode, resolvedYear, permissions)
	if err != nil {
		return nil, err
	}

	// Generate new refresh token (rotate)
	newRefreshToken, err := u.generateRefreshToken()
	if err != nil {
		return nil, err
	}
	newRefreshTokenHash := u.hashToken(newRefreshToken)

	// Revoke old session and create new one
	if err := u.sessionRepo.Revoke(ctx, tokenHash); err != nil {
		return nil, err
	}

	newSession := &entity.Session{
		AccountID:    account.ID,
		TokenHash:    newRefreshTokenHash,
		ProvinceCode: optionalString(provinceCode),
		YearCode:     optionalString(resolvedYear),
		ExpiresAt:    time.Now().Add(u.jwtExpiry),
		IPAddress:    session.IPAddress,
		UserAgent:    session.UserAgent,
	}
	if err := u.sessionRepo.Create(ctx, newSession); err != nil {
		return nil, err
	}

	return &LoginResult{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    int64(u.jwtExpiry.Seconds()),
		Account: &entity.AccountWithRoles{
			Account: *account,
			Roles:   roles,
		},
		ProvinceCode: provinceCode,
		Permissions:  permissions,
	}, nil
}

func (u *authUseCase) ValidateToken(ctx context.Context, tokenString string) (*entity.AccountWithRoles, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrTokenInvalid
		}
		return []byte(u.jwtSecret), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrTokenInvalid
	}

	if !token.Valid {
		return nil, ErrTokenInvalid
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrTokenInvalid
	}

	// Extract account ID from claims
	accountIDStr, ok := claims["sub"].(string)
	if !ok {
		return nil, ErrTokenInvalid
	}

	accountID, err := uuid.Parse(accountIDStr)
	if err != nil {
		return nil, ErrTokenInvalid
	}

	// Get account
	account, err := u.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}

	if account.Status != entity.AccountStatusActive {
		return nil, ErrAccountDisabled
	}

	// Get roles
	roles, err := u.accountRepo.GetRoles(ctx, account.ID)
	if err != nil {
		return nil, err
	}

	return &entity.AccountWithRoles{
		Account: *account,
		Roles:   roles,
	}, nil
}

// resolveProvinceYear checks that the province is active and routed to a
// usable node for the requested (or current) academic year.
func (u *authUseCase) resolveProvinceYear(ctx context.Context, provinceCode, yearCode string) (string, error) {
	provinces, err := u.accountRepo.ListActiveProvinces(ctx)
	if err != nil {
		return "", err
	}
	active := false
	for _, province := range provinces {
		if strings.EqualFold(province.Code, provinceCode) {
			active = true
			break
		}
	}
	if !active {
		return "", ErrProvinceUnavailable
	}
	if u.routes == nil {
		return strings.TrimSpace(yearCode), nil
	}
	year, err := u.routes.ResolveYear(ctx, provinceCode, yearCode)
	if err != nil {
		return "", ErrProvinceUnavailable
	}
	return year, nil
}

// isSharedStudent reports a student account shared by every province.
func isSharedStudent(roles []entity.AccountRole) bool {
	for _, role := range roles {
		if role.Scope == entity.RoleScopeGlobal && role.RoleCode == entity.RoleStudent {
			return true
		}
	}
	return false
}

func isSystemAdmin(roles []entity.AccountRole) bool {
	for _, role := range roles {
		if role.Scope == entity.RoleScopeGlobal && role.RoleCode == entity.RoleSystemAdmin {
			return true
		}
	}
	return false
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func hasProvinceAccess(roles []entity.AccountRole, provinceCode string) bool {
	for _, role := range roles {
		if role.Scope == entity.RoleScopeGlobal && role.RoleCode == entity.RoleSystemAdmin {
			return true
		}
		if role.Scope == entity.RoleScopeProvince &&
			role.ProvinceCode != nil &&
			strings.EqualFold(*role.ProvinceCode, provinceCode) {
			return true
		}
	}
	return false
}

func (u *authUseCase) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (u *authUseCase) VerifyPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func (u *authUseCase) generateAccessToken(account *entity.Account, roles []entity.AccountRole, provinceCode, yearCode string, permissions []string) (string, error) {
	// Build role claims
	roleClaims := make([]map[string]interface{}, len(roles))
	for i, role := range roles {
		roleClaims[i] = map[string]interface{}{
			"role_code":     role.RoleCode,
			"scope":         role.Scope,
			"province_code": role.ProvinceCode,
		}
	}

	claims := jwt.MapClaims{
		"sub":           account.ID.String(),
		"username":      account.Username,
		"province_code": provinceCode,
		"year_code":     yearCode,
		"roles":         roleClaims,
		"permissions":   permissions,
		"iat":           time.Now().Unix(),
		"exp":           time.Now().Add(u.jwtExpiry).Unix(),
		"type":          "access",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(u.jwtSecret))
}

func (u *authUseCase) generateRefreshToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func (u *authUseCase) hashToken(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}
