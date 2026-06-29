package api

import (
	"errors"
	"testing"
)

func TestEvalUserId(t *testing.T) {
	tests := []struct {
		name           string
		userId         string
		expectedUserId string
		expectedError  error
	}{
		{
			name:           "Should return 'user1'",
			userId:         "user1",
			expectedUserId: "user1",
			expectedError:  nil,
		},
		{
			name:           "Should return 'user1' after trimming",
			userId:         "  user1  ",
			expectedUserId: "user1",
			expectedError:  nil,
		},
		{
			name:           "Should return error 'empty_user_id_found'",
			userId:         "",
			expectedUserId: "",
			expectedError:  errors.New("empty_user_id_found"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trimUserId, err := evalUserId(tt.userId)

			if tt.expectedUserId != trimUserId {
				t.Errorf("\nExepcted: %v\nActual: %v\n", tt.expectedUserId, trimUserId)
			}

			if !errors.Is(err, tt.expectedError) {
				if err != nil && tt.expectedError != nil {
					if err.Error() != tt.expectedError.Error() {
						t.Errorf("\nExepcted: %s\nActual: %s\n", tt.expectedError.Error(), err.Error())
					}
				} else {
					t.Errorf("\nExepcted: %v\nActual: %v\n", tt.expectedError, err)
				}
			}
		})
	}
}

func TestEvalTimestamp(t *testing.T) {
	tests := []struct {
		name          string
		timestamp     float64
		expectedError error
	}{
		{
			name:          "Should return no error",
			timestamp:     1710000000.0,
			expectedError: nil,
		},
		{
			name:          "Should return no error",
			timestamp:     0,
			expectedError: errors.New("invalid_timestamp"),
		},
		{
			name:          "Should return no error",
			timestamp:     -1710000000.0,
			expectedError: errors.New("invalid_timestamp"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := evalTimestamp(tt.timestamp)

			if !errors.Is(err, tt.expectedError) {
				if err != nil && tt.expectedError != nil {
					if err.Error() != tt.expectedError.Error() {
						t.Errorf("\nExepcted: %s\nActual: %s\n", tt.expectedError.Error(), err.Error())
					}
				} else {
					t.Errorf("\nExepcted: %v\nActual: %v\n", tt.expectedError, err)
				}
			}
		})
	}
}
