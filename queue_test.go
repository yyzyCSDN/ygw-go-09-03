package priorityview

import (
	"errors"
	"testing"
	"time"
)

func TestPriorityProjectionAndLease(t *testing.T) {
	q := NewQueue()
	now := time.Now()
	_ = q.Enqueue(QueueItem{ID: "low", Priority: 1, EnqueuedAt: now})
	_ = q.Enqueue(QueueItem{ID: "high", Priority: 9, EnqueuedAt: now.Add(time.Second)})
	view := q.Snapshot()
	if len(view) != 2 || view[0].ID != "high" {
		t.Fatalf("unexpected view %#v", view)
	}
	lease, err := q.LeaseNext("worker", now.Add(2*time.Second), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if lease.ItemID != "high" {
		t.Fatalf("leased %s", lease.ItemID)
	}
	if err := q.Acknowledge(lease.ID); err != nil {
		t.Fatal(err)
	}
}

func TestEmptyPeekReturnsQueueError(t *testing.T) {
	item, err := NewQueue().Peek(time.Now())
	if item != nil || !errors.Is(err, ErrEmptyQueue) {
		t.Fatalf("item=%#v err=%v", item, err)
	}
}
