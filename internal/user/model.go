package user

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Email    string `gorm:"uniqueIndex;not null"`
	Username string `gorm:"uniqueIndex;not null"`
	Password string `gorm:"not null"`                  // hashed (bcrypt)
	RoleName string `gorm:"not null;default:'viewer'"` // refer ke rbac.Role.Name
}
