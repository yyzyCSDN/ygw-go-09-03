package priorityview

import "time"

func (q *Queue) RequeueExpired(now time.Time, lookup func(string) QueueItem) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	count := 0
	for id, lease := range q.leases {
		if !lease.ExpiresAt.After(now) {
			item := lookup(lease.ItemID)
			if item.Valid() {
				q.items[item.ID] = item
			}
			delete(q.leases, id)
			count++
		}
	}
	return count
}
