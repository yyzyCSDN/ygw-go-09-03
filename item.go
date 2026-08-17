package priorityview

import "time"

type QueueItem struct {
	ID         string    `json:"id"`
	Group      string    `json:"group"`
	Priority   int       `json:"priority"`
	Payload    string    `json:"payload"`
	EnqueuedAt time.Time `json:"enqueued_at"`
	ReadyAt    time.Time `json:"ready_at"`
}

func (i QueueItem) Valid() bool { return i.ID != "" && i.Priority >= 0 }
