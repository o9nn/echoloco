// Package echoloco provides the unified location and coordination system for Deep Tree Echo
package echoloco

import (
	"context"
	"sync"
	"time"

	"github.com/o9nn/echoloco/coordination"
	"github.com/o9nn/echoloco/navigator"
	"github.com/o9nn/echoloco/spatial"
	"github.com/o9nn/echoloco/temporal"
)

// EchoLoco is the main location and coordination system
type EchoLoco struct {
	mu sync.RWMutex
	ctx context.Context
	cancel context.CancelFunc

	// Component engines
	Spatial      *spatial.SpatialEngine
	Temporal     *temporal.TemporalEngine
	Coordination *coordination.CoordinationEngine
	Navigator    *navigator.Navigator

	// Configuration
	config Config

	// State
	running   bool
	startedAt time.Time

	// Metrics
	tickCount uint64
}

// Config holds configuration for EchoLoco
type Config struct {
	Spatial      spatial.SpatialConfig
	Temporal     temporal.TemporalConfig
	Coordination coordination.CoordinationConfig
	Navigator    navigator.NavigatorConfig
	TickInterval time.Duration
}

// DefaultConfig returns sensible defaults
func DefaultConfig() Config {
	return Config{
		Spatial:      spatial.DefaultSpatialConfig(),
		Temporal:     temporal.DefaultTemporalConfig(),
		Coordination: coordination.DefaultCoordinationConfig(),
		Navigator:    navigator.DefaultNavigatorConfig(),
		TickInterval: 1 * time.Second,
	}
}

// New creates a new EchoLoco instance
func New(config Config) *EchoLoco {
	ctx, cancel := context.WithCancel(context.Background())

	spatialEngine := spatial.NewSpatialEngine(config.Spatial)
	temporalEngine := temporal.NewTemporalEngine(config.Temporal)
	coordEngine := coordination.NewCoordinationEngine(config.Coordination)
	nav := navigator.NewNavigator(spatialEngine, temporalEngine, coordEngine, config.Navigator)

	return &EchoLoco{
		ctx:          ctx,
		cancel:       cancel,
		Spatial:      spatialEngine,
		Temporal:     temporalEngine,
		Coordination: coordEngine,
		Navigator:    nav,
		config:       config,
	}
}

// Start begins the EchoLoco system
func (el *EchoLoco) Start() error {
	el.mu.Lock()
	if el.running {
		el.mu.Unlock()
		return nil
	}
	el.running = true
	el.startedAt = time.Now()
	el.mu.Unlock()

	// Start navigator
	if err := el.Navigator.Start(); err != nil {
		return err
	}

	// Start main loop
	go el.mainLoop()

	return nil
}

// Stop halts the EchoLoco system
func (el *EchoLoco) Stop() {
	el.mu.Lock()
	defer el.mu.Unlock()

	if !el.running {
		return
	}

	el.running = false
	el.Navigator.Stop()
	el.cancel()
}

// mainLoop is the main coordination loop
func (el *EchoLoco) mainLoop() {
	ticker := time.NewTicker(el.config.TickInterval)
	defer ticker.Stop()

	lastTick := time.Now()

	for {
		select {
		case <-el.ctx.Done():
			return
		case now := <-ticker.C:
			el.mu.RLock()
			running := el.running
			el.mu.RUnlock()

			if !running {
				return
			}

			elapsed := now.Sub(lastTick)
			lastTick = now

			el.tick(elapsed)
		}
	}
}

// tick performs one coordination tick
func (el *EchoLoco) tick(elapsed time.Duration) {
	el.mu.Lock()
	el.tickCount++
	el.mu.Unlock()

	// Update coordination state
	el.Coordination.Tick(elapsed)

	// Apply automatic transition rules
	el.Coordination.ApplyRules()

	// Cleanup expired anticipations
	el.Temporal.CleanupExpired()
}

// GetPosition returns the current spatial position
func (el *EchoLoco) GetPosition() *spatial.Position {
	return el.Spatial.GetPosition()
}

// MoveTo moves to a specific position
func (el *EchoLoco) MoveTo(pos *spatial.Position) float64 {
	return el.Spatial.MoveTo(pos)
}

// SetFocus sets the temporal focus
func (el *EchoLoco) SetFocus(focus temporal.TemporalFocus) {
	el.Temporal.SetFocus(focus)
}

// GetCognitiveMode returns the current cognitive mode
func (el *EchoLoco) GetCognitiveMode() coordination.CognitiveMode {
	return el.Coordination.GetState().Cognitive
}

// SetCognitiveMode sets the cognitive mode
func (el *EchoLoco) SetCognitiveMode(mode coordination.CognitiveMode, trigger string) {
	el.Coordination.SetCognitiveMode(mode, trigger)
}

// AddNavigationGoal adds a goal to the navigator
func (el *EchoLoco) AddNavigationGoal(goal *navigator.NavigationGoal) bool {
	return el.Navigator.AddGoal(goal)
}

// RecordExperience records an experience
func (el *EchoLoco) RecordExperience(exp *temporal.Experience) {
	el.Temporal.RecordExperience(exp)
}

// CreateAnticipation creates an anticipated future state
func (el *EchoLoco) CreateAnticipation(ant *temporal.Anticipation) {
	el.Temporal.CreateAnticipation(ant)
}

// UpdateEngagement updates the engagement level
func (el *EchoLoco) UpdateEngagement(delta float64) {
	el.Coordination.UpdateEngagement(delta)
}

// IsRunning returns whether EchoLoco is running
func (el *EchoLoco) IsRunning() bool {
	el.mu.RLock()
	defer el.mu.RUnlock()
	return el.running
}

// GetMetrics returns comprehensive metrics
func (el *EchoLoco) GetMetrics() map[string]interface{} {
	el.mu.RLock()
	defer el.mu.RUnlock()

	return map[string]interface{}{
		"running":      el.running,
		"started_at":   el.startedAt,
		"tick_count":   el.tickCount,
		"uptime":       time.Since(el.startedAt).String(),
		"spatial":      el.Spatial.GetMetrics(),
		"temporal":     el.Temporal.GetMetrics(),
		"coordination": el.Coordination.GetMetrics(),
		"navigator":    el.Navigator.GetMetrics(),
	}
}

// GetState returns a summary of the current state
func (el *EchoLoco) GetState() map[string]interface{} {
	coordState := el.Coordination.GetState()
	tempState := el.Temporal.GetState()
	pos := el.Spatial.GetPosition()

	return map[string]interface{}{
		"position": map[string]interface{}{
			"dimensions": pos.Dimensions,
			"confidence": pos.Confidence,
		},
		"cognitive_mode":    coordState.Cognitive.String(),
		"attention_mode":    coordState.Attention.String(),
		"learning_mode":     coordState.Learning.String(),
		"temporal_focus":    tempState.Focus.String(),
		"energy_level":      coordState.EnergyLevel,
		"fatigue_level":     coordState.FatigueLevel,
		"engagement_level":  coordState.EngagementLevel,
		"current_goal":      el.Navigator.GetCurrentGoal(),
	}
}
