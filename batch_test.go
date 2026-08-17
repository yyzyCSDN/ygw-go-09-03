package priorityview

import (
	"errors"
	"testing"
	"time"
)

// TestEnqueueBatchLaterStageFailure verifies that when a later item in a batch
// fails validation, the whole batch is rejected and nothing is written. This is
// the regression for the partial-write bug where the leading new item was left
// behind in the queue after a duplicate further on aborted the batch.
func TestEnqueueBatchLaterStageFailure(t *testing.T) {
	t.Run("duplicate of existing item aborts whole batch", func(t *testing.T) {
		q := NewQueue()
		if err := q.Enqueue(QueueItem{ID: "existing", Priority: 1}); err != nil {
			t.Fatalf("seed enqueue: %v", err)
		}

		batch := []QueueItem{
			{ID: "newA", Priority: 5},
			{ID: "existing", Priority: 5}, // already queued -> fails the batch
		}
		err := EnqueueBatch(q, batch)
		if !errors.Is(err, ErrDuplicateItem) {
			t.Fatalf("want ErrDuplicateItem, got %v", err)
		}

		// The leading new item must not have been left behind.
		snap := q.Snapshot()
		if len(snap) != 1 || snap[0].ID != "existing" {
			t.Fatalf("batch should be fully rolled back, got %#v", snap)
		}

		// The queue must still be usable: enqueuing newA on its own now works,
		// proving no partial state was leaked from the failed batch.
		if err := q.Enqueue(QueueItem{ID: "newA", Priority: 5}); err != nil {
			t.Fatalf("enqueue after failed batch: %v", err)
		}
		if got := len(q.Snapshot()); got != 2 {
			t.Fatalf("want 2 items after recovery enqueue, got %d", got)
		}
	})

	t.Run("duplicate within the batch aborts whole batch", func(t *testing.T) {
		q := NewQueue()
		batch := []QueueItem{
			{ID: "dup", Priority: 5},
			{ID: "fresh", Priority: 5},
			{ID: "dup", Priority: 5}, // repeats an earlier batch member
		}
		err := EnqueueBatch(q, batch)
		if !errors.Is(err, ErrDuplicateItem) {
			t.Fatalf("want ErrDuplicateItem, got %v", err)
		}
		if got := len(q.Snapshot()); got != 0 {
			t.Fatalf("batch should be fully rolled back, got %d items", got)
		}
	})

	t.Run("invalid item aborts whole batch", func(t *testing.T) {
		q := NewQueue()
		batch := []QueueItem{
			{ID: "good", Priority: 5},
			{ID: "", Priority: 5}, // invalid id
		}
		err := EnqueueBatch(q, batch)
		if !errors.Is(err, ErrInvalidItem) {
			t.Fatalf("want ErrInvalidItem, got %v", err)
		}
		if got := len(q.Snapshot()); got != 0 {
			t.Fatalf("batch should be fully rolled back, got %d items", got)
		}
	})
}

// TestEnqueueBatchValid verifies that an all-valid batch is applied in full,
// preserving priority ordering and the enqueue-time behaviour: items with a
// zero EnqueuedAt are stamped with the current time, while an explicit
// EnqueuedAt is preserved untouched.
func TestEnqueueBatchValid(t *testing.T) {
	q := NewQueue()
	preserved := time.Now().Add(-time.Hour)
	batch := []QueueItem{
		{ID: "a", Priority: 1},                // zero EnqueuedAt -> stamped
		{ID: "b", Priority: 9},                // zero EnqueuedAt -> stamped
		{ID: "c", Priority: 5, EnqueuedAt: preserved}, // explicit -> preserved
	}

	before := time.Now()
	if err := EnqueueBatch(q, batch); err != nil {
		t.Fatalf("EnqueueBatch: %v", err)
	}
	after := time.Now()

	snap := q.Snapshot()
	if len(snap) != 3 {
		t.Fatalf("want 3 items, got %d (%#v)", len(snap), snap)
	}

	// Ordering is by priority descending: b(9), c(5), a(1).
	wantOrder := []string{"b", "c", "a"}
	for i, want := range wantOrder {
		if snap[i].ID != want {
			t.Fatalf("position %d: want %s, got %s (full=%#v)", i, want, snap[i].ID, snap)
		}
	}

	byID := make(map[string]QueueItem, len(snap))
	for _, it := range snap {
		byID[it.ID] = it
	}

	// Stamped items fall within the enqueue window and are non-zero.
	for _, id := range []string{"a", "b"} {
		got := byID[id].EnqueuedAt
		if got.IsZero() {
			t.Fatalf("item %s should have a stamped EnqueuedAt", id)
		}
		if got.Before(before) || got.After(after) {
			t.Fatalf("item %s EnqueuedAt %v outside [%v, %v]", id, got, before, after)
		}
	}

	// Explicit EnqueuedAt is preserved.
	if got := byID["c"].EnqueuedAt; !got.Equal(preserved) {
		t.Fatalf("item c EnqueuedAt: want %v, got %v", preserved, got)
	}
}
