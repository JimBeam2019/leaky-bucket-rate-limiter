package api

import (
	"encoding/json"
	"errors"
	"leaky-bucket-rate-limiter/domain"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

type AllowResponse struct {
	Allowed bool          `json:"allowed"`
	UserId  string        `json:"user_id"`
	Reason  string        `json:"reason,omitempty"`
	Bucket  domain.Bucket `json:"bucket"`
}

func TestPostAllowRequest(t *testing.T) {
	webRouter := InitRouter()

	router := webRouter.HandleBucketApi()

	timeNow := time.Now()

	tests := []struct {
		name            string
		newUserId       string
		timestamp       int64
		expectedCode    int
		expectedAllowed bool
		expectedUserId  string
		expectedReason  string
		expectedBucket  domain.Bucket
	}{
		{
			name:            "Should return a new bucket for user1",
			newUserId:       "user1",
			timestamp:       timeNow.Add(time.Millisecond * 10).UnixMilli(),
			expectedCode:    http.StatusOK,
			expectedAllowed: true,
			expectedUserId:  "user1",
			expectedReason:  "",
			expectedBucket: domain.Bucket{
				Level:         1.0,
				Capacity:      5,
				LeakRate:      1.0,
				LastUpdatedAt: float64(timeNow.Add(time.Millisecond * 10).UnixMilli()),
			},
		},
		{
			name:            "Should return a new bucket for user2",
			newUserId:       "user2",
			timestamp:       timeNow.Add(time.Millisecond * 15).UnixMilli(),
			expectedCode:    http.StatusOK,
			expectedAllowed: true,
			expectedUserId:  "user2",
			expectedReason:  "",
			expectedBucket: domain.Bucket{
				Level:         1.0,
				Capacity:      5,
				LeakRate:      1.0,
				LastUpdatedAt: float64(timeNow.Add(time.Millisecond * 15).UnixMilli()),
			},
		},
		{
			name:            "Should return user1 bucket with level 2",
			newUserId:       "user1",
			timestamp:       timeNow.Add(time.Millisecond * 20).UnixMilli(),
			expectedCode:    http.StatusOK,
			expectedAllowed: true,
			expectedUserId:  "user1",
			expectedReason:  "",
			expectedBucket: domain.Bucket{
				Level:         2.0,
				Capacity:      5,
				LeakRate:      1.0,
				LastUpdatedAt: float64(timeNow.Add(time.Millisecond * 20).UnixMilli()),
			},
		},
		{
			name:            "Should return user1 bucket with level 3",
			newUserId:       "user1",
			timestamp:       timeNow.Add(time.Millisecond * 30).UnixMilli(),
			expectedCode:    http.StatusOK,
			expectedAllowed: true,
			expectedUserId:  "user1",
			expectedReason:  "",
			expectedBucket: domain.Bucket{
				Level:         3.0,
				Capacity:      5,
				LeakRate:      1.0,
				LastUpdatedAt: float64(timeNow.Add(time.Millisecond * 30).UnixMilli()),
			},
		},
		{
			name:            "Should return user1 bucket with level 4",
			newUserId:       "user1",
			timestamp:       timeNow.Add(time.Millisecond * 40).UnixMilli(),
			expectedCode:    http.StatusOK,
			expectedAllowed: true,
			expectedUserId:  "user1",
			expectedReason:  "",
			expectedBucket: domain.Bucket{
				Level:         4.0,
				Capacity:      5,
				LeakRate:      1.0,
				LastUpdatedAt: float64(timeNow.Add(time.Millisecond * 40).UnixMilli()),
			},
		},
		{
			name:            "Should return user1 bucket with level 3 after 2 seconds",
			newUserId:       "user1",
			timestamp:       timeNow.Add(time.Second*2 + time.Millisecond*40).UnixMilli(),
			expectedCode:    http.StatusOK,
			expectedAllowed: true,
			expectedUserId:  "user1",
			expectedReason:  "",
			expectedBucket: domain.Bucket{
				Level:         3.0,
				Capacity:      5,
				LeakRate:      1.0,
				LastUpdatedAt: float64(timeNow.Add(time.Second*2 + time.Millisecond*40).UnixMilli()),
			},
		},
		{
			name:            "Should return user1 bucket with level 3 after backward 1 second",
			newUserId:       "user1",
			timestamp:       timeNow.Add(time.Second + time.Millisecond*40).UnixMilli(),
			expectedCode:    http.StatusOK,
			expectedAllowed: true,
			expectedUserId:  "user1",
			expectedReason:  "",
			expectedBucket: domain.Bucket{
				Level:         3.0,
				Capacity:      5,
				LeakRate:      1.0,
				LastUpdatedAt: float64(timeNow.Add(time.Second + time.Millisecond*40).UnixMilli()),
			},
		},
		{
			name:            "Should return bad request error for empty user_id",
			newUserId:       "",
			timestamp:       timeNow.Add(time.Millisecond * 10).UnixMilli(),
			expectedCode:    http.StatusBadRequest,
			expectedAllowed: false,
			expectedUserId:  "",
			expectedReason:  "",
			expectedBucket:  domain.Bucket{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.expectedBucket.LastUpdatedAt = float64(tt.timestamp)

			w := httptest.NewRecorder()

			newAllowReq := domain.UserBucketRequest{
				UserId:    tt.newUserId,
				Timestamp: float64(tt.timestamp),
			}
			allowReqJson, _ := json.Marshal(newAllowReq)
			req, _ := http.NewRequest(
				http.MethodPost, "/allow", strings.NewReader(string(allowReqJson)),
			)

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedCode, w.Code)

			if w.Code != http.StatusOK {
				return
			}

			var resAllowRequest AllowResponse

			err := json.Unmarshal(w.Body.Bytes(), &resAllowRequest)
			if err != nil {
				t.Errorf("\nError: %s\n", err.Error())
			}

			assert.Equal(t, tt.expectedAllowed, resAllowRequest.Allowed)

			assert.Equal(t, tt.expectedUserId, resAllowRequest.UserId)

			assert.Equal(t, tt.expectedBucket, resAllowRequest.Bucket)
		})
	}

}

type UserBucketResponse struct {
	UserId string        `json:"user_id"`
	Bucket domain.Bucket `json:"bucket"`
}

func TestGetUserBucket(t *testing.T) {
	webRouter := InitRouter()

	router := webRouter.HandleBucketApi()

	timeNow := time.Now()

	tests := []struct {
		name           string
		addNewUser     bool
		newUserId      string
		path           string
		expectedCode   int
		expectedBucket *domain.Bucket
		expectedError  error
	}{
		{
			name:           "Should return user not found",
			addNewUser:     false,
			newUserId:      "",
			path:           "/users/user1/bucket",
			expectedCode:   http.StatusNotFound,
			expectedBucket: nil,
			expectedError:  errors.New("Not Found"),
		},
		{
			name:         "Should return user1's bucket",
			addNewUser:   true,
			newUserId:    "user1",
			path:         "/users/user1/bucket",
			expectedCode: http.StatusOK,
			expectedBucket: &domain.Bucket{
				Level:         1.0,
				Capacity:      5,
				LeakRate:      1.0,
				LastUpdatedAt: float64(timeNow.UnixMilli()),
			},
			expectedError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.addNewUser {
				w1 := httptest.NewRecorder()

				newAllowReq := domain.UserBucketRequest{
					UserId:    tt.newUserId,
					Timestamp: float64(timeNow.UnixMilli()),
				}
				allowReqJson, _ := json.Marshal(newAllowReq)
				req, _ := http.NewRequest(
					http.MethodPost, "/allow", strings.NewReader(string(allowReqJson)),
				)

				router.ServeHTTP(w1, req)

				time.Sleep(time.Millisecond * 10)
			}

			w := httptest.NewRecorder()

			req, _ := http.NewRequest(http.MethodGet, tt.path, nil)

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedCode, w.Code)

			if w.Code != http.StatusOK {
				errRes := ErrorResponse{
					Error: tt.expectedError.Error(),
				}
				errJson, _ := json.Marshal(errRes)
				assert.Equal(t, string(errJson), w.Body.String())

				return
			}

			if tt.expectedBucket != nil {
				var resUserBucker UserBucketResponse

				if err := json.Unmarshal(w.Body.Bytes(), &resUserBucker); err != nil {
					t.Errorf("\nError: %s\n", err.Error())
				}

				assert.Equal(t, tt.newUserId, resUserBucker.UserId)

				assert.Equal(t, *tt.expectedBucket, resUserBucker.Bucket)
			}
		})
	}
}
