package api

import (
	"errors"
	"strings"
)

// # Evaluate User ID validation
func evalUserId(userId string) (string, error) {
	trimUserId := strings.TrimSpace(userId)

	// Must not be empty
	if len(trimUserId) == 0 {
		return "", errors.New("empty_user_id_found")
	}

	return trimUserId, nil
}

// # Evaluate timestamp validation
func evalTimestamp(timestamp float64) error {
	// Must be positive
	if timestamp <= 0 {
		return errors.New("invalid_timestamp")
	}

	return nil
}
