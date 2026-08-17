package priorityview

import "time"

func EnqueueBatch(queue *Queue, items []QueueItem) error {
	queue.mu.Lock()
	defer queue.mu.Unlock()
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		if !item.Valid() {
			return ErrInvalidItem
		}
		if _, exists := queue.items[item.ID]; exists {
			return ErrDuplicateItem
		}
		if _, exists := seen[item.ID]; exists {
			return ErrDuplicateItem
		}
		seen[item.ID] = struct{}{}
	}
	now := time.Now()
	for _, item := range items {
		if item.EnqueuedAt.IsZero() {
			item.EnqueuedAt = now
		}
		queue.items[item.ID] = item
	}
	return nil
}
