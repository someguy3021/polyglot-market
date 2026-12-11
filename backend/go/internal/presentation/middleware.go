// Package presentation — HTTP-слой (Clean): gin-роутер, middleware, хендлеры.
// Здесь аутентификация НЕ обязательна глобально: эндпоинты решают сами
// (401/403 отдаются в формате контракта — паритет spring4 AuthFilter/RolesInterceptor).
package presentation

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"polyglot-market/backend/go/internal/domain"
	"polyglot-market/backend/go/internal/infrastructure"
)

// WithUser / UserFrom — пользователь в gin-контексте (паритет request attribute).
func WithUser(c *gin.Context, u domain.User) { c.Set("pm.user", u) }

func UserFrom(c *gin.Context) (domain.User, bool) {
	v, ok := c.Get("pm.user")
	if !ok {
		return domain.User{}, false
	}
	u, _ := v.(domain.User)
	return u, true
}

// CurrentUser — обязательный пользователь: нет → 401 "Unauthenticated."
// (паритет CurrentUserArgumentResolver required=true).
func CurrentUser(c *gin.Context) (domain.User, error) {
	u, ok := UserFrom(c)
	if !ok {
		return domain.User{}, domain.Unauthorized("Unauthenticated.")
	}
	return u, nil
}

// OptionalUser — nullable-пользователь (гостевые сценарии корзины).
func OptionalUser(c *gin.Context) *domain.User {
	u, ok := UserFrom(c)
	if !ok {
		return nil
	}
	return &u
}

// CartToken — заголовок X-Cart-Token (гостевая корзина).
func CartToken(c *gin.Context) string {
	return c.GetHeader("X-Cart-Token")
}

// NewAuthMiddleware — Bearer-токен → пользователь; заблокированный = неаутентифицированный.
func NewAuthMiddleware(jwt *infrastructure.JwtService, users infrastructure.UsersRepository, pool *infrastructure.PgxPool) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if strings.HasPrefix(header, "Bearer ") {
			if sub := jwt.VerifySubject(strings.TrimSpace(header[len("Bearer "):])); sub != "" {
				if u, err := users.FindByID(c.Request.Context(), pool, sub); err == nil && !u.Blocked {
					WithUser(c, u)
				}
			}
		}
		c.Next()
	}
}

// RequireRoles — 401 без пользователя, 403 при несовпадении роли.
func RequireRoles(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		u, ok := UserFrom(c)
		if !ok {
			AbortWithContract(c, domain.Unauthorized("Unauthenticated."))
			return
		}
		for _, r := range roles {
			if u.Role == r {
				c.Next()
				return
			}
		}
		AbortWithContract(c, domain.Forbidden(u.Role+" role is not allowed here."))
	}
}

// NewCORSMiddleware — CORS для фронтов (демо-среда — любой origin);
// X-Cart-Token открыт фронту (гостевая корзина живёт в нём).
func NewCORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "*")
		c.Header("Access-Control-Allow-Headers", "*")
		c.Header("Access-Control-Expose-Headers", "X-Cart-Token")
		c.Header("Access-Control-Max-Age", "3600")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
