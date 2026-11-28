package routes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"schej.it/server/models"
)

func TestCreateIntegrationMissionReplay(t *testing.T) {
	cycles := map[string]*models.Cycle{
		"first":  {Id: primitive.NewObjectID(), ExternalId: "first"},
		"second": {Id: primitive.NewObjectID(), ExternalId: "second"},
	}
	missions := make(map[string]models.Mission)
	router := gin.New()
	router.POST("/cycles/:cycleId/missions", func(c *gin.Context) {
		handleIntegrationMissionCreation(c, func(id string) (*models.Cycle, error) {
			return cycles[id], nil
		}, func(_ context.Context, mission models.Mission) error {
			if _, exists := missions[mission.ExternalId]; exists {
				return mongo.WriteException{WriteErrors: mongo.WriteErrors{{Code: 11000}}}
			}
			missions[mission.ExternalId] = mission
			return nil
		}, func(_ context.Context, externalID string) (models.Mission, error) {
			mission, exists := missions[externalID]
			if !exists {
				return models.Mission{}, mongo.ErrNoDocuments
			}
			return mission, nil
		})
	})

	post := func(cycle string, status int) *httptest.ResponseRecorder {
		t.Helper()
		body := strings.NewReader(`{"externalId":"stable-mission","name":"Initial hook","participantDiscordIds":["111"]}`)
		req := httptest.NewRequest(http.MethodPost, "/cycles/"+cycle+"/missions", body)
		req.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		if response.Code != status {
			t.Fatalf("got HTTP %d, want %d: %s", response.Code, status, response.Body.String())
		}
		return response
	}

	post("first", http.StatusCreated)
	original := missions["stable-mission"]
	original.Name = "Edited hook"
	original.ParticipantDiscordIDs = []string{"222"}
	missions[original.ExternalId] = original

	response := post("first", http.StatusOK)
	var replay models.Mission
	if err := json.Unmarshal(response.Body.Bytes(), &replay); err != nil {
		t.Fatal(err)
	}
	if replay.Id != original.Id || replay.Name != original.Name ||
		len(replay.ParticipantDiscordIDs) != 1 || replay.ParticipantDiscordIDs[0] != "222" {
		t.Fatalf("replay did not return the current mission: %+v", replay)
	}

	post("second", http.StatusConflict)
	if len(missions) != 1 || missions[original.ExternalId].CycleId != cycles["first"].Id {
		t.Fatalf("replay changed stored mission ownership: %+v", missions)
	}
}
