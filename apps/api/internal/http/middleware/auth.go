package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/bem-fmikom/bem-fmikom-portal/apps/api/internal/domain"
	"github.com/bem-fmikom/bem-fmikom-portal/apps/api/internal/service"
	"github.com/gin-gonic/gin"
)

const principalKey = "authenticated_user"

type CurrentUserLoader interface {
	CurrentUser(ctx context.Context, rawToken string) (domain.User, error)
}

type SessionAwareUserLoader interface {
	CurrentUserWithRequest(ctx context.Context, rawToken, ipAddress, userAgent string) (domain.User, error)
}

func RequireAuth(auth CurrentUserLoader) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := strings.Fields(c.GetHeader("Authorization"))
		if len(header) != 2 || !strings.EqualFold(header[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, failure("UNAUTHENTICATED", "Authentication required"))
			return
		}
		var (
			user domain.User
			err  error
		)
		if aware, ok := auth.(SessionAwareUserLoader); ok {
			user, err = aware.CurrentUserWithRequest(c.Request.Context(), header[1], c.ClientIP(), c.Request.UserAgent())
		} else {
			user, err = auth.CurrentUser(c.Request.Context(), header[1])
		}
		if err != nil {
			switch {
			case errors.Is(err, service.ErrSessionExpired):
				c.AbortWithStatusJSON(http.StatusUnauthorized, failure("SESSION_EXPIRED", "Sesi login telah berakhir (lebih dari 1 jam). Silakan login kembali."))
			case errors.Is(err, service.ErrSessionAnomaly):
				c.AbortWithStatusJSON(http.StatusUnauthorized, failure("SESSION_ANOMALY", "Sesi diakhiri otomatis karena terdeteksi anomali jaringan atau perangkat."))
			case errors.Is(err, service.ErrAccountDisabled):
				c.AbortWithStatusJSON(http.StatusForbidden, failure("ACCOUNT_DISABLED", "Akun dinonaktifkan otomatis karena anomali berulang. Hubungi administrator."))
			default:
				c.AbortWithStatusJSON(http.StatusUnauthorized, failure("UNAUTHENTICATED", "Authentication required"))
			}
			return
		}
		c.Set(principalKey, user)
		c.Next()
	}
}

func RequireRoles(roles ...domain.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := CurrentUser(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, failure("UNAUTHENTICATED", "Authentication required"))
			return
		}
		if !service.RoleAllowed(user.Role, roles...) {
			c.AbortWithStatusJSON(http.StatusForbidden, failure("FORBIDDEN", "Akses ditolak"))
			return
		}
		c.Next()
	}
}

func failure(code, message string) gin.H {
	return gin.H{"success": false, "message": message, "code": code}
}

func CurrentUser(c *gin.Context) (domain.User, bool) {
	value, exists := c.Get(principalKey)
	if !exists {
		return domain.User{}, false
	}
	user, ok := value.(domain.User)
	return user, ok
}
