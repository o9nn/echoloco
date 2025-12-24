// Package spatial provides spatial awareness and positioning for Deep Tree Echo
package spatial

import (
	"math"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Position represents a location in multi-dimensional cognitive space
type Position struct {
	ID         string             `json:"id"`
	Dimensions map[string]float64 `json:"dimensions"`
	Timestamp  time.Time          `json:"timestamp"`
	Confidence float64            `json:"confidence"`
}

// NewPosition creates a new position with default dimensions
func NewPosition() *Position {
	return &Position{
		ID:         uuid.New().String(),
		Dimensions: make(map[string]float64),
		Timestamp:  time.Now(),
		Confidence: 1.0,
	}
}

// SetDimension sets a specific dimension value
func (p *Position) SetDimension(name string, value float64) {
	p.Dimensions[name] = value
	p.Timestamp = time.Now()
}

// GetDimension gets a dimension value, returns 0 if not set
func (p *Position) GetDimension(name string) float64 {
	if val, ok := p.Dimensions[name]; ok {
		return val
	}
	return 0.0
}

// Distance calculates Euclidean distance to another position
func (p *Position) Distance(other *Position) float64 {
	if other == nil {
		return math.MaxFloat64
	}

	sumSquares := 0.0
	allDims := make(map[string]bool)

	for dim := range p.Dimensions {
		allDims[dim] = true
	}
	for dim := range other.Dimensions {
		allDims[dim] = true
	}

	for dim := range allDims {
		diff := p.GetDimension(dim) - other.GetDimension(dim)
		sumSquares += diff * diff
	}

	return math.Sqrt(sumSquares)
}

// Region represents a bounded area in cognitive space
type Region struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Center   *Position `json:"center"`
	Radius   float64   `json:"radius"`
	Type     string    `json:"type"` // knowledge, conversation, goal, memory
	Metadata map[string]interface{}
}

// Contains checks if a position is within this region
func (r *Region) Contains(pos *Position) bool {
	if pos == nil || r.Center == nil {
		return false
	}
	return r.Center.Distance(pos) <= r.Radius
}

// SpatialEngine manages spatial awareness and navigation
type SpatialEngine struct {
	mu sync.RWMutex

	// Current position
	currentPosition *Position

	// Known regions
	regions map[string]*Region

	// Position history
	history []*Position

	// Configuration
	config SpatialConfig

	// Metrics
	movementCount   uint64
	totalDistance   float64
	regionsVisited  map[string]int
}

// SpatialConfig holds configuration for the spatial engine
type SpatialConfig struct {
	HistorySize     int     `json:"history_size"`
	MinMovement     float64 `json:"min_movement"`
	DefaultRadius   float64 `json:"default_radius"`
	DimensionNames  []string `json:"dimension_names"`
}

// DefaultSpatialConfig returns sensible defaults
func DefaultSpatialConfig() SpatialConfig {
	return SpatialConfig{
		HistorySize:   100,
		MinMovement:   0.01,
		DefaultRadius: 1.0,
		DimensionNames: []string{
			"knowledge",      // Position in knowledge space
			"conversation",   // Position in conversation context
			"goal",           // Position relative to goals
			"temporal",       // Position in time (past/present/future focus)
			"abstraction",    // Level of abstraction
			"certainty",      // Confidence in current understanding
		},
	}
}

// NewSpatialEngine creates a new spatial engine
func NewSpatialEngine(config SpatialConfig) *SpatialEngine {
	initialPos := NewPosition()
	for _, dim := range config.DimensionNames {
		initialPos.SetDimension(dim, 0.5) // Start at center
	}

	return &SpatialEngine{
		currentPosition: initialPos,
		regions:         make(map[string]*Region),
		history:         make([]*Position, 0, config.HistorySize),
		config:          config,
		regionsVisited:  make(map[string]int),
	}
}

// GetPosition returns the current position
func (se *SpatialEngine) GetPosition() *Position {
	se.mu.RLock()
	defer se.mu.RUnlock()
	return se.currentPosition
}

// MoveTo moves to a new position
func (se *SpatialEngine) MoveTo(pos *Position) float64 {
	se.mu.Lock()
	defer se.mu.Unlock()

	distance := se.currentPosition.Distance(pos)
	if distance < se.config.MinMovement {
		return 0
	}

	// Record history
	se.history = append(se.history, se.currentPosition)
	if len(se.history) > se.config.HistorySize {
		se.history = se.history[1:]
	}

	// Update position
	se.currentPosition = pos
	se.movementCount++
	se.totalDistance += distance

	// Check region entry
	for id, region := range se.regions {
		if region.Contains(pos) {
			se.regionsVisited[id]++
		}
	}

	return distance
}

// MoveToward moves toward a target position by a given amount
func (se *SpatialEngine) MoveToward(target *Position, amount float64) float64 {
	se.mu.Lock()
	defer se.mu.Unlock()

	if target == nil {
		return 0
	}

	distance := se.currentPosition.Distance(target)
	if distance < se.config.MinMovement {
		return 0
	}

	// Calculate movement ratio
	ratio := amount / distance
	if ratio > 1.0 {
		ratio = 1.0
	}

	// Create new position
	newPos := NewPosition()
	for dim, val := range se.currentPosition.Dimensions {
		targetVal := target.GetDimension(dim)
		newPos.SetDimension(dim, val + (targetVal-val)*ratio)
	}

	// Record history
	se.history = append(se.history, se.currentPosition)
	if len(se.history) > se.config.HistorySize {
		se.history = se.history[1:]
	}

	actualDistance := se.currentPosition.Distance(newPos)
	se.currentPosition = newPos
	se.movementCount++
	se.totalDistance += actualDistance

	return actualDistance
}

// AddRegion adds a named region to the spatial map
func (se *SpatialEngine) AddRegion(region *Region) {
	se.mu.Lock()
	defer se.mu.Unlock()
	se.regions[region.ID] = region
}

// GetCurrentRegions returns all regions containing the current position
func (se *SpatialEngine) GetCurrentRegions() []*Region {
	se.mu.RLock()
	defer se.mu.RUnlock()

	var result []*Region
	for _, region := range se.regions {
		if region.Contains(se.currentPosition) {
			result = append(result, region)
		}
	}
	return result
}

// FindNearestRegion finds the nearest region of a given type
func (se *SpatialEngine) FindNearestRegion(regionType string) *Region {
	se.mu.RLock()
	defer se.mu.RUnlock()

	var nearest *Region
	minDist := math.MaxFloat64

	for _, region := range se.regions {
		if region.Type != regionType {
			continue
		}
		dist := se.currentPosition.Distance(region.Center)
		if dist < minDist {
			minDist = dist
			nearest = region
		}
	}

	return nearest
}

// GetHistory returns recent position history
func (se *SpatialEngine) GetHistory(n int) []*Position {
	se.mu.RLock()
	defer se.mu.RUnlock()

	if n > len(se.history) {
		n = len(se.history)
	}

	start := len(se.history) - n
	result := make([]*Position, n)
	copy(result, se.history[start:])
	return result
}

// GetMetrics returns spatial engine metrics
func (se *SpatialEngine) GetMetrics() map[string]interface{} {
	se.mu.RLock()
	defer se.mu.RUnlock()

	return map[string]interface{}{
		"movement_count":   se.movementCount,
		"total_distance":   se.totalDistance,
		"regions_count":    len(se.regions),
		"history_size":     len(se.history),
		"regions_visited":  se.regionsVisited,
		"current_position": se.currentPosition,
	}
}
