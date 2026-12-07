package middleware

import (
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/infra/api/dto"
	"github.com/tuyensinhcap123/backend/internal/infra/postgresql"
)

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

			// Extract username
			username, _ := claims["username"].(string)
			provinceCode, _ := claims["province_code"].(string)
			if provinceCode == "" {
				return c.JSON(401, dto.ErrorResponse{
					Error:   "invalid_token",
					Message: "Missing province in token",
				})
			}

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

			// Set values in context
			c.Set("account_id", accountID)
			c.Set("username", username)
			c.Set("roles", roles)
			c.Set("province_code", provinceCode)
			c.Set("token", tokenString)
			c.SetRequest(c.Request().WithContext(postgresql.WithProvinceCode(c.Request().Context(), provinceCode)))

			// Create account response for convenience
			account := &dto.AccountResponse{
				ID:       accountID.String(),
				Username: username,
				Roles:    roles,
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

func roleMatchesProvince(role dto.RoleResponse, provinceCode string) bool {
	if role.Scope == "global" {
		return true
	}
	return role.Scope == "province" &&
		role.ProvinceCode != nil &&
		strings.EqualFold(*role.ProvinceCode, provinceCode)
}
