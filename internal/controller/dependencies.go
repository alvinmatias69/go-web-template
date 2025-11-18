package controller

import (
	"context"

	"github.com/alvinmatias69/gotemplate/internal/entity"
)

type userRepository interface {
	Get(context.Context) ([]entity.User, error)
	GetByUsername(context.Context, string) (entity.User, error)
	Create(context.Context, string) (entity.User, error)
}
