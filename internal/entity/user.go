package entity

import "time"

type Role string

const (
	RoleAdmin Role = "admin"
	RoleWarehouseStaff Role = "warehouse_staff"
	RoleManager Role = "manager"
)

type User struct {
	ID string `db:"id"`
	Name string `db:"name"`
	Email string `db:"email"`
	Password string `db:"password"`
	Role Role `db:"role"`
	IsActive bool `db:"is_active"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

type UserResponse struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Email string `json:"email"`
	Role Role `json:"role"`
	IsActive bool `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID: u.ID,
		Name: u.Name,
		Email: u.Email,
		Role: u.Role,
		IsActive: u.IsActive,
		CreatedAt: u.CreatedAt,
	}
}

func (u *User) HasPermission(roles ...Role) bool {
	for _, role := range roles {
		if u.Role == role {
			return true
		}
	}
	return false
}