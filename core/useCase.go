package core

import (
	"errors"
	"leaky-bucket-rate-limiter/domain"
)

// # Handles Allow request
//   - Add a new bucket if the user ID not found in rate limiter.
//   - Add 1 unit to the existing bucter level.
func AllowRequest(
	limiter *domain.RateLimiter,
	userId string,
	timestamp float64,
) (bool, domain.RateLimiter, error) {

	var (
		capacity                    int
		curLevel, elapsed, leakRate float64
	)

	bucket, ok := limiter.Buckets[userId]
	if !ok {
		// New Bucket
		curLevel, elapsed = 1, 0
		capacity = limiter.Capacity
		leakRate = limiter.LeakRate
	} else {
		curLevel, elapsed = bucket.CalcLeakedLevel(timestamp)
		capacity = bucket.Capacity
		leakRate = bucket.LeakRate
	}

	newBucket := domain.Bucket{
		Level:         curLevel,
		Capacity:      capacity,
		LeakRate:      leakRate,
		LastUpdatedAt: timestamp,
	}

	// No adding 1 unit for backward timestamps or new bucket
	if elapsed <= 0 {
		newBucket = limiter.SetBucket(userId, newBucket)

		return true, *limiter, nil
	}

	newLevel := curLevel + 1

	// No adding 1 unit when bucket capacity is met
	if newLevel > float64(limiter.Capacity) {
		newBucket = limiter.SetBucket(userId, newBucket)

		return false, *limiter, errors.New("bucket_capacity_exceeded")
	}

	newBucket.Level = newLevel

	newBucket = limiter.SetBucket(userId, newBucket)

	return true, *limiter, nil
}

// # Handles Get Bucket State
//   - Find user bucket in global rate limiter by user ID.
func GetBucketState(
	limiter *domain.RateLimiter,
	userId string,
) (*domain.Bucket, error) {

	if bucket, ok := limiter.Buckets[userId]; ok {
		return &bucket, nil
	}

	return nil, errors.New("Not Found")
}
