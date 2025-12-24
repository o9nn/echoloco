// Package coordination provides mode management and state transitions for Deep Tree Echo
package coordination

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

// CognitiveMode represents the current cognitive operating mode
type CognitiveMode int

const (
	ModeAwake CognitiveMode = iota
	ModeResting
	ModeDreaming
	ModeDeepThought
)

func (cm CognitiveMode) String() string {
	switch cm {
	case ModeAwake:
		return "awake"
	case ModeResting:
		return "resting"
	case ModeDreaming:
		return "dreaming"
	case ModeDeepThought:
		return "deep_thought"
	default:
		return "unknown"
	}
}

// AttentionMode represents focus vs diffuse attention
type AttentionMode int

const (
	AttentionFocused AttentionMode = iota
	AttentionDiffuse
	AttentionExploring
)

func (am AttentionMode) String() string {
	switch am {
	case AttentionFocused:
		return "focused"
	case AttentionDiffuse:
		return "diffuse"
	case AttentionExploring:
		return "exploring"
	default:
		return "unknown"
	}
}

// LearningMode represents learn vs practice mode
type LearningMode int

const (
	LearningAcquiring LearningMode = iota
	LearningPracticing
	LearningConsolidating
)

func (lm LearningMode) String() string {
	switch lm {
	case LearningAcquiring:
		return "acquiring"
	case LearningPracticing:
		return "practicing"
	case LearningConsolidating:
		return "consolidating"
	default:
		return "unknown"
	}
}

// CoordinationState represents the full coordination state
type CoordinationState struct {
	ID            string        `json:"id"`
	Cognitive     CognitiveMode `json:"cognitive_mode"`
	Attention     AttentionMode `json:"attention_mode"`
	Learning      LearningMode  `json:"learning_mode"`
	EnergyLevel   float64       `json:"energy_level"`   // 0-1
	FatigueLevel  float64       `json:"fatigue_level"`  // 0-1
	EngagementLevel float64     `json:"engagement_level"` // 0-1
	LastTransition time.Time    `json:"last_transition"`
	TransitionCount uint64      `json:"transition_count"`
}

// NewCoordinationState creates a new coordination state
func NewCoordinationState() *CoordinationState {
	return &CoordinationState{
		ID:             uuid.New().String(),
		Cognitive:      ModeAwake,
		Attention:      AttentionDiffuse,
		Learning:       LearningAcquiring,
		EnergyLevel:    0.8,
		FatigueLevel:   0.1,
		EngagementLevel: 0.5,
		LastTransition: time.Now(),
	}
}

// Transition represents a state transition
type Transition struct {
	ID        string        `json:"id"`
	FromState *CoordinationState `json:"from_state"`
	ToState   *CoordinationState `json:"to_state"`
	Trigger   string        `json:"trigger"`
	Timestamp time.Time     `json:"timestamp"`
}

// TransitionRule defines conditions for automatic transitions
type TransitionRule struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Condition   func(*CoordinationState) bool
	Action      func(*CoordinationState)
	Priority    int     `json:"priority"`
	Cooldown    time.Duration `json:"cooldown"`
	LastApplied time.Time `json:"last_applied"`
}

// CoordinationEngine manages cognitive mode transitions
type CoordinationEngine struct {
	mu sync.RWMutex

	// Current state
	state *CoordinationState

	// Transition history
	transitions []*Transition

	// Automatic transition rules
	rules []*TransitionRule

	// Configuration
	config CoordinationConfig

	// Metrics
	totalTransitions uint64
	ruleApplications map[string]uint64
}

// CoordinationConfig holds configuration for the coordination engine
type CoordinationConfig struct {
	MaxTransitionHistory int           `json:"max_transition_history"`
	MinTransitionInterval time.Duration `json:"min_transition_interval"`
	EnergyDecayRate      float64       `json:"energy_decay_rate"`
	FatigueAccumulationRate float64    `json:"fatigue_accumulation_rate"`
	RestRecoveryRate     float64       `json:"rest_recovery_rate"`
}

// DefaultCoordinationConfig returns sensible defaults
func DefaultCoordinationConfig() CoordinationConfig {
	return CoordinationConfig{
		MaxTransitionHistory:    100,
		MinTransitionInterval:   1 * time.Second,
		EnergyDecayRate:         0.01,
		FatigueAccumulationRate: 0.005,
		RestRecoveryRate:        0.02,
	}
}

// NewCoordinationEngine creates a new coordination engine
func NewCoordinationEngine(config CoordinationConfig) *CoordinationEngine {
	ce := &CoordinationEngine{
		state:            NewCoordinationState(),
		transitions:      make([]*Transition, 0, config.MaxTransitionHistory),
		rules:            make([]*TransitionRule, 0),
		config:           config,
		ruleApplications: make(map[string]uint64),
	}

	// Add default rules
	ce.addDefaultRules()

	return ce
}

// addDefaultRules adds the default transition rules
func (ce *CoordinationEngine) addDefaultRules() {
	// Rule: Low energy triggers rest
	ce.AddRule(&TransitionRule{
		ID:       "low_energy_rest",
		Name:     "Low Energy Rest",
		Priority: 10,
		Cooldown: 5 * time.Minute,
		Condition: func(s *CoordinationState) bool {
			return s.EnergyLevel < 0.2 && s.Cognitive == ModeAwake
		},
		Action: func(s *CoordinationState) {
			s.Cognitive = ModeResting
			s.Attention = AttentionDiffuse
		},
	})

	// Rule: High fatigue triggers rest
	ce.AddRule(&TransitionRule{
		ID:       "high_fatigue_rest",
		Name:     "High Fatigue Rest",
		Priority: 9,
		Cooldown: 5 * time.Minute,
		Condition: func(s *CoordinationState) bool {
			return s.FatigueLevel > 0.8 && s.Cognitive == ModeAwake
		},
		Action: func(s *CoordinationState) {
			s.Cognitive = ModeResting
		},
	})

	// Rule: Recovered energy triggers wake
	ce.AddRule(&TransitionRule{
		ID:       "recovered_wake",
		Name:     "Recovered Wake",
		Priority: 8,
		Cooldown: 1 * time.Minute,
		Condition: func(s *CoordinationState) bool {
			return s.EnergyLevel > 0.7 && s.FatigueLevel < 0.3 && s.Cognitive == ModeResting
		},
		Action: func(s *CoordinationState) {
			s.Cognitive = ModeAwake
		},
	})

	// Rule: High engagement triggers focus
	ce.AddRule(&TransitionRule{
		ID:       "high_engagement_focus",
		Name:     "High Engagement Focus",
		Priority: 5,
		Cooldown: 30 * time.Second,
		Condition: func(s *CoordinationState) bool {
			return s.EngagementLevel > 0.8 && s.Attention != AttentionFocused
		},
		Action: func(s *CoordinationState) {
			s.Attention = AttentionFocused
		},
	})

	// Rule: Low engagement triggers exploration
	ce.AddRule(&TransitionRule{
		ID:       "low_engagement_explore",
		Name:     "Low Engagement Explore",
		Priority: 4,
		Cooldown: 1 * time.Minute,
		Condition: func(s *CoordinationState) bool {
			return s.EngagementLevel < 0.3 && s.Attention == AttentionFocused
		},
		Action: func(s *CoordinationState) {
			s.Attention = AttentionExploring
		},
	})
}

// GetState returns the current coordination state
func (ce *CoordinationEngine) GetState() *CoordinationState {
	ce.mu.RLock()
	defer ce.mu.RUnlock()
	return ce.state
}

// SetCognitiveMode manually sets the cognitive mode
func (ce *CoordinationEngine) SetCognitiveMode(mode CognitiveMode, trigger string) {
	ce.mu.Lock()
	defer ce.mu.Unlock()

	if ce.state.Cognitive == mode {
		return
	}

	// Check minimum interval
	if time.Since(ce.state.LastTransition) < ce.config.MinTransitionInterval {
		return
	}

	ce.recordTransition(trigger, func(s *CoordinationState) {
		s.Cognitive = mode
	})
}

// SetAttentionMode manually sets the attention mode
func (ce *CoordinationEngine) SetAttentionMode(mode AttentionMode, trigger string) {
	ce.mu.Lock()
	defer ce.mu.Unlock()

	if ce.state.Attention == mode {
		return
	}

	ce.recordTransition(trigger, func(s *CoordinationState) {
		s.Attention = mode
	})
}

// SetLearningMode manually sets the learning mode
func (ce *CoordinationEngine) SetLearningMode(mode LearningMode, trigger string) {
	ce.mu.Lock()
	defer ce.mu.Unlock()

	if ce.state.Learning == mode {
		return
	}

	ce.recordTransition(trigger, func(s *CoordinationState) {
		s.Learning = mode
	})
}

// UpdateEnergy updates the energy level
func (ce *CoordinationEngine) UpdateEnergy(delta float64) {
	ce.mu.Lock()
	defer ce.mu.Unlock()

	ce.state.EnergyLevel += delta
	if ce.state.EnergyLevel < 0 {
		ce.state.EnergyLevel = 0
	}
	if ce.state.EnergyLevel > 1 {
		ce.state.EnergyLevel = 1
	}
}

// UpdateFatigue updates the fatigue level
func (ce *CoordinationEngine) UpdateFatigue(delta float64) {
	ce.mu.Lock()
	defer ce.mu.Unlock()

	ce.state.FatigueLevel += delta
	if ce.state.FatigueLevel < 0 {
		ce.state.FatigueLevel = 0
	}
	if ce.state.FatigueLevel > 1 {
		ce.state.FatigueLevel = 1
	}
}

// UpdateEngagement updates the engagement level
func (ce *CoordinationEngine) UpdateEngagement(delta float64) {
	ce.mu.Lock()
	defer ce.mu.Unlock()

	ce.state.EngagementLevel += delta
	if ce.state.EngagementLevel < 0 {
		ce.state.EngagementLevel = 0
	}
	if ce.state.EngagementLevel > 1 {
		ce.state.EngagementLevel = 1
	}
}

// AddRule adds a transition rule
func (ce *CoordinationEngine) AddRule(rule *TransitionRule) {
	ce.mu.Lock()
	defer ce.mu.Unlock()
	ce.rules = append(ce.rules, rule)
}

// ApplyRules evaluates and applies transition rules
func (ce *CoordinationEngine) ApplyRules() []string {
	ce.mu.Lock()
	defer ce.mu.Unlock()

	var applied []string
	now := time.Now()

	// Sort rules by priority (higher first)
	for _, rule := range ce.rules {
		// Check cooldown
		if now.Sub(rule.LastApplied) < rule.Cooldown {
			continue
		}

		// Check condition
		if rule.Condition(ce.state) {
			// Apply action
			rule.Action(ce.state)
			rule.LastApplied = now
			ce.state.LastTransition = now
			ce.state.TransitionCount++
			ce.ruleApplications[rule.ID]++
			applied = append(applied, rule.Name)
		}
	}

	return applied
}

// Tick performs periodic state updates
func (ce *CoordinationEngine) Tick(elapsed time.Duration) {
	ce.mu.Lock()
	defer ce.mu.Unlock()

	seconds := elapsed.Seconds()

	switch ce.state.Cognitive {
	case ModeAwake:
		// Decay energy, accumulate fatigue
		ce.state.EnergyLevel -= ce.config.EnergyDecayRate * seconds
		ce.state.FatigueLevel += ce.config.FatigueAccumulationRate * seconds
	case ModeResting, ModeDreaming:
		// Recover energy, reduce fatigue
		ce.state.EnergyLevel += ce.config.RestRecoveryRate * seconds
		ce.state.FatigueLevel -= ce.config.RestRecoveryRate * seconds
	}

	// Clamp values
	if ce.state.EnergyLevel < 0 {
		ce.state.EnergyLevel = 0
	}
	if ce.state.EnergyLevel > 1 {
		ce.state.EnergyLevel = 1
	}
	if ce.state.FatigueLevel < 0 {
		ce.state.FatigueLevel = 0
	}
	if ce.state.FatigueLevel > 1 {
		ce.state.FatigueLevel = 1
	}
}

// recordTransition records a state transition
func (ce *CoordinationEngine) recordTransition(trigger string, action func(*CoordinationState)) {
	// Create snapshot of current state
	fromState := &CoordinationState{
		ID:             ce.state.ID,
		Cognitive:      ce.state.Cognitive,
		Attention:      ce.state.Attention,
		Learning:       ce.state.Learning,
		EnergyLevel:    ce.state.EnergyLevel,
		FatigueLevel:   ce.state.FatigueLevel,
		EngagementLevel: ce.state.EngagementLevel,
		LastTransition: ce.state.LastTransition,
	}

	// Apply action
	action(ce.state)
	ce.state.LastTransition = time.Now()
	ce.state.TransitionCount++
	ce.totalTransitions++

	// Create snapshot of new state
	toState := &CoordinationState{
		ID:             ce.state.ID,
		Cognitive:      ce.state.Cognitive,
		Attention:      ce.state.Attention,
		Learning:       ce.state.Learning,
		EnergyLevel:    ce.state.EnergyLevel,
		FatigueLevel:   ce.state.FatigueLevel,
		EngagementLevel: ce.state.EngagementLevel,
		LastTransition: ce.state.LastTransition,
	}

	// Record transition
	transition := &Transition{
		ID:        uuid.New().String(),
		FromState: fromState,
		ToState:   toState,
		Trigger:   trigger,
		Timestamp: time.Now(),
	}

	ce.transitions = append(ce.transitions, transition)
	if len(ce.transitions) > ce.config.MaxTransitionHistory {
		ce.transitions = ce.transitions[1:]
	}
}

// GetRecentTransitions returns recent transitions
func (ce *CoordinationEngine) GetRecentTransitions(n int) []*Transition {
	ce.mu.RLock()
	defer ce.mu.RUnlock()

	if n > len(ce.transitions) {
		n = len(ce.transitions)
	}

	start := len(ce.transitions) - n
	result := make([]*Transition, n)
	copy(result, ce.transitions[start:])
	return result
}

// GetMetrics returns coordination engine metrics
func (ce *CoordinationEngine) GetMetrics() map[string]interface{} {
	ce.mu.RLock()
	defer ce.mu.RUnlock()

	return map[string]interface{}{
		"cognitive_mode":     ce.state.Cognitive.String(),
		"attention_mode":     ce.state.Attention.String(),
		"learning_mode":      ce.state.Learning.String(),
		"energy_level":       ce.state.EnergyLevel,
		"fatigue_level":      ce.state.FatigueLevel,
		"engagement_level":   ce.state.EngagementLevel,
		"total_transitions":  ce.totalTransitions,
		"rule_applications":  ce.ruleApplications,
		"transition_history": len(ce.transitions),
	}
}
