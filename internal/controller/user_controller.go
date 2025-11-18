package controller

import (
	"context"
	"strings"

	"github.com/alvinmatias69/gotemplate/internal/entity"
)

type UserController struct {
	userRepository userRepository
}

func NewUserController(userRepository userRepository) *UserController {
	return &UserController{
		userRepository: userRepository,
	}
}

func (c *UserController) GetAll(ctx context.Context) ([]entity.User, error) {
	return c.userRepository.Get(ctx)
}

func (c *UserController) Get(ctx context.Context, username string) (entity.User, error) {
	return c.userRepository.GetByUsername(ctx, strings.ToUpper(username))
}

func (c *UserController) Create(ctx context.Context, username entity.CreateUserRequest) (entity.User, error) {
	return c.userRepository.Create(ctx, strings.ToUpper(strings.ToValidUTF8(username.Username, "")))
}
