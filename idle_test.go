package priorityview

import (
	"errors"
	"testing"
	"time"
)

// TestPeekEmptyQueueReturnsNoReadyError covers the first idle scenario: the
// queue holds no items at all. Peek must surface a distinguishable error so
// callers can tell there is no task instead of receiving (nil, nil) and
// panicking when they read the task ID.
func TestPeekEmptyQueueReturnsNoReadyError(t *testing.T) {
	q := NewQueue()
	now := time.Now()

	item, err := q.Peek(now)
	if !errors.Is(err, ErrEmptyQueue) {
		t.Fatalf("expected ErrEmptyQueue on empty queue, got err=%v item=%#v", err, item)
	}
	if item != nil {
		t.Fatalf("expected nil item on empty queue, got %#v", item)
	}

	// The worker path (LeaseNext) must not panic on an empty queue; it must
	// return a zero lease and the same sentinel error.
	lease, lerr := q.LeaseNext("worker", now, time.Minute)
	if !errors.Is(lerr, ErrEmptyQueue) {
		t.Fatalf("expected LeaseNext to return ErrEmptyQueue on empty queue, got err=%v lease=%#v", lerr, lease)
	}
	if lease != (Lease{}) {
		t.Fatalf("expected zero lease on empty queue, got %#v", lease)
	}
}

// TestPeekOnlyDelayedTasksReturnsNoReadyError covers the second idle scenario:
// items exist but none are ready yet (ReadyAt is in the future). The same
// "no ready item" semantics must apply, and once the delay elapses normal
// priority selection must resume.
func TestPeekOnlyDelayedTasksReturnsNoReadyError(t *testing.T) {
	q := NewQueue()
	now := time.Now()

	// Two items, both delayed into the future. They are not ready at `now`.
	if err := q.Enqueue(QueueItem{ID: "high-later", Priority: 9, EnqueuedAt: now, ReadyAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := q.Enqueue(QueueItem{ID: "low-later", Priority: 1, EnqueuedAt: now, ReadyAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	// Idle: nothing ready, so callers must be able to identify "no task".
	item, err := q.Peek(now)
	if !errors.Is(err, ErrEmptyQueue) {
		t.Fatalf("expected ErrEmptyQueue when only delayed tasks, got err=%v item=%#v", err, item)
	}
	if item != nil {
		t.Fatalf("expected nil item when only delayed tasks, got %#v", item)
	}
	lease, lerr := q.LeaseNext("worker", now, time.Minute)
	if !errors.Is(lerr, ErrEmptyQueue) {
		t.Fatalf("expected LeaseNext to return ErrEmptyQueue when only delayed tasks, got err=%v lease=%#v", lerr, lease)
	}
	if lease != (Lease{}) {
		t.Fatalf("expected zero lease when only delayed tasks, got %#v", lease)
	}

	// Once the delay elapses, items become ready and normal priority selection
	// is preserved (higher priority wins).
	ready := now.Add(time.Hour)
	item, err = q.Peek(ready)
	if err != nil {
		t.Fatalf("expected ready item after delay, got err=%v", err)
	}
	if item == nil || item.ID != "high-later" {
		t.Fatalf("expected high-later item after delay, got %#v", item)
	}
	lease, lerr = q.LeaseNext("worker", ready, time.Minute)
	if lerr != nil {
		t.Fatalf("expected successful lease after delay, got err=%v", lerr)
	}
	if lease.ItemID != "high-later" {
		t.Fatalf("expected to lease high-later after delay, got %s", lease.ItemID)
	}
}
