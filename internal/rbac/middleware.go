package rbac

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hilmimarifin/go-user-api/internal/db"
)

// RequirePermissions("users:read"), etc.
func RequirePermissions(required ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleName, ok := c.Get("role")
		if !ok {
			c.JSON(http.StatusForbidden, gin.H{"error": "role missing in context"})
			c.Abort()
			return
		}
		var role Role
		// preloading permissions
		if err := db.DB.Preload("Permissions").Where("name = ?", roleName).First(&role).Error; err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "role not found"})
			c.Abort()
			return
		}
		// build set
		permSet := map[string]struct{}{}
		for _, p := range role.Permissions {
			permSet[p.Key] = struct{}{}
		}
		// check all required
		for _, need := range required {
			if _, ok := permSet[need]; !ok {
				c.JSON(http.StatusForbidden, gin.H{"error": "forbidden: missing permission " + need})
				c.Abort()
				return
			}
		}
		c.Next()
	}
}
