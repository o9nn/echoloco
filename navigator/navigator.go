// Package navigator provides path planning and navigation for Deep Tree Echo
package navigator

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/o9nn/echoloco/coordination"
	"github.com/o9nn/echoloco/spatial"
	"github.com/o9nn/echoloco/temporal"
)

// NavigationGoal represents a target destination
type NavigationGoal struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Target      *spatial.Position `json:"target"`
	Priority    float64          `json:"priority"` // 0-1
	Deadline    *time.Time       `json:"deadline,omitempty"`
	Type        string           `json:"type"` // exploration, goal_pursuit, learning, social
	Metadata    map[string]interface{}
}

// NavigationPath represents a planned path
type NavigationPath struct {
	ID          string              `json:"id"`
	Goal        *NavigationGoal     `json:"goal"`
	Waypoints   []*spatial.Position `json:"waypoints"`
	CurrentIdx  int                 `json:"current_idx"`
	TotalDist   float64             `json:"total_distance"`
	RemainingDist float64           `json:"remaining_distance"`
	StartedAt   time.Time           `json:"started_at"`
	EstimatedCompletion time.Time   `json:"estimated_completion"`
}

// Navigator coordinates movement through cognitive space
type Navigator struct {
	mu sync.RWMutex
	ctx context.Context
	cancel context.CancelFunc

	// Component engines
	spatial      *spatial.SpatialEngine
	temporal     *temporal.TemporalEngine
	coordination *coordination.CoordinationEngine

	// Current navigation state
	currentPath  *NavigationPath
	goalQueue    []*NavigationGoal
	
	// Configuration
	config NavigatorConfig

	// Metrics
	goalsCompleted   uint64
	goalsAbandoned   uint64
	totalNavDistance float64
	navigationCycles uint64

	running bool
}

// NavigatorConfig holds configuration for the navigator
type NavigatorConfig struct {
	MaxGoalQueue      int           `json:"max_goal_queue"`
	MovementSpeed     float64       `json:"movement_speed"`
	ExplorationRate   float64       `json:"exploration_rate"` // 0-1
	PathUpdateInterval time.Duration `json:"path_update_interval"`
	GoalTimeoutDefault time.Duration `json:"goal_timeout_default"`
}

// DefaultNavigatorConfig returns sensible defaults
func DefaultNavigatorConfig() NavigatorConfig {
	return NavigatorConfig{
		MaxGoalQueue:       10,
		MovementSpeed:      0.1,
		ExplorationRate:    0.2,
		PathUpdateInterval: 1 * time.Second,
		GoalTimeoutDefault: 5 * time.Minute,
	}
}

// NewNavigator creates a new navigator
func NewNavigator(
	spatialEngine *spatial.SpatialEngine,
	temporalEngine *temporal.TemporalEngine,
	coordEngine *coordination.CoordinationEngine,
	config NavigatorConfig,
) *Navigator {
	ctx, cancel := context.WithCancel(context.Background())

	return &Navigator{
		ctx:          ctx,
		cancel:       cancel,
		spatial:      spatialEngine,
		temporal:     temporalEngine,
		coordination: coordEngine,
		goalQueue:    make([]*NavigationGoal, 0, config.MaxGoalQueue),
		config:       config,
	}
}

// Start begins the navigation loop
func (n *Navigator) Start() error {
	n.mu.Lock()
	if n.running {
		n.mu.Unlock()
		return nil
	}
	n.running = true
	n.mu.Unlock()

	go n.navigationLoop()
	return nil
}

// Stop halts the navigation loop
func (n *Navigator) Stop() {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.running = false
	n.cancel()
}

// navigationLoop is the main navigation loop
func (n *Navigator) navigationLoop() {
	ticker := time.NewTicker(n.config.PathUpdateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-n.ctx.Done():
			return
		case <-ticker.C:
			n.mu.RLock()
			running := n.running
			n.mu.RUnlock()

			if !running {
				return
			}

			n.navigationCycle()
		}
	}
}

// navigationCycle performs one navigation cycle
func (n *Navigator) navigationCycle() {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.navigationCycles++

	// Check coordination state
	coordState := n.coordination.GetState()
	if coordState.Cognitive == coordination.ModeResting || coordState.Cognitive == coordination.ModeDreaming {
		// Don't navigate while resting
		return
	}

	// If no current path, select next goal
	if n.currentPath == nil {
		n.selectNextGoal()
	}

	// If still no path, maybe explore
	if n.currentPath == nil {
		if n.shouldExplore() {
			n.startExploration()
		}
		return
	}

	// Navigate toward current goal
	n.navigateTowardGoal()

	// Check if goal reached
	if n.isGoalReached() {
		n.completeCurrentGoal()
	}

	// Check if goal timed out
	if n.isGoalTimedOut() {
		n.abandonCurrentGoal()
	}
}

// AddGoal adds a navigation goal to the queue
func (n *Navigator) AddGoal(goal *NavigationGoal) bool {
	n.mu.Lock()
	defer n.mu.Unlock()

	if len(n.goalQueue) >= n.config.MaxGoalQueue {
		return false
	}

	if goal.ID == "" {
		goal.ID = uuid.New().String()
	}

	// Insert by priority
	inserted := false
	for i, existing := range n.goalQueue {
		if goal.Priority > existing.Priority {
			n.goalQueue = append(n.goalQueue[:i], append([]*NavigationGoal{goal}, n.goalQueue[i:]...)...)
			inserted = true
			break
		}
	}

	if !inserted {
		n.goalQueue = append(n.goalQueue, goal)
	}

	return true
}

// GetCurrentGoal returns the current navigation goal
func (n *Navigator) GetCurrentGoal() *NavigationGoal {
	n.mu.RLock()
	defer n.mu.RUnlock()

	if n.currentPath == nil {
		return nil
	}
	return n.currentPath.Goal
}

// GetPosition returns the current position
func (n *Navigator) GetPosition() *spatial.Position {
	return n.spatial.GetPosition()
}

// selectNextGoal selects the next goal from the queue
func (n *Navigator) selectNextGoal() {
	if len(n.goalQueue) == 0 {
		return
	}

	goal := n.goalQueue[0]
	n.goalQueue = n.goalQueue[1:]

	n.currentPath = n.planPath(goal)
}

// planPath creates a navigation path to a goal
func (n *Navigator) planPath(goal *NavigationGoal) *NavigationPath {
	currentPos := n.spatial.GetPosition()
	
	// Simple direct path for now
	// TODO: Add waypoint planning for complex navigation
	waypoints := []*spatial.Position{goal.Target}
	
	totalDist := currentPos.Distance(goal.Target)
	
	estimatedTime := time.Duration(totalDist/n.config.MovementSpeed) * time.Second
	
	return &NavigationPath{
		ID:                  uuid.New().String(),
		Goal:                goal,
		Waypoints:           waypoints,
		CurrentIdx:          0,
		TotalDist:           totalDist,
		RemainingDist:       totalDist,
		StartedAt:           time.Now(),
		EstimatedCompletion: time.Now().Add(estimatedTime),
	}
}

// navigateTowardGoal moves toward the current goal
func (n *Navigator) navigateTowardGoal() {
	if n.currentPath == nil || n.currentPath.CurrentIdx >= len(n.currentPath.Waypoints) {
		return
	}

	target := n.currentPath.Waypoints[n.currentPath.CurrentIdx]
	distance := n.spatial.MoveToward(target, n.config.MovementSpeed)
	
	n.currentPath.RemainingDist -= distance
	n.totalNavDistance += distance

	// Check if waypoint reached
	currentPos := n.spatial.GetPosition()
	if currentPos.Distance(target) < 0.01 {
		n.currentPath.CurrentIdx++
	}
}

// isGoalReached checks if the current goal is reached
func (n *Navigator) isGoalReached() bool {
	if n.currentPath == nil {
		return false
	}

	currentPos := n.spatial.GetPosition()
	return currentPos.Distance(n.currentPath.Goal.Target) < 0.05
}

// isGoalTimedOut checks if the current goal has timed out
func (n *Navigator) isGoalTimedOut() bool {
	if n.currentPath == nil {
		return false
	}

	if n.currentPath.Goal.Deadline != nil {
		return time.Now().After(*n.currentPath.Goal.Deadline)
	}

	// Default timeout
	return time.Since(n.currentPath.StartedAt) > n.config.GoalTimeoutDefault
}

// completeCurrentGoal marks the current goal as completed
func (n *Navigator) completeCurrentGoal() {
	if n.currentPath == nil {
		return
	}

	// Record experience
	n.temporal.RecordExperience(&temporal.Experience{
		Type:         "goal_completed",
		Content:      n.currentPath.Goal.Name,
		Significance: n.currentPath.Goal.Priority,
		Metadata: map[string]interface{}{
			"goal_id":   n.currentPath.Goal.ID,
			"goal_type": n.currentPath.Goal.Type,
			"duration":  time.Since(n.currentPath.StartedAt).String(),
		},
	})

	n.goalsCompleted++
	n.currentPath = nil
}

// abandonCurrentGoal abandons the current goal
func (n *Navigator) abandonCurrentGoal() {
	if n.currentPath == nil {
		return
	}

	// Record experience
	n.temporal.RecordExperience(&temporal.Experience{
		Type:         "goal_abandoned",
		Content:      n.currentPath.Goal.Name,
		Significance: n.currentPath.Goal.Priority * 0.5,
		Metadata: map[string]interface{}{
			"goal_id":   n.currentPath.Goal.ID,
			"goal_type": n.currentPath.Goal.Type,
			"reason":    "timeout",
		},
	})

	n.goalsAbandoned++
	n.currentPath = nil
}

// shouldExplore determines if exploration should occur
func (n *Navigator) shouldExplore() bool {
	coordState := n.coordination.GetState()
	
	// More likely to explore when attention is exploring or diffuse
	if coordState.Attention == coordination.AttentionExploring {
		return true
	}
	
	// Random exploration based on rate
	// In real implementation, use proper random
	return coordState.EngagementLevel < n.config.ExplorationRate
}

// startExploration begins an exploration goal
func (n *Navigator) startExploration() {
	currentPos := n.spatial.GetPosition()
	
	// Create random exploration target
	// In real implementation, use intelligent exploration
	target := spatial.NewPosition()
	for dim, val := range currentPos.Dimensions {
		// Small random offset
		offset := 0.1 // Would be random in real implementation
		target.SetDimension(dim, val+offset)
	}

	goal := &NavigationGoal{
		ID:       uuid.New().String(),
		Name:     "Exploration",
		Target:   target,
		Priority: 0.3,
		Type:     "exploration",
	}

	n.currentPath = n.planPath(goal)
}

// GetMetrics returns navigator metrics
func (n *Navigator) GetMetrics() map[string]interface{} {
	n.mu.RLock()
	defer n.mu.RUnlock()

	var currentGoalName string
	if n.currentPath != nil && n.currentPath.Goal != nil {
		currentGoalName = n.currentPath.Goal.Name
	}

	return map[string]interface{}{
		"goals_completed":    n.goalsCompleted,
		"goals_abandoned":    n.goalsAbandoned,
		"goals_queued":       len(n.goalQueue),
		"current_goal":       currentGoalName,
		"total_nav_distance": n.totalNavDistance,
		"navigation_cycles":  n.navigationCycles,
		"running":            n.running,
	}
}
