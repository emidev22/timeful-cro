package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Cycle is the top-level Kevin integration scheduling context.
// Its availability is stored on the linked Timeful Event; missions never own availability.
type Cycle struct {
	Id                    primitive.ObjectID `json:"_id" bson:"_id,omitempty"`
	ExternalId            string             `json:"externalId" bson:"externalId"`
	Name                  string             `json:"name" bson:"name"`
	Description           *string            `json:"description,omitempty" bson:"description,omitempty"`
	EventId               primitive.ObjectID `json:"eventId" bson:"eventId"`
	ParticipantDiscordIDs []string           `json:"participantDiscordIds" bson:"participantDiscordIds,omitempty"`
	Active                bool               `json:"active" bson:"active"`
	CreatorDiscordID      string             `json:"creatorDiscordId,omitempty" bson:"creatorDiscordId,omitempty"`
}

type Mission struct {
	Id                    primitive.ObjectID `json:"_id" bson:"_id,omitempty"`
	ExternalId            string             `json:"externalId" bson:"externalId"`
	CycleId               primitive.ObjectID `json:"cycleId" bson:"cycleId"`
	CycleExternalId       string             `json:"cycleExternalId" bson:"cycleExternalId"`
	Name                  string             `json:"name" bson:"name"`
	Description           *string            `json:"description,omitempty" bson:"description,omitempty"`
	ParticipantDiscordIDs []string           `json:"participantDiscordIds" bson:"participantDiscordIds,omitempty"`
	AssignedGMDiscordID   *string            `json:"assignedGmDiscordId,omitempty" bson:"assignedGmDiscordId,omitempty"`
	Active                bool               `json:"active" bson:"active"`
	Metadata              map[string]interface{} `json:"metadata,omitempty" bson:"metadata,omitempty"`
	CreatorDiscordID      string             `json:"creatorDiscordId" bson:"creatorDiscordId"`
}
