package user

// UserResponse digunakan untuk mengirim data user ke client
// tanpa field sensitif seperti password
type UserResponse struct {
	ID       uint   `json:"id"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Username string `json:"username"`
}

// UserCreateRequest DTO untuk membuat user baru (API input)
type UserCreateRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Role     string `json:"role" binding:"required"`
}

// UserUpdateRequest DTO untuk update data user
type UserUpdateRequest struct {
	Email    string `json:"email,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	Role     string `json:"role,omitempty"`
}

// Mapper: convert User entity (gorm model) → UserResponse
func ToUserResponse(user User) UserResponse {
	return UserResponse{
		ID:       user.ID,
		Email:    user.Username,
		Role:     user.RoleName,
		Username: user.Username,
	}
}
