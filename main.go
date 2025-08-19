package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/hilmimarifin/go-user-api/internal/auth"
	"github.com/hilmimarifin/go-user-api/internal/db"
	"github.com/hilmimarifin/go-user-api/internal/rbac"
	"github.com/hilmimarifin/go-user-api/internal/user"
)

func main() {
	_ = godotenv.Load()
	db.Connect()

	r := gin.Default()
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	// public
	auth.RegisterRoutes(r)

	// protected user routes
	api := r.Group("/users")
	api.Use(auth.AuthMiddleware()) // require JWT

	// users:read
	api.GET("", rbac.RequirePermissions("users:read"), user.GetUsers)
	api.GET("/:id", rbac.RequirePermissions("users:read"), user.GetUserByID)

	// users:create
	api.POST("", rbac.RequirePermissions("users:create"), user.CreateUser)

	// users:update
	api.PUT("/:id", rbac.RequirePermissions("users:update"), user.UpdateUser)

	// users:delete
	api.DELETE("/:id", rbac.RequirePermissions("users:delete"), user.DeleteUser)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("listening on :" + port)
	_ = r.Run(":" + port)
}
