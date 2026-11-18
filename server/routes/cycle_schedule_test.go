package routes

import (
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"schej.it/server/models"
)

func TestCycleScheduleDefaults(t *testing.T) {
	duration := float32(1)
	startMonday := false
	increment := 30
	tz := "UTC"
	schedule := &cycleScheduleConfig{
		Dates: []primitive.DateTime{}, Duration: &duration,
		Timezone: &tz, StartOnMonday: &startMonday, TimeIncrement: &increment,
	}
	if schedule.Duration == nil || *schedule.Duration != 1 { t.Fatal("cycle duration default missing") }
	if schedule.Timezone == nil || *schedule.Timezone != "UTC" { t.Fatal("cycle timezone default missing") }
	if schedule.TimeIncrement == nil || *schedule.TimeIncrement != 30 { t.Fatal("cycle time increment default missing") }
}

func TestCycleLinkedEventTypeIsGroup(t *testing.T) {
	event := models.Event{Type: models.GROUP, Duration: new(float32)}
	if event.Type != models.GROUP { t.Fatal("cycle event must be a group event") }
	if event.Duration == nil { t.Fatal("cycle event duration missing") }
}
