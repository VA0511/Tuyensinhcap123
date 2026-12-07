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
)

type AuthUseCase interface {
	Login(ctx context.Context, username, password, provinceCode, ipAddress, userAgent string) (*LoginResult, error)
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
}

type authUseCase struct {
	accountRepo   repository.AccountRepository
	sessionRepo   repository.SessionRepository
	jwtSecret     string
	jwtExpiry     time.Duration
	provinceCodes map[string]struct{}
}

func NewAuthUseCase(
	accountRepo repository.AccountRepository,
	sessionRepo repository.SessionRepository,
	jwtSecret string,
	jwtExpiry time.Duration,
	availableProvinceCodes ...string,
) AuthUseCase {
	provinceCodes := make(map[string]struct{}, len(availableProvinceCodes))
	for _, code := range availableProvinceCodes {
		provinceCodes[strings.ToUpper(strings.TrimSpace(code))] = struct{}{}
	}
	return &authUseCase{
		accountRepo:   accountRepo,
		sessionRepo:   sessionRepo,
		jwtSecret:     jwtSecret,
		jwtExpiry:     jwtExpiry,
		provinceCodes: provinceCodes,
	}
}

func (u *authUseCase) ListAvailableProvinces(ctx context.Context) ([]entity.Province, error) {
	provinces, err := u.accountRepo.ListActiveProvinces(ctx)
	if err != nil {
		return nil, err
	}
	if len(u.provinceCodes) == 0 {
		return provinces, nil
	}

	available := make([]entity.Province, 0, len(provinces))
	for _, province := range provinces {
		if _, ok := u.provinceCodes[strings.ToUpper(province.Code)]; ok {
			available = append(available, province)
		}
	}
	return available, nil
}

func (u *authUseCase) Login(ctx context.Context, username, password, provinceCode, ipAddress, userAgent string) (*LoginResult, error) {
	provinceCode = strings.ToUpper(strings.TrimSpace(provinceCode))
	available, err := u.isProvinceAvailable(ctx, provinceCode)
	if err != nil {
		return nil, err
	}
	if !available {
		return nil, ErrProvinceUnavailable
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
	if !hasProvinceAccess(roles, provinceCode) {
		return nil, ErrProvinceAccessDenied
	}

	// Generate tokens
	accessToken, err := u.generateAccessToken(account, roles, provinceCode)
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
		ProvinceCode: &provinceCode,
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
	}, nil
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
	if session.ProvinceCode == nil {
		return nil, ErrProvinceUnavailable
	}
	available, err := u.isProvinceAvailable(ctx, *session.ProvinceCode)
	if err != nil {
		return nil, err
	}
	if !available {
		return nil, ErrProvinceUnavailable
	}
	if !hasProvinceAccess(roles, *session.ProvinceCode) {
		return nil, ErrProvinceAccessDenied
	}

	// Generate new access token
	accessToken, err := u.generateAccessToken(account, roles, *session.ProvinceCode)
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
		ProvinceCode: session.ProvinceCode,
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

func (u *authUseCase) isProvinceAvailable(ctx context.Context, provinceCode string) (bool, error) {
	if provinceCode == "" {
		return false, nil
	}
	if len(u.provinceCodes) > 0 {
		if _, ok := u.provinceCodes[provinceCode]; !ok {
			return false, nil
		}
	}
	provinces, err := u.accountRepo.ListActiveProvinces(ctx)
	if err != nil {
		return false, err
	}
	for _, province := range provinces {
		if strings.EqualFold(province.Code, provinceCode) {
			return true, nil
		}
	}
	return false, nil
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

func (u *authUseCase) generateAccessToken(account *entity.Account, roles []entity.AccountRole, provinceCode string) (string, error) {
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
		"roles":         roleClaims,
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
