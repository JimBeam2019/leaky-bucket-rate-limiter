package domain

type RateLimiter struct {
	Capacity int
	LeakRate float64
	Buckets  map[string]Bucket
}

func CreateRateLimiter(capacity int, leakRate float64) *RateLimiter {
	buckets := make(map[string]Bucket)

	return &RateLimiter{
		Capacity: capacity,
		LeakRate: leakRate,
		Buckets:  buckets,
	}
}

// # Set Bucket
func (rl *RateLimiter) SetBucket(
	userId string, bucket Bucket,
) Bucket {

	rl.Buckets[userId] = bucket

	return bucket
}
