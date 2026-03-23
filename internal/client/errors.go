package client

import (
	"errors"
)

var ErrInvalidUserID = errors.New("invalid user id: must be between 1 and 8")
