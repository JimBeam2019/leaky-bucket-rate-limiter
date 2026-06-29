package core

import (
	"errors"
	"leaky-bucket-rate-limiter/domain"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestAllowRequest1(t *testing.T) {
	rateLimiter := domain.CreateRateLimiter(5, 1.0)

	timeNow := time.Now()

	tests1 := []struct {
		name              string
		userId            string
		waitingTime       time.Duration
		expectedIsAllowed bool
		expectedBucket    domain.Bucket
		expectedError     error
	}{
		{
			name:              "Should return new bucket for user1",
			userId:            "user1",
			waitingTime:       time.Millisecond * 10,
			expectedIsAllowed: true,
			expectedBucket: domain.Bucket{
				Level:    1.0,
				Capacity: rateLimiter.Capacity,
				LeakRate: rateLimiter.LeakRate,
			},
			expectedError: nil,
		},
		{
			name:              "Should return new bucket for user2",
			userId:            "user2",
			waitingTime:       time.Millisecond * 20,
			expectedIsAllowed: true,
			expectedBucket: domain.Bucket{
				Level:    1.0,
				Capacity: rateLimiter.Capacity,
				LeakRate: rateLimiter.LeakRate,
			},
			expectedError: nil,
		},
		{
			name:              "Should return user1 bucket with level 2",
			userId:            "user1",
			waitingTime:       time.Millisecond * 30,
			expectedIsAllowed: true,
			expectedBucket: domain.Bucket{
				Level:    2.0,
				Capacity: rateLimiter.Capacity,
				LeakRate: rateLimiter.LeakRate,
			},
			expectedError: nil,
		},
		{
			name:              "Should return user1 bucket with level 3",
			userId:            "user1",
			waitingTime:       time.Millisecond * 40,
			expectedIsAllowed: true,
			expectedBucket: domain.Bucket{
				Level:    3.0,
				Capacity: rateLimiter.Capacity,
				LeakRate: rateLimiter.LeakRate,
			},
			expectedError: nil,
		},
		{
			name:              "Should return user1 bucket with level 2 after 2 seconds",
			userId:            "user1",
			waitingTime:       time.Second*2 + time.Millisecond*40,
			expectedIsAllowed: true,
			expectedBucket: domain.Bucket{
				Level:    2.0,
				Capacity: rateLimiter.Capacity,
				LeakRate: rateLimiter.LeakRate,
			},
			expectedError: nil,
		},
		{
			name:              "Should return user1 bucket with level 2 after backward 2 seconds",
			userId:            "user1",
			waitingTime:       time.Second*2 + time.Millisecond*30,
			expectedIsAllowed: true,
			expectedBucket: domain.Bucket{
				Level:    2.0,
				Capacity: rateLimiter.Capacity,
				LeakRate: rateLimiter.LeakRate,
			},
			expectedError: nil,
		},
		{
			name:              "Should return user2 bucket with level 1 after 2 seconds",
			userId:            "user2",
			waitingTime:       time.Second*2 + time.Millisecond*50,
			expectedIsAllowed: true,
			expectedBucket: domain.Bucket{
				Level:    1.0,
				Capacity: rateLimiter.Capacity,
				LeakRate: rateLimiter.LeakRate,
			},
			expectedError: nil,
		},
	}

	for _, tt := range tests1 {
		t.Run(tt.name, func(t *testing.T) {

			momentLater := timeNow.Add(tt.waitingTime)

			tt.expectedBucket.LastUpdatedAt = float64(momentLater.UnixMilli())

			isAllowed, limiter, err := AllowRequest(
				rateLimiter, tt.userId, float64(momentLater.UnixMilli()),
			)

			if isAllowed != tt.expectedIsAllowed {
				t.Errorf("\nExepcted: %v\nActual: %v\n", tt.expectedIsAllowed, isAllowed)
			}

			assert.Equal(t, tt.expectedBucket, limiter.Buckets[tt.userId])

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

func TestAllowRequest2(t *testing.T) {

	rateLimiter := domain.CreateRateLimiter(5, 1.0)

	timeNow := time.Now()

	tests2 := []struct {
		name              string
		userId            string
		waitingTime       time.Duration
		expectedIsAllowed bool
		expectedBucket    domain.Bucket
		expectedError     error
	}{
		{
			name:              "Should return new bucket for user1",
			userId:            "user1",
			waitingTime:       time.Millisecond * 10,
			expectedIsAllowed: true,
			expectedBucket: domain.Bucket{
				Level:    1.0,
				Capacity: rateLimiter.Capacity,
				LeakRate: rateLimiter.LeakRate,
			},
			expectedError: nil,
		},
		{
			name:              "Should return user1 bucket with level 2",
			userId:            "user1",
			waitingTime:       time.Millisecond * 20,
			expectedIsAllowed: true,
			expectedBucket: domain.Bucket{
				Level:    2.0,
				Capacity: rateLimiter.Capacity,
				LeakRate: rateLimiter.LeakRate,
			},
			expectedError: nil,
		},
		{
			name:              "Should return user1 bucket with level 3",
			userId:            "user1",
			waitingTime:       time.Millisecond * 30,
			expectedIsAllowed: true,
			expectedBucket: domain.Bucket{
				Level:    3.0,
				Capacity: rateLimiter.Capacity,
				LeakRate: rateLimiter.LeakRate,
			},
			expectedError: nil,
		},
		{
			name:              "Should return user1 bucket with level 4",
			userId:            "user1",
			waitingTime:       time.Millisecond * 40,
			expectedIsAllowed: true,
			expectedBucket: domain.Bucket{
				Level:    4.0,
				Capacity: rateLimiter.Capacity,
				LeakRate: rateLimiter.LeakRate,
			},
			expectedError: nil,
		},
		{
			name:              "Should return user1 bucket with level 5",
			userId:            "user1",
			waitingTime:       time.Millisecond * 50,
			expectedIsAllowed: true,
			expectedBucket: domain.Bucket{
				Level:    5.0,
				Capacity: rateLimiter.Capacity,
				LeakRate: rateLimiter.LeakRate,
			},
			expectedError: nil,
		},
		{
			name:              "Should return user1 bucket with level 5",
			userId:            "user1",
			waitingTime:       time.Millisecond * 60,
			expectedIsAllowed: false,
			expectedBucket: domain.Bucket{
				Level:    5.0,
				Capacity: rateLimiter.Capacity,
				LeakRate: rateLimiter.LeakRate,
			},
			expectedError: errors.New("bucket_capacity_exceeded"),
		},
		{
			name:              "Should return user1 bucket with level 3 after 3 seconds",
			userId:            "user1",
			waitingTime:       time.Second*3 + time.Millisecond*60,
			expectedIsAllowed: true,
			expectedBucket: domain.Bucket{
				Level:    3.0,
				Capacity: rateLimiter.Capacity,
				LeakRate: rateLimiter.LeakRate,
			},
			expectedError: nil,
		},
	}

	for _, tt := range tests2 {
		t.Run(tt.name, func(t *testing.T) {

			momentLater := timeNow.Add(tt.waitingTime)

			tt.expectedBucket.LastUpdatedAt = float64(momentLater.UnixMilli())

			isAllowed, limiter, err := AllowRequest(
				rateLimiter, tt.userId, float64(momentLater.UnixMilli()),
			)

			if isAllowed != tt.expectedIsAllowed {
				t.Errorf("\nExepcted: %v\nActual: %v\n", tt.expectedIsAllowed, isAllowed)
			}

			assert.Equal(t, tt.expectedBucket, limiter.Buckets[tt.userId])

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

func TestGetBucketState(t *testing.T) {
	rateLimiter := domain.CreateRateLimiter(5, 1.0)

	testUser := "user1"
	invalidUser := "user2"
	timeNow := time.Now()

	tests := []struct {
		name                  string
		userId                string
		allowRequestTimestamp int64
		callAllowRequest      bool
		expectedBucket        domain.Bucket
		expectedError         error
	}{
		{
			name:                  "Should return user1 bucket after creating new bucket for user1",
			userId:                testUser,
			allowRequestTimestamp: timeNow.Add(time.Millisecond * 10).UnixMilli(),
			callAllowRequest:      true,
			expectedBucket: domain.Bucket{
				Level:         1.0,
				Capacity:      rateLimiter.Capacity,
				LeakRate:      rateLimiter.LeakRate,
				LastUpdatedAt: float64(timeNow.Add(time.Millisecond * 10).UnixMilli()),
			},
			expectedError: nil,
		},
		{
			name:                  "Should return user1 bucket with level 1",
			userId:                testUser,
			allowRequestTimestamp: 0,
			callAllowRequest:      false,
			expectedBucket: domain.Bucket{
				Level:         1.0,
				Capacity:      rateLimiter.Capacity,
				LeakRate:      rateLimiter.LeakRate,
				LastUpdatedAt: float64(timeNow.Add(time.Millisecond * 10).UnixMilli()),
			},
			expectedError: nil,
		},
		{
			name:                  "Should return user1 bucket with level 2 after adding 1 unit",
			userId:                testUser,
			allowRequestTimestamp: timeNow.Add(time.Millisecond * 30).UnixMilli(),
			callAllowRequest:      true,
			expectedBucket: domain.Bucket{
				Level:         2.0,
				Capacity:      rateLimiter.Capacity,
				LeakRate:      rateLimiter.LeakRate,
				LastUpdatedAt: float64(timeNow.Add(time.Millisecond * 30).UnixMilli()),
			},
			expectedError: nil,
		},
		{
			name:                  "Should return Not Found error",
			userId:                invalidUser,
			allowRequestTimestamp: 0,
			callAllowRequest:      false,
			expectedBucket:        domain.Bucket{},
			expectedError:         errors.New("Not Found"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			if tt.callAllowRequest {
				_, _, err := AllowRequest(
					rateLimiter, tt.userId, float64(tt.allowRequestTimestamp),
				)
				if err != nil {
					t.Errorf("\nAllowRequest Error: %s\n", err.Error())
				}
			}

			time.Sleep(time.Millisecond * 10)

			bucketState, err := GetBucketState(rateLimiter, tt.userId)

			if bucketState != nil {
				assert.Equal(t, tt.expectedBucket, *bucketState)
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
