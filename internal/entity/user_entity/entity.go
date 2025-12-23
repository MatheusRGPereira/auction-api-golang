package user_entity

import (
	"context"
	"github/MatheusRGPereira/fullcycle-auction-go/internal/internal_error"
)

type User struct {
	ID   string
	Name string
}

type UserRepositoryinterface interface {
	FindUserByID(ctx context.Context, userID string) (*User, *internal_error.InternalError)
}
