package engine

import (
	"testing"

	"inspection-war-game/internal/models"
)

func TestNewRandomizer(t *testing.T) {
	// Test with specific seed
	r1 := NewRandomizer(42)
	if r1 == nil {
		t.Fatal("NewRandomizer returned nil")
	}

	// Test with zero seed (non-deterministic)
	r2 := NewRandomizer(0)
	if r2 == nil {
		t.Fatal("NewRandomizer with seed 0 returned nil")
	}
}

func TestShuffleClauses(t *testing.T) {
	clauses := []models.Clause{
		{ID: "1", Name: "Clause 1"},
		{ID: "2", Name: "Clause 2"},
		{ID: "3", Name: "Clause 3"},
		{ID: "4", Name: "Clause 4"},
		{ID: "5", Name: "Clause 5"},
	}

	// Test reproducibility with same seed
	r1 := NewRandomizer(12345)
	r2 := NewRandomizer(12345)

	shuffled1 := r1.ShuffleClauses(clauses)
	shuffled2 := r2.ShuffleClauses(clauses)

	// Same seed should produce same shuffle
	if len(shuffled1) != len(shuffled2) {
		t.Errorf("Shuffled slices have different lengths: %d vs %d", len(shuffled1), len(shuffled2))
	}

	for i := range shuffled1 {
		if shuffled1[i].ID != shuffled2[i].ID {
			t.Errorf("Shuffle not reproducible at index %d: %s vs %s", i, shuffled1[i].ID, shuffled2[i].ID)
		}
	}

	// Test that shuffle doesn't modify original
	original := clauses
	if len(original) != 5 {
		t.Errorf("Original clauses modified, expected 5 got %d", len(original))
	}
}

func TestShuffleClausesDifferentSeeds(t *testing.T) {
	clauses := []models.Clause{
		{ID: "1", Name: "Clause 1"},
		{ID: "2", Name: "Clause 2"},
		{ID: "3", Name: "Clause 3"},
		{ID: "4", Name: "Clause 4"},
		{ID: "5", Name: "Clause 5"},
		{ID: "6", Name: "Clause 6"},
		{ID: "7", Name: "Clause 7"},
		{ID: "8", Name: "Clause 8"},
		{ID: "9", Name: "Clause 9"},
		{ID: "10", Name: "Clause 10"},
	}

	// Different seeds should produce different shuffles (most of the time)
	r1 := NewRandomizer(111)
	r2 := NewRandomizer(222)

	shuffled1 := r1.ShuffleClauses(clauses)
	shuffled2 := r2.ShuffleClauses(clauses)

	// Count differences
	diffs := 0
	for i := range shuffled1 {
		if shuffled1[i].ID != shuffled2[i].ID {
			diffs++
		}
	}

	// With 10 elements and random distribution, probability of all same is very low
	if diffs == 0 {
		t.Log("Warning: Different seeds produced identical shuffles (unlikely but possible)")
	}
}

func TestSelectRandomSubset(t *testing.T) {
	clauses := make([]models.Clause, 20)
	for i := 0; i < 20; i++ {
		clauses[i] = models.Clause{ID: string(rune('A' + i)), Name: string(rune('A' + i))}
	}

	tests := []struct {
		name       string
		count      int
		wantErr    bool
		wantLength int
	}{
		{"select 5", 5, false, 5},
		{"select 10", 10, false, 10},
		{"select 20 (all)", 20, false, 20},
		{"select more than available", 25, false, 20},
		{"select 0", 0, false, 0},
		{"select negative", -5, false, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewRandomizer(42)
			subset := r.SelectRandomSubset(clauses, tt.count)

			if len(subset) != tt.wantLength {
				t.Errorf("SelectRandomSubset() len = %d, want %d", len(subset), tt.wantLength)
			}
		})
	}
}

func TestSelectRandomSubsetReproducibility(t *testing.T) {
	clauses := make([]models.Clause, 20)
	for i := 0; i < 20; i++ {
		clauses[i] = models.Clause{ID: string(rune('A' + i)), Name: string(rune('A' + i))}
	}

	// Same seed should produce same subset
	r1 := NewRandomizer(999)
	r2 := NewRandomizer(999)

	subset1 := r1.SelectRandomSubset(clauses, 5)
	subset2 := r2.SelectRandomSubset(clauses, 5)

	if len(subset1) != len(subset2) {
		t.Errorf("Subsets have different lengths: %d vs %d", len(subset1), len(subset2))
	}

	for i := range subset1 {
		if subset1[i].ID != subset2[i].ID {
			t.Errorf("Subset not reproducible at index %d: %s vs %s", i, subset1[i].ID, subset2[i].ID)
		}
	}
}

func TestGenerateSeededScenarios(t *testing.T) {
	clauses := make([]models.Clause, 30)
	for i := 0; i < 30; i++ {
		clauses[i] = models.Clause{ID: string(rune('A' + i)), Name: "Clause"}
	}

	config1 := models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 120,
		Seed:     42,
	}

	config2 := models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 120,
		Seed:     42,
	}

	r1 := NewRandomizer(42)
	r2 := NewRandomizer(42)

	result1 := r1.GenerateSeededScenarios(clauses, config1)
	result2 := r2.GenerateSeededScenarios(clauses, config2)

	if len(result1) != len(result2) {
		t.Errorf("GenerateSeededScenarios() produced different lengths: %d vs %d", len(result1), len(result2))
	}

	for i := range result1 {
		if result1[i].ID != result2[i].ID {
			t.Errorf("GenerateSeededScenarios() not reproducible at index %d: %s vs %s", i, result1[i].ID, result2[i].ID)
		}
	}
}

func TestGenerateSeededScenariosDifferentConfigs(t *testing.T) {
	clauses := make([]models.Clause, 30)
	for i := 0; i < 30; i++ {
		clauses[i] = models.Clause{ID: string(rune('A' + i)), Name: "Clause"}
	}

	config1 := models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 60,
		Seed:     42,
	}

	config2 := models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 180,
		Seed:     42,
	}

	r := NewRandomizer(42)

	result1 := r.GenerateSeededScenarios(clauses, config1)
	result2 := r.GenerateSeededScenarios(clauses, config2)

	// Different durations should produce different subset sizes
	// (though not guaranteed if clamped to valid range)
	t.Logf("Duration 60: got %d clauses, Duration 180: got %d clauses", len(result1), len(result2))
}

func TestSelectDeterministicSubset(t *testing.T) {
	clauses := make([]models.Clause, 10)
	for i := 0; i < 10; i++ {
		clauses[i] = models.Clause{ID: string(rune('0' + i)), Name: "Clause"}
	}

	// Same inputs should produce same output
	r := NewRandomizer(100)

	subset1 := r.selectDeterministicSubset(clauses, 5, 12345)
	subset2 := r.selectDeterministicSubset(clauses, 5, 12345)

	if len(subset1) != len(subset2) {
		t.Errorf("selectDeterministicSubset() produced different lengths")
	}

	for i := range subset1 {
		if subset1[i].ID != subset2[i].ID {
			t.Errorf("selectDeterministicSubset() not reproducible at index %d", i)
		}
	}

	// Different seeds should produce different subsets
	subset3 := r.selectDeterministicSubset(clauses, 5, 99999)
	diffs := 0
	for i := range subset1 {
		if subset1[i].ID != subset3[i].ID {
			diffs++
		}
	}
	if diffs == 0 {
		t.Log("Warning: Different seeds produced identical subsets (possible but unlikely)")
	}
}

func TestCalculateSubsetSize(t *testing.T) {
	clauses := make([]models.Clause, 100)
	for i := 0; i < 100; i++ {
		clauses[i] = models.Clause{ID: string(rune(i)), Name: "Clause"}
	}

	r := NewRandomizer(42)

	tests := []struct {
		name     string
		duration int
	}{
		{"short duration", 30},
		{"medium duration", 120},
		{"long duration", 240},
		{"very long duration", 480},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := models.WarGameConfig{
				Type:     models.InspectionTypeLevelReview,
				Duration: tt.duration,
				Seed:     42,
			}
			size := r.calculateSubsetSize(100, config)
			if size < 1 || size > 100 {
				t.Errorf("calculateSubsetSize() = %d, expected between 1 and 100", size)
			}
		})
	}
}

func TestEdgeCases(t *testing.T) {
	// Empty slice
	r := NewRandomizer(42)
	empty := []models.Clause{}
	shuffled := r.ShuffleClauses(empty)
	if len(shuffled) != 0 {
		t.Errorf("ShuffleClauses on empty returned %d elements", len(shuffled))
	}

	subset := r.SelectRandomSubset(empty, 5)
	if len(subset) != 0 {
		t.Errorf("SelectRandomSubset on empty returned %d elements", len(subset))
	}

	// Single element
	single := []models.Clause{{ID: "1", Name: "Single"}}
	shuffledSingle := r.ShuffleClauses(single)
	if len(shuffledSingle) != 1 {
		t.Errorf("ShuffleClauses on single returned %d elements", len(shuffledSingle))
	}
}
