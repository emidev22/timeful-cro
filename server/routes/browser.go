package routes

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"schej.it/server/db"
	"schej.it/server/middleware"
	"schej.it/server/models"
)

func InitBrowser(router *gin.RouterGroup) {
	g := router.Group("/browser/v1", middleware.AuthRequired())
	g.GET("/cycles", listBrowserCycles)
	g.POST("/cycles", createBrowserCycle)
	g.GET("/cycles/:cycleId", getBrowserCycle)
	g.PATCH("/cycles/:cycleId", patchBrowserCycle)
	g.GET("/cycles/:cycleId/missions", listBrowserMissions)
	g.GET("/missions/:missionId", getBrowserMission)
}

func browserUser(c *gin.Context) *models.User {
	user, _ := c.Get("authUser")
	if u, ok := user.(*models.User); ok { return u }
	return nil
}

func discordInList(ids []string, discordId string) bool {
	if strings.TrimSpace(discordId) == "" { return false }
	for _, id := range ids { if id == discordId { return true } }
	return false
}

func canViewCycle(cycle *models.Cycle, user *models.User) bool {
	if user == nil { return false }
	if cycle.CreatorDiscordID != "" && cycle.CreatorDiscordID == user.DiscordId { return true }
	if len(cycle.ParticipantDiscordIDs) == 0 { return true }
	return discordInList(cycle.ParticipantDiscordIDs, user.DiscordId)
}

func canViewMission(cycle *models.Cycle, mission *models.Mission, user *models.User) bool {
	if !canViewCycle(cycle, user) { return false }
	if len(mission.ParticipantDiscordIDs) == 0 {
		return true
	}
	if discordInList(mission.ParticipantDiscordIDs, user.DiscordId) { return true }
	return mission.AssignedGMDiscordID != nil && *mission.AssignedGMDiscordID == user.DiscordId
}

func listBrowserCycles(c *gin.Context) {
	user := browserUser(c)
	filter := bson.M{}
	if c.Query("active") == "true" { filter["active"] = true }
	cursor, err := db.CyclesCollection.Find(context.Background(), filter)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "lookup-failed"}); return }
	var cycles []models.Cycle
	if err := cursor.All(context.Background(), &cycles); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "lookup-failed"}); return }
	visible := make([]models.Cycle, 0, len(cycles))
	for i := range cycles {
		if canViewCycle(&cycles[i], user) { visible = append(visible, cycles[i]) }
	}
	c.JSON(http.StatusOK, gin.H{"cycles": visible})
}

func createBrowserCycle(c *gin.Context) {
	user := browserUser(c)
	if user == nil { c.JSON(http.StatusUnauthorized, gin.H{"error": "not-signed-in"}); return }
	var payload struct {
		ExternalId string `json:"externalId"`
		Name string `json:"name" binding:"required"`
		Description *string `json:"description"`
		ParticipantDiscordIDs []string `json:"participantDiscordIds"`
		Active *bool `json:"active"`
		Dates []primitive.DateTime `json:"dates"`
		Duration *float32 `json:"duration"`
		Timezone *string `json:"timezone"`
		StartOnMonday *bool `json:"startOnMonday"`
		TimeIncrement *int `json:"timeIncrement"`
		DaysOnly *bool `json:"daysOnly"`
		HasSpecificTimes *bool `json:"hasSpecificTimes"`
		Times []primitive.DateTime `json:"times"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid-request"}); return }

	name := strings.TrimSpace(payload.Name)
	if name == "" { c.JSON(http.StatusBadRequest, gin.H{"error": "name-required"}); return }
	participants := payload.ParticipantDiscordIDs
	creator := user.DiscordId
	if creator != "" && !discordInList(participants, creator) { participants = append(participants, creator) }

	externalID := strings.TrimSpace(payload.ExternalId)
	if externalID == "" {
		sum := sha256.Sum256([]byte(creator + "\n" + name))
		externalID = hex.EncodeToString(sum[:12])
	}
	active := true
	if payload.Active != nil { active = *payload.Active }

	schedule := &cycleScheduleConfig{Dates: payload.Dates, Duration: payload.Duration, Timezone: payload.Timezone, StartOnMonday: payload.StartOnMonday, TimeIncrement: payload.TimeIncrement, DaysOnly: payload.DaysOnly, HasSpecificTimes: payload.HasSpecificTimes, Times: payload.Times}
	cycle, err := createCycleRecordWithSchedule(externalID, name, payload.Description, participants, active, creator, schedule)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "create-failed"}); return }
	status := http.StatusOK
	if _, err := findCycle(externalID); err != nil { status = http.StatusInternalServerError } else { status = http.StatusOK }
	ws.broadcast("cycle.updated", map[string]interface{}{"cycleId": cycle.ExternalId})
	c.JSON(status, cycle)
}

func getBrowserCycle(c *gin.Context) {
	user := browserUser(c)
	cycle, err := findCycle(c.Param("cycleId")); if err != nil || cycle == nil { c.JSON(http.StatusNotFound, gin.H{"error": "cycle-not-found"}); return }
	if !canViewCycle(cycle, user) { c.JSON(http.StatusForbidden, gin.H{"error": "cycle-access-denied"}); return }
	c.JSON(http.StatusOK, cycle)
}

func patchBrowserCycle(c *gin.Context) {
	user := browserUser(c)
	cycle, err := findCycle(c.Param("cycleId")); if err != nil || cycle == nil { c.JSON(http.StatusNotFound, gin.H{"error": "cycle-not-found"}); return }
	if !canViewCycle(cycle, user) { c.JSON(http.StatusForbidden, gin.H{"error": "cycle-access-denied"}); return }
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid-request"}); return }
	set := bson.M{}
	if v, ok := payload["name"].(string); ok && strings.TrimSpace(v) != "" { set["name"] = strings.TrimSpace(v); _, _ = db.EventsCollection.UpdateByID(context.Background(), cycle.EventId, bson.M{"$set": bson.M{"name": strings.TrimSpace(v)}}) }
	if v, ok := payload["active"].(bool); ok { set["active"] = v }
	if v, ok := payload["participantDiscordIds"].([]interface{}); ok { arr := make([]string, 0, len(v)); for _, item := range v { if s, ok := item.(string); ok { arr = append(arr, s) } }; set["participantDiscordIds"] = arr }
	if len(set) > 0 { if _, err := db.CyclesCollection.UpdateByID(context.Background(), cycle.Id, bson.M{"$set": set}); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "update-failed"}); return } }
	ws.broadcast("cycle.updated", map[string]interface{}{"cycleId": cycle.ExternalId})
	c.JSON(http.StatusOK, gin.H{"cycleId": cycle.ExternalId})
}

func listBrowserMissions(c *gin.Context) {
	user := browserUser(c)
	cycle, err := findCycle(c.Param("cycleId")); if err != nil || cycle == nil { c.JSON(http.StatusNotFound, gin.H{"error": "cycle-not-found"}); return }
	if !canViewCycle(cycle, user) { c.JSON(http.StatusForbidden, gin.H{"error": "cycle-access-denied"}); return }
	cursor, err := db.MissionsCollection.Find(context.Background(), bson.M{"cycleId": cycle.Id})
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "lookup-failed"}); return }
	var missions []models.Mission
	if err := cursor.All(context.Background(), &missions); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "lookup-failed"}); return }
	visible := make([]models.Mission, 0, len(missions))
	for i := range missions { if canViewMission(cycle, &missions[i], user) { visible = append(visible, missions[i]) } }
	c.JSON(http.StatusOK, gin.H{"missions": visible})
}

func getBrowserMission(c *gin.Context) {
	user := browserUser(c)
	mission, err := findMission(c.Param("missionId")); if err != nil || mission == nil { c.JSON(http.StatusNotFound, gin.H{"error": "mission-not-found"}); return }
	cycle, err := findCycle(mission.CycleExternalId); if err != nil || cycle == nil { c.JSON(http.StatusNotFound, gin.H{"error": "cycle-not-found"}); return }
	if !canViewMission(cycle, mission, user) { c.JSON(http.StatusForbidden, gin.H{"error": "mission-access-denied"}); return }
	response := struct {
		*models.Mission
		AssignedGMName string `json:"assignedGmName,omitempty"`
	}{Mission: mission}
	if mission.AssignedGMDiscordID != nil && *mission.AssignedGMDiscordID != "" {
		if gm := db.GetUserByDiscordId(*mission.AssignedGMDiscordID); gm != nil {
			response.AssignedGMName = gm.DiscordUsername
			if response.AssignedGMName == "" {
				response.AssignedGMName = strings.TrimSpace(gm.FirstName + " " + gm.LastName)
				if response.AssignedGMName == gm.DiscordId {
					response.AssignedGMName = ""
				}
			}
		}
	}
	c.JSON(http.StatusOK, response)
}
