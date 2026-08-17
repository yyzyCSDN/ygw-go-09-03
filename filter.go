package priorityview

func FilterGroup(items []QueueItem, group string) []QueueItem {
	out := make([]QueueItem, 0)
	for _, item := range items {
		if group == "" || item.Group == group {
			out = append(out, item)
		}
	}
	return out
}
