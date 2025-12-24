package echoloco

import (
	"testing"
	"time"

	"github.com/o9nn/echoloco/coordination"
	"github.com/o9nn/echoloco/navigator"
	"github.com/o9nn/echoloco/spatial"
	"github.com/o9nn/echoloco/temporal"
)

func TestNewEchoLoco(t *testing.T) {
	config := DefaultConfig()
	el := New(config)

	if el == nil {
		t.Fatal("Expected non-nil EchoLoco")
	}

	if el.Spatial == nil {
		t.Error("Expected non-nil Spatial engine")
	}

	if el.Temporal == nil {
		t.Error("Expected non-nil Temporal engine")
	}

	if el.Coordination == nil {
		t.Error("Expected non-nil Coordination engine")
	}

	if el.Navigator == nil {
		t.Error("Expected non-nil Navigator")
	}
}

func TestEchoLocoStartStop(t *testing.T) {
	config := DefaultConfig()
	config.TickInterval = 100 * time.Millisecond
	el := New(config)

	// Start
	err := el.Start()
	if err != nil {
		t.Fatalf("Failed to start: %v", err)
	}

	if !el.IsRunning() {
		t.Error("Expected EchoLoco to be running")
	}

	// Wait a bit
	time.Sleep(300 * time.Millisecond)

	// Stop
	el.Stop()

	if el.IsRunning() {
		t.Error("Expected EchoLoco to be stopped")
	}
}

func TestSpatialPosition(t *testing.T) {
	config := DefaultConfig()
	el := New(config)

	pos := el.GetPosition()
	if pos == nil {
		t.Fatal("Expected non-nil position")
	}

	// Check initial dimensions
	for _, dim := range config.Spatial.DimensionNames {
		val := pos.GetDimension(dim)
		if val != 0.5 {
			t.Errorf("Expected dimension %s to be 0.5, got %f", dim, val)
		}
	}
}

func TestSpatialMovement(t *testing.T) {
	config := DefaultConfig()
	el := New(config)

	// Create target position
	target := spatial.NewPosition()
	target.SetDimension("knowledge", 0.8)
	target.SetDimension("conversation", 0.3)

	// Move to target
	distance := el.MoveTo(target)
	if distance <= 0 {
		t.Error("Expected positive movement distance")
	}

	// Check new position
	newPos := el.GetPosition()
	if newPos.GetDimension("knowledge") != 0.8 {
		t.Errorf("Expected knowledge dimension to be 0.8, got %f", newPos.GetDimension("knowledge"))
	}
}

func TestTemporalFocus(t *testing.T) {
	config := DefaultConfig()
	el := New(config)

	// Set focus to past
	el.SetFocus(temporal.FocusPast)
	state := el.Temporal.GetState()
	if state.Focus != temporal.FocusPast {
		t.Errorf("Expected FocusPast, got %v", state.Focus)
	}

	// Set focus to future
	el.SetFocus(temporal.FocusFuture)
	state = el.Temporal.GetState()
	if state.Focus != temporal.FocusFuture {
		t.Errorf("Expected FocusFuture, got %v", state.Focus)
	}
}

func TestCoordinationMode(t *testing.T) {
	config := DefaultConfig()
	config.Coordination.MinTransitionInterval = 0 // Allow immediate transitions for testing
	el := New(config)

	// Check initial mode
	mode := el.GetCognitiveMode()
	if mode != coordination.ModeAwake {
		t.Errorf("Expected ModeAwake, got %v", mode)
	}

	// Set to resting
	el.SetCognitiveMode(coordination.ModeResting, "test")
	mode = el.GetCognitiveMode()
	if mode != coordination.ModeResting {
		t.Errorf("Expected ModeResting, got %v", mode)
	}
}

func TestExperienceRecording(t *testing.T) {
	config := DefaultConfig()
	el := New(config)

	// Record experience
	exp := &temporal.Experience{
		Type:         "test",
		Content:      "Test experience",
		Significance: 0.8,
	}
	el.RecordExperience(exp)

	// Retrieve recent experiences
	recent := el.Temporal.GetRecentExperiences(10, time.Hour)
	if len(recent) != 1 {
		t.Errorf("Expected 1 experience, got %d", len(recent))
	}

	if recent[0].Content != "Test experience" {
		t.Errorf("Expected 'Test experience', got '%s'", recent[0].Content)
	}
}

func TestNavigationGoal(t *testing.T) {
	config := DefaultConfig()
	el := New(config)

	// Create target
	target := spatial.NewPosition()
	target.SetDimension("knowledge", 0.9)

	// Add goal
	goal := &navigator.NavigationGoal{
		Name:     "Learn something",
		Target:   target,
		Priority: 0.8,
		Type:     "learning",
	}

	added := el.AddNavigationGoal(goal)
	if !added {
		t.Error("Failed to add navigation goal")
	}
}

func TestEngagementUpdate(t *testing.T) {
	config := DefaultConfig()
	el := New(config)

	initialState := el.Coordination.GetState()
	initialEngagement := initialState.EngagementLevel

	// Increase engagement
	el.UpdateEngagement(0.2)

	newState := el.Coordination.GetState()
	if newState.EngagementLevel != initialEngagement+0.2 {
		t.Errorf("Expected engagement %f, got %f", initialEngagement+0.2, newState.EngagementLevel)
	}
}

func TestMetrics(t *testing.T) {
	config := DefaultConfig()
	el := New(config)

	metrics := el.GetMetrics()

	if metrics["running"] != false {
		t.Error("Expected running to be false before start")
	}

	if metrics["spatial"] == nil {
		t.Error("Expected spatial metrics")
	}

	if metrics["temporal"] == nil {
		t.Error("Expected temporal metrics")
	}

	if metrics["coordination"] == nil {
		t.Error("Expected coordination metrics")
	}

	if metrics["navigator"] == nil {
		t.Error("Expected navigator metrics")
	}
}

func TestGetState(t *testing.T) {
	config := DefaultConfig()
	el := New(config)

	state := el.GetState()

	if state["cognitive_mode"] != "awake" {
		t.Errorf("Expected cognitive_mode 'awake', got '%v'", state["cognitive_mode"])
	}

	if state["temporal_focus"] != "present" {
		t.Errorf("Expected temporal_focus 'present', got '%v'", state["temporal_focus"])
	}

	if state["position"] == nil {
		t.Error("Expected position in state")
	}
}
