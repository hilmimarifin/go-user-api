package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hilmimarifin/go-user-api/internal/db"
	"github.com/hilmimarifin/go-user-api/internal/user"
)

type RegisterReq struct {
	Username string `json:"username" binding:"required,min=3"`
	Password string `json:"password" binding:"required,min=6"`
	RoleName string `json:"role,omitempty"` // optional, default viewer
}

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func RegisterRoutes(r *gin.Engine) {
	r.POST("/auth/register", handleRegister)
	r.POST("/auth/login", handleLogin)
}

func handleRegister(c *gin.Context) {
	var body RegisterReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	hash, err := HashPassword(body.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}
	u := user.User{
		Username: body.Username,
		Password: hash,
		RoleName: "viewer",
	}
	if body.RoleName != "" {
		u.RoleName = body.RoleName
	}
	if err := db.DB.Create(&u).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"id":       u.ID,
		"username": u.Username,
		"role":     u.RoleName,
	})
}

func handleLogin(c *gin.Context) {
	var body LoginReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var u user.User
	if err := db.DB.Where("username = ?", body.Username).First(&u).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if !CheckPassword(u.Password, body.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	token, err := GenerateToken(u.ID, u.Username, u.RoleName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"access_token": token, "token_type": "Bearer"})
}
