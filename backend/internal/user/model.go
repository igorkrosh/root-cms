// Package user owns users, roles and permissions.
package user

import "github.com/google/uuid"

// User is an account that can hold roles in the admin panel.
type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	IsActive     bool
}
