package priorityview

func EnqueueBatch(queue *Queue, items []QueueItem) error {
	for _, item := range items {
		if err := queue.Enqueue(item); err != nil {
			return err
		}
	}
	return nil
}
