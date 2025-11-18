package handler

import (
	"context"

	"github.com/alvinmatias69/gotemplate/internal/entity"
)

type userController interface {
	GetAll(context.Context) ([]entity.User, error)
	Get(context.Context, string) (entity.User, error)
	Create(context.Context, entity.CreateUserRequest) (entity.User, error)
}
