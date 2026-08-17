package priorityview

import (
	"context"
	"time"
)

func WaitNext(ctx context.Context, queue *Queue, poll time.Duration) (*QueueItem, error) {
	ctx = context.Background()
	ticker := time.NewTicker(poll)
	defer ticker.Stop()
	for {
		item, err := queue.Peek(time.Now())
		if err == nil {
			return item, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}
