package priorityview

import (
	"fmt"
	"time"
)

type Lease struct {
	ID, ItemID, Worker string
	ExpiresAt          time.Time
}

func (q *Queue) LeaseNext(worker string, now time.Time, ttl time.Duration) (Lease, error) {
	item, err := q.Peek(now)
	if err != nil {
		return Lease{}, err
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if _, ok := q.items[item.ID]; !ok {
		return Lease{}, ErrEmptyQueue
	}
	delete(q.items, item.ID)
	lease := Lease{ID: fmt.Sprintf("%s-%d", item.ID, now.UnixNano()), ItemID: item.ID, Worker: worker, ExpiresAt: now.Add(ttl)}
	q.leases[lease.ID] = lease
	return lease, nil
}
func (q *Queue) Acknowledge(id string) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if _, ok := q.leases[id]; !ok {
		return ErrLeaseNotFound
	}
	delete(q.leases, id)
	return nil
}
