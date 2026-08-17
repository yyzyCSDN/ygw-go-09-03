package priorityview

import "time"

// EnqueueBatch inserts every item in items into queue as a single atomic
// operation: either the whole batch is applied or none of it is. If any item
// fails validation (invalid item, a duplicate of an item already in the queue,
// or a duplicate of another item within the same batch), the queue is left
// untouched and the corresponding error is returned.
//
// For a batch that is applied, the per-item behaviour matches Enqueue: items
// with a zero EnqueuedAt are stamped with the current time in the order they
// appear, and the relative ordering of the batch is preserved.
func EnqueueBatch(queue *Queue, items []QueueItem) error {
	// Validity is a pure check of the item itself, so validate the whole batch
	// up front before touching any shared state.
	for _, item := range items {
		if !item.Valid() {
			return ErrInvalidItem
		}
	}

	queue.mu.Lock()
	defer queue.mu.Unlock()

	// Verify every item under a single lock: each must be absent from the queue
	// and from the rest of the batch. Doing this in a separate pass before any
	// write is what makes the batch atomic.
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		if _, ok := queue.items[item.ID]; ok {
			return ErrDuplicateItem
		}
		if _, ok := seen[item.ID]; ok {
			return ErrDuplicateItem
		}
		seen[item.ID] = struct{}{}
	}

	// All checks passed, so commit every item. Stamping EnqueuedAt here, in
	// order, keeps the enqueue-time behaviour of a valid batch unchanged.
	for _, item := range items {
		if item.EnqueuedAt.IsZero() {
			item.EnqueuedAt = time.Now()
		}
		queue.items[item.ID] = item
	}
	return nil
}
