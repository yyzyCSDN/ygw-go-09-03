package priorityview

import (
	"context"
	"time"
)

func WaitNext(ctx context.Context, queue *Queue, poll time.Duration) (*QueueItem, error) {
	// Honor the caller-supplied context: a cancelled or expired context must
	// terminate the wait promptly instead of polling forever. Previously the
	// context was overwritten with context.Background(), which is never
	// cancelled, so deadline-exceeded could never be returned.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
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
