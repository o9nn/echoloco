// Package temporal provides temporal awareness and navigation for Deep Tree Echo
package temporal

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

// TemporalFocus represents where attention is directed in time
type TemporalFocus int

const (
	FocusPast TemporalFocus = iota
	FocusPresent
	FocusFuture
)

func (tf TemporalFocus) String() string {
	switch tf {
	case FocusPast:
		return "past"
	case FocusPresent:
		return "present"
	case FocusFuture:
		return "future"
	default:
		return "unknown"
	}
}

// TemporalState represents the current temporal awareness state
type TemporalState struct {
	ID            string        `json:"id"`
	Focus         TemporalFocus `json:"focus"`
	PastWeight    float64       `json:"past_weight"`    // 0-1, attention to past
	PresentWeight float64       `json:"present_weight"` // 0-1, attention to present
	FutureWeight  float64       `json:"future_weight"`  // 0-1, attention to future
	Timestamp     time.Time     `json:"timestamp"`
	Context       string        `json:"context"`
}

// NewTemporalState creates a new temporal state with present focus
func NewTemporalState() *TemporalState {
	return &TemporalState{
		ID:            uuid.New().String(),
		Focus:         FocusPresent,
		PastWeight:    0.2,
		PresentWeight: 0.6,
		FutureWeight:  0.2,
		Timestamp:     time.Now(),
	}
}

// Experience represents a recorded experience in time
type Experience struct {
	ID          string                 `json:"id"`
	Timestamp   time.Time              `json:"timestamp"`
	Type        string                 `json:"type"`
	Content     string                 `json:"content"`
	Significance float64               `json:"significance"` // 0-1
	Metadata    map[string]interface{} `json:"metadata"`
}

// Anticipation represents an expected future state
type Anticipation struct {
	ID          string                 `json:"id"`
	ExpectedAt  time.Time              `json:"expected_at"`
	Type        string                 `json:"type"`
	Description string                 `json:"description"`
	Probability float64                `json:"probability"` // 0-1
	Metadata    map[string]interface{} `json:"metadata"`
}

// TemporalEngine manages temporal awareness and navigation
type TemporalEngine struct {
	mu sync.RWMutex

	// Current state
	state *TemporalState

	// Experience timeline
	experiences []*Experience

	// Anticipated futures
	anticipations []*Anticipation

	// Configuration
	config TemporalConfig

	// Metrics
	focusChanges    uint64
	experiencesRecorded uint64
	anticipationsCreated uint64
}

// TemporalConfig holds configuration for the temporal engine
type TemporalConfig struct {
	MaxExperiences    int           `json:"max_experiences"`
	MaxAnticipations  int           `json:"max_anticipations"`
	ExperienceDecay   time.Duration `json:"experience_decay"`
	AnticipationHorizon time.Duration `json:"anticipation_horizon"`
}

// DefaultTemporalConfig returns sensible defaults
func DefaultTemporalConfig() TemporalConfig {
	return TemporalConfig{
		MaxExperiences:      1000,
		MaxAnticipations:    100,
		ExperienceDecay:     24 * time.Hour,
		AnticipationHorizon: 1 * time.Hour,
	}
}

// NewTemporalEngine creates a new temporal engine
func NewTemporalEngine(config TemporalConfig) *TemporalEngine {
	return &TemporalEngine{
		state:         NewTemporalState(),
		experiences:   make([]*Experience, 0, config.MaxExperiences),
		anticipations: make([]*Anticipation, 0, config.MaxAnticipations),
		config:        config,
	}
}

// GetState returns the current temporal state
func (te *TemporalEngine) GetState() *TemporalState {
	te.mu.RLock()
	defer te.mu.RUnlock()
	return te.state
}

// SetFocus changes the temporal focus
func (te *TemporalEngine) SetFocus(focus TemporalFocus) {
	te.mu.Lock()
	defer te.mu.Unlock()

	if te.state.Focus == focus {
		return
	}

	te.state.Focus = focus
	te.state.Timestamp = time.Now()
	te.focusChanges++

	// Adjust weights based on focus
	switch focus {
	case FocusPast:
		te.state.PastWeight = 0.6
		te.state.PresentWeight = 0.3
		te.state.FutureWeight = 0.1
	case FocusPresent:
		te.state.PastWeight = 0.2
		te.state.PresentWeight = 0.6
		te.state.FutureWeight = 0.2
	case FocusFuture:
		te.state.PastWeight = 0.1
		te.state.PresentWeight = 0.3
		te.state.FutureWeight = 0.6
	}
}

// SetWeights manually sets temporal attention weights
func (te *TemporalEngine) SetWeights(past, present, future float64) {
	te.mu.Lock()
	defer te.mu.Unlock()

	// Normalize weights
	total := past + present + future
	if total > 0 {
		te.state.PastWeight = past / total
		te.state.PresentWeight = present / total
		te.state.FutureWeight = future / total
	}

	// Determine dominant focus
	if te.state.PastWeight > te.state.PresentWeight && te.state.PastWeight > te.state.FutureWeight {
		te.state.Focus = FocusPast
	} else if te.state.FutureWeight > te.state.PresentWeight {
		te.state.Focus = FocusFuture
	} else {
		te.state.Focus = FocusPresent
	}

	te.state.Timestamp = time.Now()
}

// RecordExperience records a new experience
func (te *TemporalEngine) RecordExperience(exp *Experience) {
	te.mu.Lock()
	defer te.mu.Unlock()

	if exp.ID == "" {
		exp.ID = uuid.New().String()
	}
	if exp.Timestamp.IsZero() {
		exp.Timestamp = time.Now()
	}

	te.experiences = append(te.experiences, exp)
	te.experiencesRecorded++

	// Trim if over capacity
	if len(te.experiences) > te.config.MaxExperiences {
		te.experiences = te.experiences[1:]
	}
}

// GetRecentExperiences returns recent experiences
func (te *TemporalEngine) GetRecentExperiences(n int, since time.Duration) []*Experience {
	te.mu.RLock()
	defer te.mu.RUnlock()

	cutoff := time.Now().Add(-since)
	var result []*Experience

	for i := len(te.experiences) - 1; i >= 0 && len(result) < n; i-- {
		exp := te.experiences[i]
		if exp.Timestamp.After(cutoff) {
			result = append(result, exp)
		}
	}

	return result
}

// GetSignificantExperiences returns experiences above a significance threshold
func (te *TemporalEngine) GetSignificantExperiences(threshold float64) []*Experience {
	te.mu.RLock()
	defer te.mu.RUnlock()

	var result []*Experience
	for _, exp := range te.experiences {
		if exp.Significance >= threshold {
			result = append(result, exp)
		}
	}
	return result
}

// CreateAnticipation creates a new anticipated future state
func (te *TemporalEngine) CreateAnticipation(ant *Anticipation) {
	te.mu.Lock()
	defer te.mu.Unlock()

	if ant.ID == "" {
		ant.ID = uuid.New().String()
	}

	te.anticipations = append(te.anticipations, ant)
	te.anticipationsCreated++

	// Trim if over capacity
	if len(te.anticipations) > te.config.MaxAnticipations {
		te.anticipations = te.anticipations[1:]
	}
}

// GetUpcomingAnticipations returns anticipations expected within a duration
func (te *TemporalEngine) GetUpcomingAnticipations(within time.Duration) []*Anticipation {
	te.mu.RLock()
	defer te.mu.RUnlock()

	deadline := time.Now().Add(within)
	var result []*Anticipation

	for _, ant := range te.anticipations {
		if ant.ExpectedAt.Before(deadline) && ant.ExpectedAt.After(time.Now()) {
			result = append(result, ant)
		}
	}

	return result
}

// ResolveAnticipation marks an anticipation as resolved
func (te *TemporalEngine) ResolveAnticipation(id string, actualOutcome string) {
	te.mu.Lock()
	defer te.mu.Unlock()

	for i, ant := range te.anticipations {
		if ant.ID == id {
			// Record as experience
			exp := &Experience{
				ID:           uuid.New().String(),
				Timestamp:    time.Now(),
				Type:         "anticipation_resolved",
				Content:      actualOutcome,
				Significance: ant.Probability,
				Metadata: map[string]interface{}{
					"anticipated_id":   ant.ID,
					"anticipated_desc": ant.Description,
				},
			}
			te.experiences = append(te.experiences, exp)

			// Remove anticipation
			te.anticipations = append(te.anticipations[:i], te.anticipations[i+1:]...)
			return
		}
	}
}

// CleanupExpired removes expired anticipations
func (te *TemporalEngine) CleanupExpired() int {
	te.mu.Lock()
	defer te.mu.Unlock()

	now := time.Now()
	var kept []*Anticipation
	removed := 0

	for _, ant := range te.anticipations {
		if ant.ExpectedAt.After(now) {
			kept = append(kept, ant)
		} else {
			removed++
		}
	}

	te.anticipations = kept
	return removed
}

// GetMetrics returns temporal engine metrics
func (te *TemporalEngine) GetMetrics() map[string]interface{} {
	te.mu.RLock()
	defer te.mu.RUnlock()

	return map[string]interface{}{
		"current_focus":         te.state.Focus.String(),
		"past_weight":           te.state.PastWeight,
		"present_weight":        te.state.PresentWeight,
		"future_weight":         te.state.FutureWeight,
		"focus_changes":         te.focusChanges,
		"experiences_recorded":  te.experiencesRecorded,
		"experiences_count":     len(te.experiences),
		"anticipations_created": te.anticipationsCreated,
		"anticipations_count":   len(te.anticipations),
	}
}
