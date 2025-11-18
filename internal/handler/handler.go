package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/alvinmatias69/gotemplate/internal/config"
	"github.com/alvinmatias69/gotemplate/internal/constants"
	"github.com/alvinmatias69/gotemplate/internal/entity"
)

type Handler struct {
	userController userController
	config         config.Base
}

func New(config config.Base, userController userController) *Handler {
	return &Handler{
		userController: userController,
		config:         config,
	}
}

func (h *Handler) GetAllUsers(res http.ResponseWriter, req *http.Request) {
	ctx, cancelCtx := context.WithTimeout(req.Context(), time.Duration(h.config.DefaultTimeoutSeconds)*time.Second)
	defer cancelCtx()

	users, err := h.userController.GetAll(ctx)
	if err != nil {
		res.WriteHeader(http.StatusInternalServerError)
		res.Write([]byte("error please try again"))
		return
	}

	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode(users)
}

func (h *Handler) GetUser(res http.ResponseWriter, req *http.Request) {
	ctx, cancelCtx := context.WithTimeout(req.Context(), time.Duration(h.config.DefaultTimeoutSeconds)*time.Second)
	defer cancelCtx()

	user, err := h.userController.Get(ctx, req.PathValue("username"))
	if errors.Is(err, constants.UserNotFound) {
		res.WriteHeader(http.StatusNotFound)
		res.Write([]byte("User not found"))
		return
	}

	if err != nil {
		res.WriteHeader(http.StatusInternalServerError)
		res.Write([]byte("error please try again"))
		return
	}

	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode(user)
}

func (h *Handler) CreateUser(res http.ResponseWriter, req *http.Request) {
	ctx, cancelCtx := context.WithTimeout(req.Context(), time.Duration(h.config.DefaultTimeoutSeconds)*time.Second)
	defer cancelCtx()

	var requestBody entity.CreateUserRequest
	err := json.NewDecoder(req.Body).Decode(&requestBody)
	if err != nil {
		res.WriteHeader(http.StatusBadRequest)
		res.Write([]byte("Invalid request body"))
		return
	}

	user, err := h.userController.Create(ctx, requestBody)
	if errors.Is(err, constants.UserExists) {
		res.WriteHeader(http.StatusConflict)
		res.Write([]byte("Username already exists"))
		return
	}

	if err != nil {
		res.WriteHeader(http.StatusInternalServerError)
		res.Write([]byte("error please try again"))
		return
	}

	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode(user)
}
