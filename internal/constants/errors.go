package constants

import "errors"

var (
	UserNotFound = errors.New("User not found")
	UserExists   = errors.New("User already exists")
)
