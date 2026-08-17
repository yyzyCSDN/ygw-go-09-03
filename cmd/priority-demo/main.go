package main

import (
	priority "example.com/ygw-go-09-03"
	"fmt"
	"time"
)

func main() {
	q := priority.NewQueue()
	now := time.Now()
	_ = priority.EnqueueBatch(q, []priority.QueueItem{{ID: "thumbnail", Group: "image", Priority: 4, EnqueuedAt: now}, {ID: "receipt", Group: "mail", Priority: 8, EnqueuedAt: now}})
	lease, err := q.LeaseNext("worker-1", now, time.Minute)
	if err != nil {
		panic(err)
	}
	fmt.Printf("leased %s from %d queued items\n", lease.ItemID, len(q.Snapshot())+1)
}
