package middleware

import (
	"context"
	"errors"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/infra/api/dto"
	"github.com/tuyensinhcap123/backend/internal/infra/postgresql"
	"github.com/tuyensinhcap123/backend/internal/usecase/actor"
)

// ErrAccountInactive is returned by an AccountGuard for an account that is
// locked, disabled or deleted.
var ErrAccountInactive = errors.New("account is not active")

// AccountGuard checks, on every authenticated request, that the token's
// account is still active. Any other error is treated as a temporary failure.
type AccountGuard func(ctx context.Context, accountID uuid.UUID) error

var accountGuard AccountGuard

// SetAccountGuard installs the account status check used by JWTAuth. It is
// called once at start-up; without a guard tokens stay valid until expiry.
func SetAccountGuard(guard AccountGuard) {
	accountGuard = guard
}

// AuthConfig holds the configuration for auth middleware
type AuthConfig struct {
	JWTSecret string
	Skipper   func(echo.Context) bool
}

// DefaultAuthConfig returns the default auth configuration
func DefaultAuthConfig(jwtSecret string) AuthConfig {
	return AuthConfig{
		JWTSecret: jwtSecret,
		Skipper:   func(c echo.Context) bool { return false },
	}
}

// JWTAuth returns a middleware that validates JWT tokens
func JWTAuth(config AuthConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if config.Skipper != nil && config.Skipper(c) {
				return next(c)
			}

			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return c.JSON(401, dto.ErrorResponse{
					Error:   "unauthorized",
					Message: "Missing authorization header",
				})
			}

			// Parse Bearer token
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				return c.JSON(401, dto.ErrorResponse{
					Error:   "unauthorized",
					Message: "Invalid authorization header format",
				})
			}

			tokenString := parts[1]

			// Parse and validate token
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, echo.NewHTTPError(401, "invalid token signing method")
				}
				return []byte(config.JWTSecret), nil
			})

			if err != nil {
				if strings.Contains(err.Error(), "expired") {
					return c.JSON(401, dto.ErrorResponse{
						Error:   "token_expired",
						Message: "Token has expired",
					})
				}
				return c.JSON(401, dto.ErrorResponse{
					Error:   "invalid_token",
					Message: "Invalid token",
				})
			}

			if !token.Valid {
				return c.JSON(401, dto.ErrorResponse{
					Error:   "invalid_token",
					Message: "Invalid token",
				})
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				return c.JSON(401, dto.ErrorResponse{
					Error:   "invalid_token",
					Message: "Invalid token claims",
				})
			}

			// Extract account ID
			sub, ok := claims["sub"].(string)
			if !ok {
				return c.JSON(401, dto.ErrorResponse{
					Error:   "invalid_token",
					Message: "Missing subject in token",
				})
			}

			accountID, err := uuid.Parse(sub)
			if err != nil {
				return c.JSON(401, dto.ErrorResponse{
					Error:   "invalid_token",
					Message: "Invalid subject in token",
				})
			}

			if accountGuard != nil {
				if err := accountGuard(c.Request().Context(), accountID); err != nil {
					if errors.Is(err, ErrAccountInactive) {
						return c.JSON(401, dto.ErrorResponse{
							Error:   "account_inactive",
							Message: "Account is locked or disabled",
						})
					}
					return c.JSON(503, dto.ErrorResponse{
						Error:   "service_unavailable",
						Message: "Unable to verify account status",
					})
				}
			}

			// Extract username
			username, _ := claims["username"].(string)
			provinceCode, _ := claims["province_code"].(string)
			yearCode, _ := claims["year_code"].(string)

			// Extract roles
			roles := []dto.RoleResponse{}
			if rolesClaim, ok := claims["roles"].([]interface{}); ok {
				for _, r := range rolesClaim {
					if roleMap, ok := r.(map[string]interface{}); ok {
						role := dto.RoleResponse{}
						if rc, ok := roleMap["role_code"].(string); ok {
							role.RoleCode = rc
						}
						if sc, ok := roleMap["scope"].(string); ok {
							role.Scope = sc
						}
						if pc, ok := roleMap["province_code"].(string); ok {
							role.ProvinceCode = &pc
						}
						roles = append(roles, role)
					}
				}
			}

			permissions := []string{}
			if permissionClaim, ok := claims["permissions"].([]interface{}); ok {
				for _, permission := range permissionClaim {
					if code, ok := permission.(string); ok {
						permissions = append(permissions, code)
					}
				}
			}

			// Only a global system administrator or a shared student account
			// (before choosing a province) may hold a token without a province;
			// such a token never reaches a provincial node.
			if provinceCode == "" && !hasGlobalRole(roles, "system_admin") && !hasGlobalRole(roles, "student") {
				return c.JSON(401, dto.ErrorResponse{
					Error:   "invalid_token",
					Message: "Missing province in token",
				})
			}

			// Set values in context
			c.Set("account_id", accountID)
			c.Set("username", username)
			c.Set("roles", roles)
			c.Set("province_code", provinceCode)
			c.Set("year_code", yearCode)
			c.Set("permissions", permissions)
			c.Set("token", tokenString)
			requestCtx := postgresql.WithProvinceCode(c.Request().Context(), provinceCode)
			requestCtx = postgresql.WithAcademicYear(requestCtx, yearCode)
			if hasGlobalRole(roles, "system_admin") {
				requestCtx = actor.WithSystemAdmin(requestCtx)
			}
			c.SetRequest(c.Request().WithContext(requestCtx))

			// Create account response for convenience
			account := &dto.AccountResponse{
				ID:           accountID.String(),
				Username:     username,
				Roles:        roles,
				Permissions:  permissions,
				ProvinceCode: provinceCode,
			}
			c.Set("account", account)

			return next(c)
		}
	}
}

// RequireRole returns a middleware that checks if the user has a specific role
func RequireRole(roleCode string, scope ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			roles, ok := c.Get("roles").([]dto.RoleResponse)
			if !ok {
				return c.JSON(403, dto.ErrorResponse{
					Error:   "forbidden",
					Message: "Access denied",
				})
			}

			hasRole := false
			provinceCode, _ := c.Get("province_code").(string)
			for _, role := range roles {
				if role.RoleCode == roleCode {
					if (len(scope) == 0 || role.Scope == scope[0]) &&
						roleMatchesProvince(role, provinceCode) {
						hasRole = true
						break
					}
				}
			}

			if !hasRole {
				return c.JSON(403, dto.ErrorResponse{
					Error:   "forbidden",
					Message: "Insufficient permissions",
				})
			}

			return next(c)
		}
	}
}

// RequireAnyRole returns a middleware that checks if the user has any of the specified roles
func RequireAnyRole(roleCodes ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			roles, ok := c.Get("roles").([]dto.RoleResponse)
			if !ok {
				return c.JSON(403, dto.ErrorResponse{
					Error:   "forbidden",
					Message: "Access denied",
				})
			}

			hasRole := false
			provinceCode, _ := c.Get("province_code").(string)
			for _, role := range roles {
				for _, requiredRole := range roleCodes {
					if role.RoleCode == requiredRole && roleMatchesProvince(role, provinceCode) {
						hasRole = true
						break
					}
				}
				if hasRole {
					break
				}
			}

			if !hasRole {
				return c.JSON(403, dto.ErrorResponse{
					Error:   "forbidden",
					Message: "Insufficient permissions",
				})
			}

			return next(c)
		}
	}
}

// RequireScope returns a middleware that checks if the user has a specific scope
func RequireScope(scope string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			roles, ok := c.Get("roles").([]dto.RoleResponse)
			if !ok {
				return c.JSON(403, dto.ErrorResponse{
					Error:   "forbidden",
					Message: "Access denied",
				})
			}

			hasScope := false
			provinceCode, _ := c.Get("province_code").(string)
			for _, role := range roles {
				if role.Scope == scope && roleMatchesProvince(role, provinceCode) {
					hasScope = true
					break
				}
			}

			if !hasScope {
				return c.JSON(403, dto.ErrorResponse{
					Error:   "forbidden",
					Message: "Insufficient permissions",
				})
			}

			return next(c)
		}
	}
}

// RequireProvince rejects requests whose session has not chosen a province
// yet (a shared student account), for routes that read a province node.
func RequireProvince() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if provinceCode, _ := c.Get("province_code").(string); provinceCode == "" {
				return c.JSON(409, dto.ErrorResponse{
					Error:   "province_required",
					Message: "Choose a province first",
				})
			}
			return next(c)
		}
	}
}

// MutationAudit describes a successful write request.
type MutationAudit struct {
	AccountID uuid.UUID
	Method    string
	Route     string
	Params    map[string]string
	IPAddress string
}

// AuditMutations reports every successful non-GET request of a route group,
// e.g. to record gateway configuration changes in the system audit log.
func AuditMutations(record func(ctx context.Context, audit MutationAudit)) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			err := next(c)
			method := c.Request().Method
			if err != nil || method == "GET" || method == "HEAD" || method == "OPTIONS" || c.Response().Status >= 400 {
				return err
			}
			accountID, _ := c.Get("account_id").(uuid.UUID)
			params := map[string]string{}
			for i, name := range c.ParamNames() {
				params[name] = c.ParamValues()[i]
			}
			record(c.Request().Context(), MutationAudit{
				AccountID: accountID, Method: method, Route: c.Path(), Params: params, IPAddress: c.RealIP(),
			})
			return nil
		}
	}
}

// RequirePermission allows the request when the token grants any of the
// permission codes (core.role_permissions of the signed-in roles). Tokens
// issued before permissions were added carry none and must sign in again.
func RequirePermission(permissionCodes ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			granted, _ := c.Get("permissions").([]string)
			for _, permission := range granted {
				for _, required := range permissionCodes {
					if permission == required {
						return next(c)
					}
				}
			}
			return c.JSON(403, dto.ErrorResponse{
				Error:   "permission_denied",
				Message: "Missing permission: " + strings.Join(permissionCodes, " or "),
			})
		}
	}
}

func hasGlobalRole(roles []dto.RoleResponse, roleCode string) bool {
	for _, role := range roles {
		if role.RoleCode == roleCode && role.Scope == "global" {
			return true
		}
	}
	return false
}

func roleMatchesProvince(role dto.RoleResponse, provinceCode string) bool {
	if role.Scope == "global" {
		return true
	}
	return role.Scope == "province" &&
		role.ProvinceCode != nil &&
		strings.EqualFold(*role.ProvinceCode, provinceCode)
}
