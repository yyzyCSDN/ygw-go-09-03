package priorityview

import "sort"

func PriorityView(items []QueueItem) []QueueItem {
	out := append([]QueueItem(nil), items...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Priority == out[j].Priority {
			return out[i].EnqueuedAt.Before(out[j].EnqueuedAt)
		}
		return out[i].Priority > out[j].Priority
	})
	return out
}
