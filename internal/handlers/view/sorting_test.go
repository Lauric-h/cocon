package view

import (
	"cocon/internal/models"
	"testing"
	"time"
)

func TestSortEventsByStart(t *testing.T) {
	late := time.Date(2026, 11, 27, 17, 0, 0, 0, time.UTC)
	early := late.Add(-2 * time.Hour)
	events := []models.Event{
		{Title: "Tard", Start: late},
		{Title: "Tôt", Start: early},
	}

	sortEventsByStart(events)

	if events[0].Title != "Tôt" || events[1].Title != "Tard" {
		t.Fatalf("events not sorted by start: %#v", events)
	}
}
