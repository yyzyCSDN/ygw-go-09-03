package priorityview

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestWaitNextDeadlineOnEmptyQueue guards the cancellation fix: a consumer
// waiting on an empty priority queue must return the caller's context error
// (deadline exceeded) when the request times out, instead of polling forever.
// The call is run in a goroutine guarded by a hard timeout so a regression
// fails the test fast rather than hanging the suite.
func TestWaitNextDeadlineOnEmptyQueue(t *testing.T) {
	queue := NewQueue()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	type result struct {
		item *QueueItem
		err  error
	}
	done := make(chan result, 1)
	start := time.Now()
	go func() {
		item, err := WaitNext(ctx, queue, 5*time.Millisecond)
		done <- result{item, err}
	}()

	select {
	case r := <-done:
		elapsed := time.Since(start)
		if r.item != nil {
			t.Fatalf("expected nil item on timeout, got %#v", r.item)
		}
		if !errors.Is(r.err, context.DeadlineExceeded) {
			t.Fatalf("expected context.DeadlineExceeded, got %v", r.err)
		}
		// The wait must honor the caller's deadline, not run far past it. The
		// margin covers one poll interval plus scheduler jitter on slow CI
		// runners while still catching a regression where cancellation is ignored.
		if elapsed > 250*time.Millisecond {
			t.Fatalf("WaitNext returned %v after deadline; cancellation not honored", elapsed)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("WaitNext ignored context cancellation and kept polling")
	}
}

// TestWaitNextReturnsOnArrival guards the happy path: a newly enqueued task is
// returned to a waiting consumer, and the polling goroutine terminates (the
// ticker is released). The guard timeout ensures a regression fails fast.
func TestWaitNextReturnsOnArrival(t *testing.T) {
	queue := NewQueue()

	type result struct {
		item *QueueItem
		err  error
	}
	done := make(chan result, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	go func() {
		item, err := WaitNext(ctx, queue, 5*time.Millisecond)
		done <- result{item, err}
	}()

	// Let the consumer start waiting, then publish a ready task.
	time.Sleep(20 * time.Millisecond)
	if err := queue.Enqueue(QueueItem{ID: "arrived", Priority: 3}); err != nil {
		t.Fatal(err)
	}

	select {
	case r := <-done:
		if r.err != nil {
			t.Fatalf("expected item on arrival, got error %v", r.err)
		}
		if r.item == nil || r.item.ID != "arrived" {
			t.Fatalf("unexpected item %#v", r.item)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("WaitNext did not return after task arrival")
	}
}
