package main

import (
	"log"

	"github.com/hilmimarifin/go-user-api/internal/db"
	"github.com/hilmimarifin/go-user-api/internal/rbac"
	"github.com/hilmimarifin/go-user-api/internal/user"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	db.Connect()

	if err := db.DB.AutoMigrate(
		&user.User{},
		&rbac.Role{}, &rbac.Permission{}, &rbac.RolePermission{},
	); err != nil {
		log.Fatal(err)
	}

	seedRBAC()
}

func seedRBAC() {
	// permissions
	perms := []rbac.Permission{
		{Key: "users:read", Description: "Read user list and details"},
		{Key: "users:create", Description: "Create user"},
		{Key: "users:update", Description: "Update user"},
		{Key: "users:delete", Description: "Delete user"},
	}
	for _, p := range perms {
		db.DB.FirstOrCreate(&p, rbac.Permission{Key: p.Key})
	}

	// roles
	admin := rbac.Role{Name: "admin", Description: "All permissions"}
	editor := rbac.Role{Name: "editor", Description: "Create/Update/Read users"}
	viewer := rbac.Role{Name: "viewer", Description: "Read-only users"}

	db.DB.FirstOrCreate(&admin, rbac.Role{Name: "admin"})
	db.DB.FirstOrCreate(&editor, rbac.Role{Name: "editor"})
	db.DB.FirstOrCreate(&viewer, rbac.Role{Name: "viewer"})

	// attach permissions
	var pRead, pCreate, pUpdate, pDelete rbac.Permission
	db.DB.Where("key = ?", "users:read").First(&pRead)
	db.DB.Where("key = ?", "users:create").First(&pCreate)
	db.DB.Where("key = ?", "users:update").First(&pUpdate)
	db.DB.Where("key = ?", "users:delete").First(&pDelete)

	db.DB.Model(&admin).Association("Permissions").Replace([]rbac.Permission{pRead, pCreate, pUpdate, pDelete})
	db.DB.Model(&editor).Association("Permissions").Replace([]rbac.Permission{pRead, pCreate, pUpdate})
	db.DB.Model(&viewer).Association("Permissions").Replace([]rbac.Permission{pRead})
}
