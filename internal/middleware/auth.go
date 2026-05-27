package middleware

import (
	"strings"
	"wms-backend/internal/entity"
	"wms-backend/pkg/jwt"
	"wms-backend/pkg/response"

	"github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
	jwtHelper *jwt.JWTHelper
}

func NewAuthMiddleware(jwtHelper *jwt.JWTHelper) *AuthMiddleware {
	return &AuthMiddleware{
		jwtHelper: jwtHelper,
	}
}

// Authenticate - validasi JWT token
func (m *AuthMiddleware) Authenticate() gin.HandlerFunc {
	return func (c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Unauthorized(c, "Authorization header required")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Unauthorized(c, "Invalid Authorization header format")
			c.Abort()
			return
		}

		tokenStr := parts[1]
		claims, err := m.jwtHelper.ValidateAccessToken(tokenStr)
		if err != nil {
			response.Unauthorized(c, "Invalid or expired token")
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)
		c.Next()
	}
}

func (m *AuthMiddleware) RequireRoles(roles ...entity.Role) gin.HandlerFunc {
	return func (c *gin.Context) {
		roleVal, exists := c.Get("user_role")
		if !exists {
			response.Unauthorized(c, "Unauthorized")
			c.Abort()
			return
		}

		userRole := roleVal.(entity.Role)
		hasRole := false
		for _, role := range roles {
			if userRole == role {
				hasRole = true
				break
			}
		}

		if !hasRole {
			response.Forbidden(c, "You don't have permission to access this resource")
			c.Abort()
			return
		}
		c.Next()
	}
}