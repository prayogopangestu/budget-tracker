package valueobject

import (
	"errors"
)

// Role represents user roles in the system
type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

var (
	ErrInvalidRole = errors.New("invalid role")
)

// NewRole creates a new Role
func NewRole(r string) (Role, error) {
	switch Role(r) {
	case RoleUser, RoleAdmin:
		return Role(r), nil
	default:
		return "", ErrInvalidRole
	}
}

// String returns the string representation
func (r Role) String() string {
	return string(r)
}

// IsValid checks if the role is valid
func (r Role) IsValid() bool {
	return r == RoleUser || r == RoleAdmin
}

// IsAdmin checks if the role is admin
func (r Role) IsAdmin() bool {
	return r == RoleAdmin
}

// IsUser checks if the role is user
func (r Role) IsUser() bool {
	return r == RoleUser
}
