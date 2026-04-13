package engine

import (
	"math"

	"inspection-war-game/internal/models"
)

// ClausePrioritizer evaluates and prioritizes clauses based on various risk factors
type ClausePrioritizer struct {
	correlationMap map[string][]string // clause ID -> correlated clause IDs
}

// NewClausePrioritizer creates a new ClausePrioritizer
func NewClausePrioritizer() *ClausePrioritizer {
	return &ClausePrioritizer{
		correlationMap: make(map[string][]string),
	}
}

// RegisterCorrelation registers that failing sourceClause may连带 affect targetClauses
func (p *ClausePrioritizer) RegisterCorrelation(sourceClause string, targetClauses []string) {
	p.correlationMap[sourceClause] = targetClauses
}

// CalculateBasePriority calculates base priority based on historical pass rate
// Lower pass rate = higher priority (more likely to be missed)
// Returns a score from 0 to 1, higher = more likely to be missed
func (p *ClausePrioritizer) CalculateBasePriority(historyPassRate float64) float64 {
	// Invert: low pass rate means high miss probability
	// Formula: priority = 1 - pass_rate
	priority := 1.0 - historyPassRate
	if priority < 0 {
		priority = 0
	}
	if priority > 1 {
		priority = 1
	}
	return priority
}

// CalculateCorrelationPenalty calculates penalty based on clause correlations
// If a clause failing can连带 cause other clauses to fail, it gets higher penalty
func (p *ClausePrioritizer) CalculateCorrelationPenalty(clauseID string) float64 {
	targets, exists := p.correlationMap[clauseID]
	if !exists || len(targets) == 0 {
		return 0.0
	}

	// Each correlated clause adds a small penalty
	// Max correlation penalty is capped at 0.3
	penalty := float64(len(targets)) * 0.05
	if penalty > 0.3 {
		penalty = 0.3
	}
	return penalty
}

// IsCoreClausePenalty returns additional weight for core clauses
// Core clauses are more critical and have higher penalty if missed
func (p *ClausePrioritizer) IsCoreClausePenalty(isCore bool) float64 {
	if isCore {
		return 0.2 // Core clauses get +0.2 priority boost
	}
	return 0.0
}

// EvaluateClausePriority calculates the final omission probability score
// Returns 0-1 score, higher = more likely to be omitted/missed
func (p *ClausePrioritizer) EvaluateClausePriority(clause models.Clause) float64 {
	// Base priority from historical pass rate
	basePriority := p.CalculateBasePriority(clause.HistoryRate)

	// Correlation penalty
	correlationPenalty := p.CalculateCorrelationPenalty(clause.ID)

	// Core clause penalty
	corePenalty := p.IsCoreClausePenalty(clause.IsCore)

	// Combined score
	score := basePriority + correlationPenalty + corePenalty

	// Normalize to [0, 1]
	if score > 1.0 {
		score = 1.0
	}

	return math.Round(score*100) / 100 // Round to 2 decimal places
}

// EvaluateClausePriorityWithHistory evaluates clause priority with explicit history rate
// If historyRate < 0, uses clause's own HistoryRate
func (p *ClausePrioritizer) EvaluateClausePriorityWithHistory(clause models.Clause, historyRate float64) float64 {
	if historyRate < 0 {
		historyRate = clause.HistoryRate
	}

	// Base priority from historical pass rate
	basePriority := 1.0 - historyRate
	if basePriority < 0 {
		basePriority = 0
	}
	if basePriority > 1 {
		basePriority = 1
	}

	// Correlation penalty
	correlationPenalty := p.CalculateCorrelationPenalty(clause.ID)

	// Core clause penalty
	corePenalty := p.IsCoreClausePenalty(clause.IsCore)

	// Combined score
	score := basePriority + correlationPenalty + corePenalty

	// Normalize to [0, 1]
	if score > 1.0 {
		score = 1.0
	}

	return math.Round(score*100) / 100
}

// OmissionProbabilityScore is an alias for EvaluateClausePriority for clarity
// Higher score = more likely to be omitted during inspection
type OmissionProbabilityScore = float64
