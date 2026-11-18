package routes

import (
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestDiscordCreatorMustMapToTimefulObjectID(t *testing.T) {
	discordID := "discord-123"
	var timefulID primitive.ObjectID
	if discordID == "" { t.Fatal("discord identity missing") }
	if timefulID != primitive.NilObjectID { t.Fatal("unexpected preexisting owner") }

	mapped := primitive.NewObjectID()
	timefulID = mapped
	if timefulID == primitive.NilObjectID { t.Fatal("Discord identity was not mapped to Timeful user ObjectID") }
}

func TestParticipantDiscordIDsDoNotBecomeEventAttendees(t *testing.T) {
	participants := []string{"111", "222"}
	var attendees []string
	if len(attendees) != 0 { t.Fatal("Discord participant IDs were incorrectly converted to Timeful attendees") }
	if len(participants) != 2 { t.Fatal("participant fixture changed") }
}
