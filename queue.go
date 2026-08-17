package priorityview

import (
	"sync"
	"time"
)

type Queue struct {
	mu     sync.RWMutex
	items  map[string]QueueItem
	leases map[string]Lease
}

func NewQueue() *Queue {
	return &Queue{items: make(map[string]QueueItem), leases: make(map[string]Lease)}
}
func (q *Queue) Enqueue(item QueueItem) error {
	if !item.Valid() {
		return ErrInvalidItem
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if _, ok := q.items[item.ID]; ok {
		return ErrDuplicateItem
	}
	if item.EnqueuedAt.IsZero() {
		item.EnqueuedAt = time.Now()
	}
	q.items[item.ID] = item
	return nil
}
func (q *Queue) Snapshot() []QueueItem {
	q.mu.RLock()
	defer q.mu.RUnlock()
	out := make([]QueueItem, 0, len(q.items))
	for _, item := range q.items {
		out = append(out, item)
	}
	return PriorityView(out)
}
func (q *Queue) Peek(now time.Time) (*QueueItem, error) {
	for _, item := range q.Snapshot() {
		if item.ReadyAt.IsZero() || !item.ReadyAt.After(now) {
			copy := item
			return &copy, nil
		}
	}
	// No ready item: signal "no task currently available" so callers can
	// distinguish an idle queue from a real result instead of dereferencing
	// a nil item and panicking on its ID.
	return nil, ErrEmptyQueue
}
