package engine

import (
	"math"
	"testing"

	"inspection-war-game/internal/models"
)

// floatEquals compares two floats with tolerance for floating point precision issues
func floatEquals(a, b, epsilon float64) bool {
	return math.Abs(a-b) < epsilon
}

func TestCalculateBasePriority(t *testing.T) {
	p := NewClausePrioritizer()

	tests := []struct {
		name     string
		rate     float64
		expected float64
	}{
		{"low pass rate = high priority", 0.3, 0.7},
		{"high pass rate = low priority", 0.9, 0.1},
		{"50% pass rate", 0.5, 0.5},
		{"zero pass rate", 0.0, 1.0},
		{"100% pass rate", 1.0, 0.0},
		{"negative rate inverted", -0.1, 1.0}, // 1 - (-0.1) = 1.1, clamped to 1.0
		{"rate > 1 inverted", 1.1, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := p.CalculateBasePriority(tt.rate)
			if !floatEquals(result, tt.expected, 0.0001) {
				t.Errorf("CalculateBasePriority(%f) = %f, want %f", tt.rate, result, tt.expected)
			}
		})
	}
}

func TestIsCoreClausePenalty(t *testing.T) {
	p := NewClausePrioritizer()

	tests := []struct {
		name     string
		isCore   bool
		expected float64
	}{
		{"core clause gets penalty", true, 0.2},
		{"non-core clause gets no penalty", false, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := p.IsCoreClausePenalty(tt.isCore)
			if result != tt.expected {
				t.Errorf("IsCoreClausePenalty(%v) = %f, want %f", tt.isCore, result, tt.expected)
			}
		})
	}
}

func TestCalculateCorrelationPenalty(t *testing.T) {
	p := NewClausePrioritizer()

	// Register some correlations
	p.RegisterCorrelation("clause-A", []string{"clause-B", "clause-C"})
	p.RegisterCorrelation("clause-X", []string{"clause-Y"})

	tests := []struct {
		name     string
		clauseID string
		expected float64
	}{
		{"clause with 2 correlations", "clause-A", 0.1}, // 2 * 0.05 = 0.1
		{"clause with 1 correlation", "clause-X", 0.05}, // 1 * 0.05 = 0.05
		{"clause with no correlations", "clause-Z", 0.0},
		{"non-existent clause", "clause-W", 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := p.CalculateCorrelationPenalty(tt.clauseID)
			if result != tt.expected {
				t.Errorf("CalculateCorrelationPenalty(%s) = %f, want %f", tt.clauseID, result, tt.expected)
			}
		})
	}
}

func TestCalculateCorrelationPenaltyMaxCap(t *testing.T) {
	p := NewClausePrioritizer()

	// Register a clause with many correlations (more than 6)
	manyTargets := make([]string, 10)
	for i := 0; i < 10; i++ {
		manyTargets[i] = "target-" + string(rune('A'+i))
	}
	p.RegisterCorrelation("clause-many", manyTargets)

	result := p.CalculateCorrelationPenalty("clause-many")
	// 10 * 0.05 = 0.5, but capped at 0.3
	if result != 0.3 {
		t.Errorf("CalculateCorrelationPenalty with many correlations = %f, want 0.3 (capped)", result)
	}
}

func TestEvaluateClausePriority(t *testing.T) {
	p := NewClausePrioritizer()

	tests := []struct {
		name           string
		clause         models.Clause
		expectedMin    float64 // minimum expected value
		expectedMax    float64 // maximum expected value
		expectedEquals float64 // if non-zero, exact match expected
	}{
		{
			name:           "low pass rate non-core",
			clause:         models.Clause{ID: "1", Name: "测试条款", HistoryRate: 0.2, IsCore: false},
			expectedEquals: 0.8, // 1 - 0.2 + 0 = 0.8
		},
		{
			name:           "high pass rate non-core",
			clause:         models.Clause{ID: "2", Name: "测试条款", HistoryRate: 0.9, IsCore: false},
			expectedEquals: 0.1, // 1 - 0.9 + 0 = 0.1
		},
		{
			name:           "low pass rate core clause",
			clause:         models.Clause{ID: "3", Name: "核心条款", HistoryRate: 0.3, IsCore: true},
			expectedEquals: 0.9, // 1 - 0.3 + 0.2 = 0.9
		},
		{
			name:           "zero pass rate core clause",
			clause:         models.Clause{ID: "4", Name: "必查条款", HistoryRate: 0.0, IsCore: true},
			expectedEquals: 1.0, // 1 - 0.0 + 0.2 = 1.2, capped to 1.0
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := p.EvaluateClausePriority(tt.clause)
			if tt.expectedEquals > 0 {
				if result != tt.expectedEquals {
					t.Errorf("EvaluateClausePriority(%+v) = %f, want %f", tt.clause.ID, result, tt.expectedEquals)
				}
			} else {
				if result < tt.expectedMin || result > tt.expectedMax {
					t.Errorf("EvaluateClausePriority(%+v) = %f, want between %f and %f",
						tt.clause.ID, result, tt.expectedMin, tt.expectedMax)
				}
			}
		})
	}
}

func TestEvaluateClausePriorityWithHistory(t *testing.T) {
	p := NewClausePrioritizer()

	clause := models.Clause{ID: "test", Name: "测试", HistoryRate: 0.5, IsCore: false}

	// Override with explicit history rate
	result := p.EvaluateClausePriorityWithHistory(clause, 0.2)
	if result != 0.8 {
		t.Errorf("EvaluateClausePriorityWithHistory with rate 0.2 = %f, want 0.8", result)
	}

	// Use clause's own rate when historyRate < 0
	result = p.EvaluateClausePriorityWithHistory(clause, -1)
	if result != 0.5 {
		t.Errorf("EvaluateClausePriorityWithHistory with rate -1 = %f, want 0.5", result)
	}
}

func TestEvaluateClausePriorityWithCorrelation(t *testing.T) {
	p := NewClausePrioritizer()

	// Clause A correlates with B and C
	p.RegisterCorrelation("A", []string{"B", "C"})

	clause := models.Clause{ID: "A", Name: "条款A", HistoryRate: 0.5, IsCore: false}

	result := p.EvaluateClausePriority(clause)
	// 0.5 (base) + 0.1 (correlation: 2 * 0.05) + 0 (non-core) = 0.6
	if result != 0.6 {
		t.Errorf("EvaluateClausePriority with correlation = %f, want 0.6", result)
	}
}

func TestEvaluateClausePriorityBoundaryConditions(t *testing.T) {
	p := NewClausePrioritizer()

	tests := []struct {
		name        string
		historyRate float64
		isCore      bool
	}{
		{"min boundary: rate 0, core", 0.0, true},
		{"max boundary: rate 1, core", 1.0, true},
		{"min boundary: rate 0, non-core", 0.0, false},
		{"max boundary: rate 1, non-core", 1.0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clause := models.Clause{
				ID:          "bound",
				Name:        "边界测试",
				HistoryRate: tt.historyRate,
				IsCore:      tt.isCore,
			}
			result := p.EvaluateClausePriority(clause)
			if result < 0 || result > 1 {
				t.Errorf("EvaluateClausePriority result %f out of bounds [0, 1]", result)
			}
		})
	}
}

func TestEvaluateClausePriorityRounding(t *testing.T) {
	p := NewClausePrioritizer()

	// Test that results are rounded to 2 decimal places
	clause := models.Clause{ID: "round", Name: "测试", HistoryRate: 0.333, IsCore: false}
	result := p.EvaluateClausePriority(clause)

	// 1 - 0.333 = 0.667
	if result != 0.67 {
		t.Errorf("EvaluateClausePriority rounding = %f, want 0.67", result)
	}
}
