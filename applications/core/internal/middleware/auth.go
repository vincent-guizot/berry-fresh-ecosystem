package middleware

import (
	"strings"

	"berryfresh/core/internal/common/contract"
	"berryfresh/core/internal/constants"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

type UserClaims struct {
	UserID         string `json:"user_id"`
	Email          string `json:"email"`
	Role           string `json:"role"`
	OrganizationID string `json:"organization_id"`
	StoreID        string `json:"store_id"`
	jwt.RegisteredClaims
}

func RequireAuth(jwtSecret string) fiber.Handler {
	return func(c fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return contract.SendError(c, fiber.StatusUnauthorized, constants.ErrCodeUnauthorized, "Missing or malformed Authorization header", nil)
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		claims := &UserClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			return contract.SendError(c, fiber.StatusUnauthorized, constants.ErrCodeUnauthorized, "Invalid or expired authentication token", nil)
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("email", claims.Email)
		c.Locals("role", claims.Role)
		c.Locals("organization_id", claims.OrganizationID)
		c.Locals("store_id", claims.StoreID)

		return c.Next()
	}
}

func RequireRoles(allowedRoles ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		userRole, ok := c.Locals("role").(string)
		if !ok || userRole == "" {
			return contract.SendError(c, fiber.StatusForbidden, constants.ErrCodeForbidden, "Forbidden: No role assigned to token", nil)
		}

		// Owner and Admin have global access
		if userRole == constants.RoleOwner || userRole == constants.RoleAdmin {
			return c.Next()
		}

		for _, role := range allowedRoles {
			if userRole == role {
				return c.Next()
			}
		}

		return contract.SendError(c, fiber.StatusForbidden, constants.ErrCodeForbidden, "Forbidden: Insufficient permissions for this resource", nil)
	}
}
