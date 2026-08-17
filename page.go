package priorityview

func Page(items []QueueItem, cursor string, limit int) ([]QueueItem, string, error) {
	ordered := PriorityView(items)
	start := 0
	if cursor != "" {
		found := false
		for i, item := range ordered {
			if item.ID == cursor {
				start = i + 1
				found = true
				break
			}
		}
		if !found {
			return nil, "", ErrInvalidCursor
		}
	}
	if limit <= 0 {
		return []QueueItem{}, "", nil
	}
	end := start + limit
	if end > len(ordered) {
		end = len(ordered)
	}
	page := append([]QueueItem(nil), ordered[start:end]...)
	next := ""
	if end < len(ordered) && len(page) > 0 {
		next = page[len(page)-1].ID
	}
	return page, next, nil
}
