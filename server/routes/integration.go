package routes

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"os"
	"sync"
	"time"
	"context"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"schej.it/server/db"
	"schej.it/server/models"
	"schej.it/server/utils"
)

var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

type wsHub struct {
	sync.RWMutex
	clients map[*websocket.Conn]struct{}
}

var ws = wsHub{clients: make(map[*websocket.Conn]struct{})}

func (h *wsHub) broadcast(eventType string, data map[string]interface{}) {
	payload := map[string]interface{}{"type": eventType, "timestamp": time.Now().UTC()}
	for k, v := range data { payload[k] = v }
	bytes, _ := json.Marshal(payload)
	h.Lock()
	clients := make([]*websocket.Conn, 0, len(h.clients))
	for conn := range h.clients { clients = append(clients, conn) }
	h.Unlock()
	for _, conn := range clients {
		go func(c *websocket.Conn) {
			if err := c.WriteMessage(websocket.TextMessage, bytes); err != nil {
				h.Lock(); delete(h.clients, c); h.Unlock(); c.Close()
			}
		}(conn)
	}
}

func integrationAuth(c *gin.Context) {
	const prefix = "Bearer "
	auth := c.GetHeader("Authorization")
	key := ""
	if len(auth) > len(prefix) && auth[:len(prefix)] == prefix {
		key = auth[len(prefix):]
	}
	configured := mustEnv("INTEGRATION_API_KEY")
	if configured == "" || len(key) == 0 || subtle.ConstantTimeCompare([]byte(key), []byte(configured)) != 1 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid-api-key"}); c.Abort(); return
	}
	c.Next()
}

func mustEnv(name string) string {
	return os.Getenv(name)
}

func findCycle(id string) (*models.Cycle, error) {
	query := bson.M{"externalId": id}
	if oid, err := primitive.ObjectIDFromHex(id); err == nil { query = bson.M{"$or": []bson.M{{"externalId": id}, {"_id": oid}}} }
	var cycle models.Cycle
	err := db.CyclesCollection.FindOne(context.Background(), query).Decode(&cycle)
	if err == mongo.ErrNoDocuments { return nil, nil }
	return &cycle, err
}

func findMission(id string) (*models.Mission, error) {
	query := bson.M{"externalId": id}
	if oid, err := primitive.ObjectIDFromHex(id); err == nil { query = bson.M{"$or": []bson.M{{"externalId": id}, {"_id": oid}}} }
	var mission models.Mission
	err := db.MissionsCollection.FindOne(context.Background(), query).Decode(&mission)
	if err == mongo.ErrNoDocuments { return nil, nil }
	return &mission, err
}

func InitIntegration(router *gin.RouterGroup) {
	g := router.Group("/integrations/v1", integrationAuth)
	g.GET("/users/:discordId", getIntegrationUser)
	g.PUT("/users/:discordId/metadata", putIntegrationUserMetadata)
	g.POST("/cycles", createIntegrationCycle)
	g.GET("/cycles/:cycleId", getIntegrationCycle)
	g.PATCH("/cycles/:cycleId", patchIntegrationCycle)
	g.POST("/cycles/:cycleId/missions", createIntegrationMission)
	g.GET("/missions/:missionId", getIntegrationMission)
	g.PATCH("/missions/:missionId", patchIntegrationMission)
	g.PUT("/missions/:missionId/participants", putIntegrationMissionParticipants)
	g.GET("/cycles/:cycleId/availability", getCycleAvailability)
	g.GET("/cycles/:cycleId/availability/:discordId", getUserCycleAvailability)
	g.POST("/cycles/:cycleId/availability/query", queryCycleAvailability)
	g.GET("/missions/:missionId/availability", getMissionAvailability)
	g.GET("/cycles/:cycleId/page", getCyclePage)
	g.GET("/missions/:missionId/page", getMissionPage)
	g.GET("/cycles/:cycleId/missions", getIntegrationCycleMissions)
	g.DELETE("/missions/:missionId", deleteIntegrationMission)
}

func InitIntegrationWebSocket(router *gin.RouterGroup) {
	router.GET("/integrations/v1/ws", func(c *gin.Context) {
		// Browser clients may use an authenticated session; Kevin uses Bearer auth.
		session := sessions.Default(c)
		authenticated := session != nil && session.Get("userId") != nil
		if !authenticated {
			integrationAuth(c)
			if c.IsAborted() { return }
		}
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil { return }
		ws.Lock(); ws.clients[conn] = struct{}{}; ws.Unlock()
		conn.SetPongHandler(func(string) error { return nil })
		go func() {
			defer func() { ws.Lock(); delete(ws.clients, conn); ws.Unlock(); conn.Close() }()
			for {
				if _, _, err := conn.ReadMessage(); err != nil { return }
			}
		}()
	})
}

func getIntegrationUser(c *gin.Context) {
	user := db.GetUserByDiscordId(c.Param("discordId"))
	if user == nil { c.JSON(http.StatusNotFound, gin.H{"error": "authenticated-user-not-found"}); return }
	c.JSON(http.StatusOK, gin.H{"discordId": user.DiscordId, "id": user.Id.Hex(), "firstName": user.FirstName, "lastName": user.LastName, "campaignRole": user.CampaignRole, "presentation": user.Presentation})
}

func putIntegrationUserMetadata(c *gin.Context) {
	var payload struct { CampaignRole string `json:"campaignRole"`; Presentation map[string]interface{} `json:"presentation"` }
	if err := c.ShouldBindJSON(&payload); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid-request"}); return }
	set := bson.M{}
	if payload.CampaignRole != "" { set["campaignRole"] = payload.CampaignRole }
	if payload.Presentation != nil { set["presentation"] = payload.Presentation }
	if payload.CampaignRole == "" && payload.Presentation == nil { c.JSON(http.StatusBadRequest, gin.H{"error": "no-metadata-provided"}); return }
	user := db.GetUserByDiscordId(c.Param("discordId"))
	if user == nil {
		newUser := models.User{DiscordId: c.Param("discordId")}
		if payload.CampaignRole != "" { newUser.CampaignRole = payload.CampaignRole }
		if payload.Presentation != nil { newUser.Presentation = payload.Presentation }
		res, err := db.UsersCollection.InsertOne(context.Background(), newUser)
		if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "user-create-failed"}); return }
		newUser.Id = res.InsertedID.(primitive.ObjectID)
		ws.broadcast("user.updated", map[string]interface{}{"discordId": c.Param("discordId")})
		c.JSON(http.StatusOK, gin.H{"discordId": c.Param("discordId")})
		return
	}
	if _, err := db.UsersCollection.UpdateByID(context.Background(), user.Id, bson.M{"$set": set}); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "update-failed"}); return }
	ws.broadcast("user.updated", map[string]interface{}{"discordId": c.Param("discordId")})
	c.JSON(http.StatusOK, gin.H{"discordId": c.Param("discordId")})
}

func createIntegrationCycle(c *gin.Context) {
	var payload struct {
		ExternalId string `json:"externalId" binding:"required"`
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
		CreatorDiscordID string `json:"creatorDiscordId"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid-request"}); return }
	active := true; if payload.Active != nil { active = *payload.Active }
	schedule := &cycleScheduleConfig{Dates: payload.Dates, Duration: payload.Duration, Timezone: payload.Timezone, StartOnMonday: payload.StartOnMonday, TimeIncrement: payload.TimeIncrement, DaysOnly: payload.DaysOnly, HasSpecificTimes: payload.HasSpecificTimes, Times: payload.Times}
	cycle, err := createCycleRecordWithSchedule(payload.ExternalId, payload.Name, payload.Description, payload.ParticipantDiscordIDs, active, payload.CreatorDiscordID, schedule)
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "create-failed"}); return }
	ws.broadcast("cycle.updated", map[string]interface{}{"cycleId": payload.ExternalId})
	c.JSON(http.StatusCreated, cycle)
}

type cycleScheduleConfig struct {
	Dates []primitive.DateTime `json:"dates"`
	Duration *float32 `json:"duration"`
	Timezone *string `json:"timezone"`
	StartOnMonday *bool `json:"startOnMonday"`
	TimeIncrement *int `json:"timeIncrement"`
	DaysOnly *bool `json:"daysOnly"`
	HasSpecificTimes *bool `json:"hasSpecificTimes"`
	Times []primitive.DateTime `json:"times"`
}

func createCycleRecord(externalID, name string, description *string, participants []string, active bool, creatorDiscordID string) (*models.Cycle, error) {
	return createCycleRecordWithSchedule(externalID, name, description, participants, active, creatorDiscordID, nil)
}

func createCycleRecordWithSchedule(externalID, name string, description *string, participants []string, active bool, creatorDiscordID string, schedule *cycleScheduleConfig) (*models.Cycle, error) {
	if existing, err := findCycle(externalID); err != nil {
		return nil, err
	} else if existing != nil {
		return existing, nil
	}
	num := 0
	duration := float32(1)
	if schedule != nil && schedule.Duration != nil { duration = *schedule.Duration }
	dates := []primitive.DateTime{}
	if schedule != nil && len(schedule.Dates) > 0 { dates = schedule.Dates }
	startOnMonday := false
	if schedule != nil && schedule.StartOnMonday != nil { startOnMonday = *schedule.StartOnMonday }
	timeIncrement := 30
	if schedule != nil && schedule.TimeIncrement != nil { timeIncrement = *schedule.TimeIncrement }
	var timezone *string
	utcTimezone := "UTC"
	timezone = &utcTimezone
	if schedule != nil && schedule.Timezone != nil { timezone = schedule.Timezone }
	var daysOnly *bool
	var hasSpecificTimes *bool
	var times []primitive.DateTime
	if schedule != nil {
		daysOnly = schedule.DaysOnly
		hasSpecificTimes = schedule.HasSpecificTimes
		times = schedule.Times
	}
	blindAvailability := false
	notifications := false
	sendEmail := 0
	event := models.Event{
		Id: primitive.NewObjectID(), Name: name, Description: description,
		Duration: &duration, Dates: dates, Type: models.GROUP,
		StartOnMonday: &startOnMonday, NotificationsEnabled: &notifications,
		BlindAvailabilityEnabled: &blindAvailability, DaysOnly: daysOnly,
		SendEmailAfterXResponses: &sendEmail, TimeIncrement: &timeIncrement,
		Timezone: timezone, HasSpecificTimes: hasSpecificTimes, Times: times,
		SignUpResponses: map[string]*models.SignUpResponse{}, NumResponses: &num,
	}
	shortID := db.GenerateShortEventId()
	event.ShortId = &shortID
	ownerID := primitive.NilObjectID
	if creatorDiscordID != "" {
		if creator := db.GetUserByDiscordId(creatorDiscordID); creator != nil {
			ownerID = creator.Id
		}
	}
	event.OwnerId = ownerID
	if ownerID != primitive.NilObjectID {
		if creator := db.GetUserByDiscordId(creatorDiscordID); creator != nil && creator.Email != "" {
			if _, err := db.AttendeesCollection.InsertOne(context.Background(), models.Attendee{Email: creator.Email, Declined: utils.FalsePtr(), EventId: event.Id}); err != nil { return nil, err }
		}
	}
	if _, err := db.EventsCollection.InsertOne(context.Background(), event); err != nil { return nil, err }
	cycle := models.Cycle{Id: primitive.NewObjectID(), ExternalId: externalID, Name: name, Description: description, EventId: event.Id, ParticipantDiscordIDs: participants, Active: active, CreatorDiscordID: creatorDiscordID}
	if _, err := db.CyclesCollection.InsertOne(context.Background(), cycle); err != nil { return nil, err }
	return &cycle, nil
}

func getIntegrationCycle(c *gin.Context) {
	cycle, err := findCycle(c.Param("cycleId")); if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "lookup-failed"}); return }; if cycle == nil { c.JSON(http.StatusNotFound, gin.H{"error": "cycle-not-found"}); return }
	c.JSON(http.StatusOK, cycle)
}

func patchIntegrationCycle(c *gin.Context) {
	cycle, err := findCycle(c.Param("cycleId")); if err != nil || cycle == nil { c.JSON(http.StatusNotFound, gin.H{"error": "cycle-not-found"}); return }
	var payload map[string]interface{}; if err := c.ShouldBindJSON(&payload); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid-request"}); return }
	set := bson.M{}
	if v, ok := payload["name"].(string); ok { set["name"] = v; db.EventsCollection.UpdateByID(context.Background(), cycle.EventId, bson.M{"$set": bson.M{"name": v}}) }
	if v, ok := payload["description"].(string); ok { set["description"] = v }
	if v, ok := payload["participantDiscordIds"].([]interface{}); ok { arr := make([]string, 0, len(v)); for _, x := range v { if s, ok := x.(string); ok { arr = append(arr, s) } }; set["participantDiscordIds"] = arr }
	if v, ok := payload["active"].(bool); ok { set["active"] = v }
	if len(set) > 0 { db.CyclesCollection.UpdateByID(context.Background(), cycle.Id, bson.M{"$set": set}) }
	ws.broadcast("cycle.updated", map[string]interface{}{"cycleId": cycle.ExternalId})
	c.JSON(http.StatusOK, gin.H{"cycleId": cycle.ExternalId})
}

func createIntegrationMission(c *gin.Context) {
	handleIntegrationMissionCreation(c, findCycle, func(ctx context.Context, mission models.Mission) error {
		_, err := db.MissionsCollection.InsertOne(ctx, mission)
		return err
	}, func(ctx context.Context, externalID string) (models.Mission, error) {
		var mission models.Mission
		err := db.MissionsCollection.FindOne(ctx, bson.M{"externalId": externalID}).Decode(&mission)
		return mission, err
	})
}

func handleIntegrationMissionCreation(
	c *gin.Context,
	lookupCycle func(string) (*models.Cycle, error),
	insertMission func(context.Context, models.Mission) error,
	lookupByExternalID func(context.Context, string) (models.Mission, error),
) {
	cycle, err := lookupCycle(c.Param("cycleId"))
	if err != nil || cycle == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "cycle-not-found"})
		return
	}

	var payload struct {
		ExternalID            string                 `json:"externalId" binding:"required"`
		Name                  string                 `json:"name" binding:"required"`
		Description           *string                `json:"description"`
		ParticipantDiscordIDs []string               `json:"participantDiscordIds"`
		AssignedGMDiscordID   *string                `json:"assignedGmDiscordId"`
		Active                *bool                  `json:"active"`
		Metadata              map[string]interface{} `json:"metadata"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid-request"})
		return
	}

	active := payload.Active == nil || *payload.Active
	mission := models.Mission{
		Id:                    primitive.NewObjectID(),
		ExternalId:            payload.ExternalID,
		CycleId:               cycle.Id,
		CycleExternalId:       cycle.ExternalId,
		Name:                  payload.Name,
		Description:           payload.Description,
		ParticipantDiscordIDs: payload.ParticipantDiscordIDs,
		AssignedGMDiscordID:   payload.AssignedGMDiscordID,
		Active:                active,
		Metadata:              payload.Metadata,
	}
	ctx := c.Request.Context()
	err = insertMission(ctx, mission)
	if mongo.IsDuplicateKeyError(err) {
		// Reconcile against the exact external ID after another request has inserted it.
		existing, lookupErr := lookupByExternalID(ctx, mission.ExternalId)
		if lookupErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "lookup-failed"})
			return
		}
		if existing.CycleId != cycle.Id {
			c.JSON(http.StatusConflict, gin.H{"error": "mission-external-id-in-use"})
			return
		}
		c.JSON(http.StatusOK, existing)
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "create-failed"})
		return
	}

	ws.broadcast("mission.created", map[string]interface{}{"cycleId": cycle.ExternalId, "missionId": mission.ExternalId})
	c.JSON(http.StatusCreated, mission)
}

func getIntegrationMission(c *gin.Context) {
	mission, err := findMission(c.Param("missionId")); if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "lookup-failed"}); return }; if mission == nil { c.JSON(http.StatusNotFound, gin.H{"error": "mission-not-found"}); return }
	c.JSON(http.StatusOK, mission)
}

func patchIntegrationMission(c *gin.Context) {
	mission, err := findMission(c.Param("missionId")); if err != nil || mission == nil { c.JSON(http.StatusNotFound, gin.H{"error": "mission-not-found"}); return }
	var payload map[string]interface{}; if err := c.ShouldBindJSON(&payload); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid-request"}); return }
	set := bson.M{}
	if v, ok := payload["name"].(string); ok { set["name"] = v }
	if v, ok := payload["description"].(string); ok { set["description"] = v }
	if v, ok := payload["assignedGmDiscordId"].(string); ok { set["assignedGmDiscordId"] = v } else if payload["assignedGmDiscordId"] == nil { set["assignedGmDiscordId"] = nil }
	if v, ok := payload["active"].(bool); ok { set["active"] = v }
	if v, ok := payload["metadata"].(map[string]interface{}); ok { set["metadata"] = v }
	if len(set) > 0 { db.MissionsCollection.UpdateByID(context.Background(), mission.Id, bson.M{"$set": set}) }
	ws.broadcast("mission.updated", map[string]interface{}{"cycleId": mission.CycleExternalId, "missionId": mission.ExternalId})
	c.JSON(http.StatusOK, gin.H{"missionId": mission.ExternalId})
}

func putIntegrationMissionParticipants(c *gin.Context) {
	mission, err := findMission(c.Param("missionId")); if err != nil || mission == nil { c.JSON(http.StatusNotFound, gin.H{"error": "mission-not-found"}); return }
	var payload struct { ParticipantDiscordIDs []string `json:"participantDiscordIds" binding:"required"`; AssignedGMDiscordID *string `json:"assignedGmDiscordId"` }
	if err := c.ShouldBindJSON(&payload); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid-request"}); return }
	set := bson.M{"participantDiscordIds": payload.ParticipantDiscordIDs}
	if payload.AssignedGMDiscordID != nil { set["assignedGmDiscordId"] = *payload.AssignedGMDiscordID } else { set["assignedGmDiscordId"] = nil }
	db.MissionsCollection.UpdateByID(context.Background(), mission.Id, bson.M{"$set": set})
	ws.broadcast("mission.participants.updated", map[string]interface{}{"cycleId": mission.CycleExternalId, "missionId": mission.ExternalId, "discordIds": payload.ParticipantDiscordIDs})
	c.JSON(http.StatusOK, gin.H{"missionId": mission.ExternalId, "participantDiscordIds": payload.ParticipantDiscordIDs})
}

func responseMapForCycle(cycle *models.Cycle, discordIDs []string) gin.H {
	eventResponses := db.GetEventResponses(cycle.EventId.Hex())
	allow := map[string]bool{}
	for _, id := range discordIDs { allow[id] = true }
	out := gin.H{}
	for _, er := range eventResponses {
		if er.UserId == "" { continue }
		user := db.GetUserById(er.UserId)
		if user == nil || user.DiscordId == "" { continue }
		if len(allow) > 0 && !allow[user.DiscordId] { continue }
		if er.Response != nil { out[user.DiscordId] = er.Response }
	}
	return out
}

func getCycleAvailability(c *gin.Context) {
	cycle, err := findCycle(c.Param("cycleId")); if err != nil || cycle == nil { c.JSON(http.StatusNotFound, gin.H{"error": "cycle-not-found"}); return }
	c.JSON(http.StatusOK, gin.H{"cycleId": cycle.ExternalId, "availability": responseMapForCycle(cycle, nil)})
}

func getUserCycleAvailability(c *gin.Context) {
	cycle, err := findCycle(c.Param("cycleId")); if err != nil || cycle == nil { c.JSON(http.StatusNotFound, gin.H{"error": "cycle-not-found"}); return }
	user := db.GetUserByDiscordId(c.Param("discordId")); if user == nil { c.JSON(http.StatusNotFound, gin.H{"error": "user-not-found"}); return }
	c.JSON(http.StatusOK, gin.H{"cycleId": cycle.ExternalId, "discordId": c.Param("discordId"), "availability": responseMapForCycle(cycle, []string{c.Param("discordId")})})
}

func queryCycleAvailability(c *gin.Context) {
	cycle, err := findCycle(c.Param("cycleId")); if err != nil || cycle == nil { c.JSON(http.StatusNotFound, gin.H{"error": "cycle-not-found"}); return }
	var payload struct { DiscordIDs []string `json:"discordIds"`; Limit int `json:"limit"` }
	if err := c.ShouldBindJSON(&payload); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid-request"}); return }
	if payload.Limit <= 0 { payload.Limit = 500 }; if payload.Limit > 500 { payload.Limit = 500 }
	ids := payload.DiscordIDs
	if len(ids) > payload.Limit { ids = ids[:payload.Limit] }
	c.JSON(http.StatusOK, gin.H{"cycleId": cycle.ExternalId, "availability": responseMapForCycle(cycle, ids)})
}

func getMissionAvailability(c *gin.Context) {
	mission, err := findMission(c.Param("missionId")); if err != nil || mission == nil { c.JSON(http.StatusNotFound, gin.H{"error": "mission-not-found"}); return }
	cycle, err := findCycle(mission.CycleExternalId); if err != nil || cycle == nil { c.JSON(http.StatusNotFound, gin.H{"error": "cycle-not-found"}); return }
	ids := append([]string{}, mission.ParticipantDiscordIDs...)
	if mission.AssignedGMDiscordID != nil && *mission.AssignedGMDiscordID != "" {
		found := false
		for _, id := range ids { if id == *mission.AssignedGMDiscordID { found = true } }
		if !found { ids = append(ids, *mission.AssignedGMDiscordID) }
	}
	c.JSON(http.StatusOK, gin.H{"cycleId": cycle.ExternalId, "missionId": mission.ExternalId, "availability": responseMapForCycle(cycle, ids), "assignedGmDiscordId": mission.AssignedGMDiscordID, "participantDiscordIds": mission.ParticipantDiscordIDs})
}

func getCyclePage(c *gin.Context) {
	cycle, err := findCycle(c.Param("cycleId")); if err != nil || cycle == nil { c.JSON(http.StatusNotFound, gin.H{"error": "cycle-not-found"}); return }
	c.JSON(http.StatusOK, gin.H{"url": "/cycles/" + cycle.ExternalId, "cycleId": cycle.ExternalId})
}

func getMissionPage(c *gin.Context) {
	mission, err := findMission(c.Param("missionId")); if err != nil || mission == nil { c.JSON(http.StatusNotFound, gin.H{"error": "mission-not-found"}); return }
	c.JSON(http.StatusOK, gin.H{"url": "/missions/" + mission.ExternalId, "cycleId": mission.CycleExternalId, "missionId": mission.ExternalId})
}

func getIntegrationCycleMissions(c *gin.Context) {
	cycle, err := findCycle(c.Param("cycleId")); if err != nil || cycle == nil { c.JSON(http.StatusNotFound, gin.H{"error": "cycle-not-found"}); return }
	cursor, err := db.MissionsCollection.Find(context.Background(), bson.M{"cycleId": cycle.Id, "active": true})
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "lookup-failed"}); return }
	var missions []models.Mission
	if err := cursor.All(context.Background(), &missions); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "lookup-failed"}); return }
	c.JSON(http.StatusOK, gin.H{"missions": missions})
}

func deleteIntegrationMission(c *gin.Context) {
	mission, err := findMission(c.Param("missionId")); if err != nil || mission == nil { c.JSON(http.StatusNotFound, gin.H{"error": "mission-not-found"}); return }
	if _, err := db.MissionsCollection.UpdateByID(context.Background(), mission.Id, bson.M{"$set": bson.M{"active": false}}); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "delete-failed"}); return }
	ws.broadcast("mission.deleted", map[string]interface{}{"cycleId": mission.CycleExternalId, "missionId": mission.ExternalId})
	c.JSON(http.StatusOK, gin.H{"missionId": mission.ExternalId, "active": false})
}

func missionSlotVisualization(participantDiscordIDs []string, assignedGM *string, rosterAvailable map[string]bool) (string, float64) {
	unique := make(map[string]bool)
	for _, id := range participantDiscordIDs { if id != "" { unique[id] = true } }
	if assignedGM != nil && *assignedGM != "" { unique[*assignedGM] = true }
	available := 0
	for id := range unique { if rosterAvailable[id] { available++ } }
	ratio := 0.0
	if len(unique) > 0 { ratio = float64(available) / float64(len(unique)) }
	if assignedGM == nil || *assignedGM == "" { return "neutral", ratio }
	if rosterAvailable[*assignedGM] { return "green", ratio }
	return "yellow", ratio
}
