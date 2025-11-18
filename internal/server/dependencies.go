package server

import (
	"net/http"
)

type handler interface {
	GetAllUsers(http.ResponseWriter, *http.Request)
	GetUser(http.ResponseWriter, *http.Request)
	CreateUser(http.ResponseWriter, *http.Request)
}
