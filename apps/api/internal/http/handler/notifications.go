package handler

import (
	"database/sql"
	"net/http"

	"github.com/bem-fmikom/bem-fmikom-portal/apps/api/internal/domain"
	"github.com/bem-fmikom/bem-fmikom-portal/apps/api/internal/http/middleware"
	"github.com/bem-fmikom/bem-fmikom-portal/apps/api/internal/service"
	"github.com/gin-gonic/gin"
)

func RegisterNotifications(engine *gin.Engine, auth middleware.CurrentUserLoader, db *sql.DB) {
	group := engine.Group("/api/v1/admin")
	group.Use(middleware.RequireAuth(auth), middleware.RequireRoles(domain.RoleSuperAdmin, domain.RoleBPH, domain.RoleKepala))
	group.GET("/notifications", func(c *gin.Context) {
		user, _ := middleware.CurrentUser(c)
		items, err := service.RecentNotifications(c.Request.Context(), db, user)
		if err != nil {
			c.JSON(http.StatusInternalServerError, FailureCode("NOTIFICATIONS_UNAVAILABLE", "Notifikasi tidak dapat dimuat", nil))
			return
		}
		c.JSON(http.StatusOK, Success("Notifikasi berhasil dimuat", items))
	})
}
