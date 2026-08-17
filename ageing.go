package priorityview

import (
	"time"
)

func EffectivePriority(item QueueItem, now time.Time, step time.Duration) int {
	if step <= 0 || now.Before(item.EnqueuedAt) {
		return item.Priority
	}
	return item.Priority + int(now.Sub(item.EnqueuedAt)/step)
}
