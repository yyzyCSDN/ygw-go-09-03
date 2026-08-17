package priorityview

import (
	"encoding/json"
	"fmt"
)

func DecodeItems(data []byte) ([]QueueItem, error) {
	var items []QueueItem
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidDocument, err)
	}
	for _, item := range items {
		if !item.Valid() {
			return nil, ErrInvalidItem
		}
	}
	return items, nil
}
func EncodeItems(items []QueueItem) ([]byte, error) {
	if items == nil {
		items = []QueueItem{}
	}
	return json.Marshal(items)
}
