package user

import (
	"strconv"
	"time"
)

type User struct {
	ID           int64
	Name         string
	Email        string
	PasswordHash string
	Role         string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Deleted      bool
	DeletedAt    *time.Time
}

type PublicUser struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	Role      string     `json:"role"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	Deleted   bool       `json:"deleted"`
	DeletedAt *time.Time `json:"deletedAt"`
}

func ToPublic(u User) PublicUser {
	return PublicUser{
		ID:        formatID(u.ID),
		Name:      u.Name,
		Email:     u.Email,
		Role:      u.Role,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
		Deleted:   u.Deleted,
		DeletedAt: u.DeletedAt,
	}
}

type UserUpdateInput struct {
	Name *string `json:"name,omitempty"`
	Role *string `json:"role,omitempty"`
}

type SelfUpdateInput struct {
	Name *string `json:"name,omitempty"`
}

func formatID(id int64) string {
	return strconv.FormatInt(id, 10)
}
