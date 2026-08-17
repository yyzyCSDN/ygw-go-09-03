package priorityview

import (
	"testing"
	"time"
)

func TestFilterPageAndAgeing(t *testing.T) {
	now := time.Now()
	items := []QueueItem{{ID: "a", Group: "mail", Priority: 3, EnqueuedAt: now.Add(-2 * time.Minute)}, {ID: "b", Group: "mail", Priority: 2, EnqueuedAt: now}, {ID: "c", Group: "image", Priority: 5, EnqueuedAt: now}}
	filtered := FilterGroup(items, "mail")
	page, next, err := Page(filtered, "", 1)
	if err != nil || len(page) != 1 || next != "a" {
		t.Fatalf("page=%#v next=%q err=%v", page, next, err)
	}
	if EffectivePriority(items[0], now, time.Minute) != 5 {
		t.Fatal("unexpected aged priority")
	}
}
