package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSetBucket(t *testing.T) {
	rateLimiter := CreateRateLimiter(5, 1.0)

	timeNow := time.Now()

	bucket := Bucket{
		Level:         1.0,
		Capacity:      rateLimiter.Capacity,
		LeakRate:      rateLimiter.LeakRate,
		LastUpdatedAt: float64(timeNow.UnixMilli()),
	}

	userId := "user1"

	t.Run("New User Bucket", func(t *testing.T) {
		bucket = rateLimiter.SetBucket(userId, bucket)

		bucket, ok := rateLimiter.Buckets[userId]
		if !ok {
			t.Errorf("\nBucket %s not found!", userId)
		}

		expectedBucket := Bucket{
			Level:         1.0,
			Capacity:      rateLimiter.Capacity,
			LeakRate:      rateLimiter.LeakRate,
			LastUpdatedAt: float64(timeNow.UnixMilli()),
		}

		assert.Equal(t, expectedBucket, bucket)
	})

	t.Run("Update User Bucket", func(t *testing.T) {
		oneSecondLater := timeNow.Add(time.Second)

		bucket.Level += 1
		bucket.LastUpdatedAt = float64(oneSecondLater.UnixMilli())

		bucket = rateLimiter.SetBucket(userId, bucket)

		expectedBucket := Bucket{
			Level:         2.0,
			Capacity:      rateLimiter.Capacity,
			LeakRate:      rateLimiter.LeakRate,
			LastUpdatedAt: float64(oneSecondLater.UnixMilli()),
		}

		assert.Equal(t, expectedBucket, bucket)
	})

	t.Run("Update User Bucket", func(t *testing.T) {
		oneSecondLater := timeNow.Add(time.Second * 2)

		bucket.Level += 1
		bucket.LastUpdatedAt = float64(oneSecondLater.UnixMilli())

		bucket = rateLimiter.SetBucket(userId, bucket)

		expectedBucket := Bucket{
			Level:         3.0,
			Capacity:      rateLimiter.Capacity,
			LeakRate:      rateLimiter.LeakRate,
			LastUpdatedAt: float64(oneSecondLater.UnixMilli()),
		}

		assert.Equal(t, expectedBucket, bucket)
	})

}
