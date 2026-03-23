package client

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateUserID_ValidIDs(t *testing.T) {
	for id := 1; id <= 8; id++ {
		err := validateUserID(id)
		assert.NoError(t, err)
	}
}

func TestValidateUserID_InvalidIDs(t *testing.T) {
	invalidIDs := []int{0, -1, 9, 100}
	for _, id := range invalidIDs {
		err := validateUserID(id)
		assert.ErrorIs(t, err, ErrInvalidUserID)
	}
}
