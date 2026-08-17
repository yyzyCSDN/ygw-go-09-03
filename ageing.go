package priorityview

import (
	"math"
	"time"
)

func EffectivePriority(item QueueItem, now time.Time, step time.Duration) int {
	if step <= 0 || now.Before(item.EnqueuedAt) {
		return item.Priority
	}
	return item.Priority + int(math.Round(float64(now.Sub(item.EnqueuedAt))/float64(step)))
}
