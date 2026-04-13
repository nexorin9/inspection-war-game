package engine

import (
	"math/rand"

	"inspection-war-game/internal/models"
)

// Randomizer provides deterministic random generation for scenarios
// Given the same seed, it will always produce the same results
type Randomizer struct {
	rng *rand.Rand
}

// NewRandomizer creates a new Randomizer with the given seed
// If seed is 0, a non-deterministic random source is used
func NewRandomizer(seed int64) *Randomizer {
	var src rand.Source
	if seed == 0 {
		src = rand.NewSource(rand.Int63())
	} else {
		src = rand.NewSource(seed)
	}
	return &Randomizer{
		rng: rand.New(src),
	}
}

// ShuffleClauses shuffles a slice of clauses using Fisher-Yates algorithm
// Returns a new slice, does not modify the original
func (r *Randomizer) ShuffleClauses(clauses []models.Clause) []models.Clause {
	result := make([]models.Clause, len(clauses))
	copy(result, clauses)

	// Fisher-Yates shuffle
	for i := len(result) - 1; i > 0; i-- {
		j := r.rng.Intn(i + 1)
		result[i], result[j] = result[j], result[i]
	}

	return result
}

// SelectRandomSubset selects a random subset of clauses
// Returns up to count clauses, or all clauses if count > len(clauses)
func (r *Randomizer) SelectRandomSubset(clauses []models.Clause, count int) []models.Clause {
	if count >= len(clauses) {
		return clauses
	}

	if count <= 0 {
		return []models.Clause{}
	}

	// Shuffle and take first 'count' elements
	shuffled := r.ShuffleClauses(clauses)
	return shuffled[:count]
}

// GenerateSeededScenarios generates a reproducible sequence of scenarios
// based on the configured seed
func (r *Randomizer) GenerateSeededScenarios(clauses []models.Clause, config models.WarGameConfig) []models.Clause {
	// Use the configured seed's modulus to get deterministic subset
	// This ensures reproducibility while varying based on config
	baseSeed := config.Seed
	if baseSeed == 0 {
		baseSeed = int64(len(clauses))
	}

	// Create a derived seed for clause selection
	derivedSeed := baseSeed + int64(len(clauses))

	// Use fixed subset selection based on seed
	subsetSize := r.calculateSubsetSize(len(clauses), config)
	if subsetSize > len(clauses) {
		subsetSize = len(clauses)
	}

	// Deterministic selection using seed
	selected := r.selectDeterministicSubset(clauses, subsetSize, derivedSeed)
	return selected
}

// selectDeterministicSubset selects a deterministic subset based on seed
func (r *Randomizer) selectDeterministicSubset(clauses []models.Clause, count int, seed int64) []models.Clause {
	if count >= len(clauses) {
		return clauses
	}

	if count <= 0 {
		return []models.Clause{}
	}

	// Create a deterministic index selection based on seed
	indices := make([]int, len(clauses))
	for i := range indices {
		indices[i] = i
	}

	// Seeded shuffle
	r.seedShuffle(indices, seed)

	result := make([]models.Clause, count)
	for i := 0; i < count; i++ {
		result[i] = clauses[indices[i]]
	}

	return result
}

// seedShuffle performs a seeded shuffle on indices
func (r *Randomizer) seedShuffle(indices []int, seed int64) {
	// Use a simple LCG for deterministic shuffling
	// X(n+1) = (a*X(n) + c) mod m
	a := int64(1103515245)
	c := int64(12345)
	m := int64(1 << 31)

	x := seed
	for i := len(indices) - 1; i > 0; i-- {
		x = (a*x + c) % m
		j := int(x) % (i + 1)
		indices[i], indices[j] = indices[j], indices[i]
	}
}

// calculateSubsetSize determines how many clauses to select based on config
func (r *Randomizer) calculateSubsetSize(totalClauses int, config models.WarGameConfig) int {
	// Default: select 30-50% of clauses based on duration
	minRatio := 0.3
	maxRatio := 0.5

	// Adjust based on duration (longer inspections can cover more clauses)
	// Assume optimal inspection covers 20-30 clauses in 120 minutes
	optimalDuration := 120
	optimalClauseCount := 25

	if config.Duration <= 0 {
		return int(float64(totalClauses) * minRatio)
	}

	ratio := float64(config.Duration) / float64(optimalDuration)
	clauseCount := int(float64(optimalClauseCount) * ratio)

	// Clamp to valid range
	if clauseCount < int(float64(totalClauses)*minRatio) {
		clauseCount = int(float64(totalClauses) * minRatio)
	}
	if clauseCount > int(float64(totalClauses)*maxRatio) {
		clauseCount = int(float64(totalClauses) * maxRatio)
	}

	if clauseCount > totalClauses {
		clauseCount = totalClauses
	}
	if clauseCount < 1 {
		clauseCount = 1
	}

	return clauseCount
}

// Clone creates a copy of the Randomizer with the same internal state
// Note: This is a shallow copy - the underlying rand.Rand is shared
func (r *Randomizer) Clone() *Randomizer {
	return &Randomizer{
		rng: r.rng,
	}
}

// GetSeed returns the current seed used by the randomizer
// Returns -1 if using non-deterministic source
func (r *Randomizer) GetSeed() int64 {
	// rand.Rand doesn't expose its seed directly
	// We return a marker indicating non-deterministic or the seed is set externally
	return -1 // Indicates internal seed state not directly accessible
}
