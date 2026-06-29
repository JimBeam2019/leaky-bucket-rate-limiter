package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCalcLeakedLevel(t *testing.T) {
	timeNow := time.Now()

	tests := []struct {
		name            string
		Level           float64
		Capacity        int
		LeakRate        float64
		waitingTime     time.Duration
		expectedLevel   float64
		expectedElapsed float64
	}{
		{
			name:            "Should return level 4 from level 5 after 1 second",
			Level:           5.0,
			Capacity:        5,
			LeakRate:        1.0,
			waitingTime:     time.Second,
			expectedLevel:   4.0,
			expectedElapsed: 1000.0,
		},
		{
			name:            "Should return level 2 from level 5 after 3 seconds",
			Level:           5.0,
			Capacity:        5,
			LeakRate:        1.0,
			waitingTime:     time.Second * 3,
			expectedLevel:   2.0,
			expectedElapsed: 3000.0,
		},
		{
			name:            "Should return level 0 from level 1 after 3 seconds",
			Level:           1.0,
			Capacity:        5,
			LeakRate:        1.0,
			waitingTime:     time.Second * 3,
			expectedLevel:   0.0,
			expectedElapsed: 3000.0,
		},
		{
			name:            "Should return level 4 from level 4 after 0 seconds",
			Level:           4.0,
			Capacity:        5,
			LeakRate:        1.0,
			waitingTime:     0,
			expectedLevel:   4.0,
			expectedElapsed: 0.0,
		},
		{
			name:            "Should return level 3 from level 3 after backward 2 seconds",
			Level:           3.0,
			Capacity:        5,
			LeakRate:        1.0,
			waitingTime:     time.Second * -2,
			expectedLevel:   3.0,
			expectedElapsed: -2000.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			bucket := Bucket{
				Level:         tt.Level,
				Capacity:      tt.Capacity,
				LeakRate:      tt.LeakRate,
				LastUpdatedAt: float64(timeNow.UnixMilli()),
			}

			momentLater := timeNow.Add(tt.waitingTime)

			newLevel, elapsed := bucket.CalcLeakedLevel(float64(momentLater.UnixMilli()))

			assert.Equal(t, tt.expectedLevel, newLevel)

			assert.Equal(t, tt.expectedElapsed, elapsed)
		})
	}
}
