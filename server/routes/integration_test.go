package routes

import "testing"

func TestMissionSlotVisualizationGMDoubleCount(t *testing.T) {
	tgm := "222"
	available := map[string]bool{"111": true, "222": true}
	color, ratio := missionSlotVisualization([]string{"111", "222"}, &tgm, available)
	if color != "green" { t.Fatalf("expected green, got %s", color) }
	if ratio != 1.0 { t.Fatalf("expected ratio 1.0, got %f", ratio) }
}

func TestMissionSlotVisualizationGMUnavailable(t *testing.T) {
	tgm := "222"
	available := map[string]bool{"111": true}
	color, ratio := missionSlotVisualization([]string{"111", "222"}, &tgm, available)
	if color != "yellow" { t.Fatalf("expected yellow, got %s", color) }
	if ratio != 0.5 { t.Fatalf("expected ratio 0.5, got %f", ratio) }
}

func TestMissionSlotVisualizationNoGM(t *testing.T) {
	available := map[string]bool{"111": true}
	color, ratio := missionSlotVisualization([]string{"111", "222"}, nil, available)
	if color != "neutral" { t.Fatalf("expected neutral, got %s", color) }
	if ratio != 0.5 { t.Fatalf("expected ratio 0.5, got %f", ratio) }
}
