package domain

import (
	"math"
)

type UserBucketRequest struct {
	UserId    string  `json:"user_id"`
	Timestamp float64 `json:"timestamp"`
}

type Bucket struct {
	Level         float64 `json:"level"`
	Capacity      int     `json:"capacity"`
	LeakRate      float64 `json:"leak_rate"`
	LastUpdatedAt float64 `json:"last_updated_at"`
}

// # Calculate bucket leaked level
//   - Check if the current timestamp is backward
//   - Calculate the new level
func (bucket Bucket) CalcLeakedLevel(curTimestamp float64) (float64, float64) {
	elapsed := (curTimestamp - bucket.LastUpdatedAt)
	// The current timestamp is backward
	if elapsed <= 0 {
		return bucket.Level, elapsed
	}

	// Calculate the new level
	leaked := math.Floor(elapsed*0.001) * float64(bucket.LeakRate)
	level := bucket.Level - leaked

	return max(level, 0), elapsed
}
