package engine

import (
	"testing"

	"inspection-war-game/internal/clause"
	"inspection-war-game/internal/models"
	"inspection-war-game/internal/reporter"
)

// TestIntegrationLevelReviewFlow tests the complete flow for level review inspection
func TestIntegrationLevelReviewFlow(t *testing.T) {
	// Step 1: Load clause database
	db := clause.SeedData(nil)
	if len(db.GetAllClauses()) == 0 {
		t.Fatal("clause database is empty")
	}

	// Step 2: Create generator with seed
	generator := NewScenarioGenerator(db, 42)

	// Step 3: Create config
	config := &models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 120,
		Seed:     42,
	}

	// Step 4: Generate scenarios
	scenarios := generator.GenerateScenario(*config)
	if len(scenarios) == 0 {
		t.Fatal("no scenarios generated")
	}

	// Step 5: Evaluate clause priorities
	prioritizer := NewClausePrioritizer()
	allClauses := db.GetAllClauses()

	// Register some correlations
	prioritizer.RegisterCorrelation("2.1.1", []string{"2.1.2", "2.1.3"})
	prioritizer.RegisterCorrelation("2.2.1", []string{"2.2.2"})

	clauseScores := make(map[string]float64)
	for _, c := range allClauses {
		score := prioritizer.EvaluateClausePriority(c)
		clauseScores[c.ID] = score
		if score < 0 || score > 1 {
			t.Errorf("clause %s score %f out of bounds [0,1]", c.ID, score)
		}
	}

	// Step 6: Build result for report
	result := models.NewEvaluationResult("test-session")
	for _, c := range allClauses {
		score := clauseScores[c.ID]
		item := models.NewPriorityItem(c.ID, c.Name, c.Category, c.Chapter, "建议整改", score, c.IsCore)
		result.PriorityItems = append(result.PriorityItems, item)
	}
	result.Stats = &models.StatsSummary{
		TotalClauses:      len(allClauses),
		HighRiskCount:     5,
		MediumRiskCount:   10,
		LowRiskCount:      41,
		AvgOmissionScore:  0.35,
		PredictedPassRate: 0.75,
	}

	// Step 7: Build report
	ledgerReporter := reporter.NewLedgerReporter()
	report := ledgerReporter.BuildReport(result, config)

	if report == nil {
		t.Fatal("report is nil")
	}

	if report.ScenarioID == "" {
		t.Error("report ScenarioID is empty")
	}
}

// TestIntegrationSpotCheckFlow tests the complete flow for spot check inspection
func TestIntegrationSpotCheckFlow(t *testing.T) {
	db := clause.SeedData(nil)
	generator := NewScenarioGenerator(db, 42)

	config := &models.WarGameConfig{
		Type:     models.InspectionTypeSpotCheck,
		Duration: 90,
		Seed:     42,
	}

	scenarios := generator.GenerateScenario(*config)
	if len(scenarios) == 0 {
		t.Fatal("no scenarios generated for spot check")
	}

	// Spot check should favor site visits and interviews
	siteCount := 0
	interviewCount := 0
	for _, s := range scenarios {
		if s.Type == models.ScenarioTypeSiteVisit {
			siteCount++
		}
		if s.Type == models.ScenarioTypeInterview {
			interviewCount++
		}
	}

	if siteCount == 0 && interviewCount == 0 {
		t.Error("spot check should generate site visit or interview scenarios")
	}
}

// TestIntegrationReproducibility tests that the same seed produces identical results
func TestIntegrationReproducibility(t *testing.T) {
	runWorkflow := func(seed int64) (scenarioCount int, scenarioIDs []string) {
		db := clause.SeedData(nil)
		generator := NewScenarioGenerator(db, seed)

		config := models.WarGameConfig{
			Type:     models.InspectionTypeLevelReview,
			Duration: 120,
			Seed:     seed,
		}

		scenarios := generator.GenerateScenario(config)

		scenarioIDs = []string{}
		for _, s := range scenarios {
			scenarioIDs = append(scenarioIDs, s.ID)
		}

		return len(scenarios), scenarioIDs
	}

	// Run twice with same seed
	count1, ids1 := runWorkflow(12345)
	count2, ids2 := runWorkflow(12345)

	if count1 != count2 {
		t.Errorf("reproducibility failed: first run got %d scenarios, second got %d", count1, count2)
	}

	if len(ids1) != len(ids2) {
		t.Errorf("reproducibility failed: first run got %d scenario IDs, second got %d", len(ids1), len(ids2))
	}

	// Scenario IDs should be identical when using the same seed
	for i := range ids1 {
		if ids1[i] != ids2[i] {
			t.Errorf("reproducibility failed at index %d: %s vs %s", i, ids1[i], ids2[i])
		}
	}
}

// TestIntegrationDifferentSeedsProduceDifferentResults tests that different seeds produce different results
func TestIntegrationDifferentSeedsProduceDifferentResults(t *testing.T) {
	config := models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 120,
	}

	// Generate with seed 1
	db := clause.SeedData(nil)
	generator1 := NewScenarioGenerator(db, 1)
	scenarios1 := generator1.GenerateScenario(config)

	// Generate with seed 2
	generator2 := NewScenarioGenerator(db, 2)
	scenarios2 := generator2.GenerateScenario(config)

	// Compare scenario IDs
	ids1 := make(map[string]bool)
	for _, s := range scenarios1 {
		ids1[s.ID] = true
	}

	different := false
	for _, s := range scenarios2 {
		if !ids1[s.ID] {
			different = true
			break
		}
	}

	if !different && len(scenarios1) > 0 && len(scenarios2) > 0 {
		t.Error("different seeds produced identical scenario IDs")
	}
}

// TestIntegrationEdgeCaseEmptyDatabase tests handling of empty clause database
func TestIntegrationEdgeCaseEmptyDatabase(t *testing.T) {
	db := clause.SeedData([]models.Clause{})
	generator := NewScenarioGenerator(db, 42)

	config := models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 120,
	}

	scenarios := generator.GenerateScenario(config)

	// Should return empty scenarios
	if len(scenarios) != 0 {
		t.Errorf("empty database produced %d scenarios, want 0", len(scenarios))
	}
}

// TestIntegrationEdgeCaseVeryShortDuration tests handling of very short duration
func TestIntegrationEdgeCaseVeryShortDuration(t *testing.T) {
	db := clause.SeedData(nil)
	generator := NewScenarioGenerator(db, 42)

	config := models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 1, // very short
	}

	scenarios := generator.GenerateScenario(config)

	// Should still produce at least 1 scenario
	if len(scenarios) < 1 {
		t.Errorf("duration 1 produced %d scenarios, want >= 1", len(scenarios))
	}
}

// TestIntegrationEdgeCaseVeryLongDuration tests handling of very long duration
func TestIntegrationEdgeCaseVeryLongDuration(t *testing.T) {
	db := clause.SeedData(nil)
	generator := NewScenarioGenerator(db, 42)

	config := models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 1000, // very long
	}

	scenarios := generator.GenerateScenario(config)

	// Should produce scenarios, but limited by clause count
	allClauses := db.GetAllClauses()
	if len(scenarios) > len(allClauses)/3 {
		t.Errorf("too many scenarios: %d, expected at most %d", len(scenarios), len(allClauses)/3)
	}
}

// TestIntegrationPriorityCalculationWithCorrelations tests priority calculation with clause correlations
func TestIntegrationPriorityCalculationWithCorrelations(t *testing.T) {
	prioritizer := NewClausePrioritizer()

	// Register correlations: clause A failure affects B and C
	prioritizer.RegisterCorrelation("1.1.1", []string{"1.1.2", "1.1.3"})

	// Clause 1.1.1 with 50% history rate and no correlations
	clauseA := models.Clause{ID: "1.1.1", Name: "Clause A", HistoryRate: 0.5, IsCore: false}
	scoreA := prioritizer.EvaluateClausePriority(clauseA)
	// base = 0.5, correlation = 0.1 (2 targets * 0.05), core = 0, total = 0.6

	if scoreA < 0.55 || scoreA > 0.65 {
		t.Errorf("clause A score = %f, expected around 0.6", scoreA)
	}

	// Clause 1.1.2 with same rate but is correlated FROM A
	clauseB := models.Clause{ID: "1.1.2", Name: "Clause B", HistoryRate: 0.5, IsCore: false}
	scoreB := prioritizer.EvaluateClausePriority(clauseB)
	// base = 0.5, correlation = 0 (not registered as source), total = 0.5

	if scoreB != 0.5 {
		t.Errorf("clause B score = %f, expected 0.5", scoreB)
	}
}

// TestIntegrationCoreClauseScoring tests that core clauses get higher priority
func TestIntegrationCoreClauseScoring(t *testing.T) {
	prioritizer := NewClausePrioritizer()

	// Two identical clauses, one core, one not
	nonCore := models.Clause{ID: "1", Name: "Non-core", HistoryRate: 0.5, IsCore: false}
	core := models.Clause{ID: "2", Name: "Core", HistoryRate: 0.5, IsCore: true}

	scoreNonCore := prioritizer.EvaluateClausePriority(nonCore)
	scoreCore := prioritizer.EvaluateClausePriority(core)

	if scoreCore <= scoreNonCore {
		t.Errorf("core clause score %f should be > non-core score %f", scoreCore, scoreNonCore)
	}

	diff := scoreCore - scoreNonCore
	if diff < 0.15 || diff > 0.25 {
		t.Errorf("core bonus = %f, expected around 0.2", diff)
	}
}

// TestIntegrationReporterIntegration tests integration between engine and reporter
func TestIntegrationReporterIntegration(t *testing.T) {
	db := clause.SeedData(nil)
	generator := NewScenarioGenerator(db, 42)
	prioritizer := NewClausePrioritizer()

	config := &models.WarGameConfig{
		Type:          models.InspectionTypeLevelReview,
		Duration:      120,
		Seed:          42,
		PriorityDepts: []string{"信息科", "医务科"},
	}

	generator.GenerateScenario(*config) // Generate scenarios to exercise the code
	allClauses := db.GetAllClauses()

	clauseScores := make(map[string]float64)
	for _, c := range allClauses {
		clauseScores[c.ID] = prioritizer.EvaluateClausePriority(c)
	}

	// Build result for report
	result := models.NewEvaluationResult("integration-test")
	for _, c := range allClauses {
		score := clauseScores[c.ID]
		item := models.NewPriorityItem(c.ID, c.Name, c.Category, c.Chapter, "建议整改", score, c.IsCore)
		result.PriorityItems = append(result.PriorityItems, item)
	}
	result.Stats = &models.StatsSummary{
		TotalClauses:      len(allClauses),
		HighRiskCount:     5,
		MediumRiskCount:   10,
		LowRiskCount:      41,
		AvgOmissionScore:  0.35,
		PredictedPassRate: 0.75,
	}

	ledgerReporter := reporter.NewLedgerReporter()
	report := ledgerReporter.BuildReport(result, config)

	if report == nil {
		t.Fatal("report is nil")
	}

	// Verify report structure
	if report.ScenarioID == "" {
		t.Error("report ID is empty")
	}

	// Verify ranking is populated
	if len(report.Ranking) == 0 {
		t.Error("report ranking is empty")
	}

	// Verify ranking is sorted by omission score descending
	for i := 1; i < len(report.Ranking); i++ {
		if report.Ranking[i].OmissionScore > report.Ranking[i-1].OmissionScore {
			t.Error("ranking is not sorted by omission score descending")
		}
	}
}

// TestIntegrationAllScenarioTypes tests that all scenario types can be generated
func TestIntegrationAllScenarioTypes(t *testing.T) {
	db := clause.SeedData(nil)
	generator := NewScenarioGenerator(db, 42)

	config := models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 300, // long enough to generate all types
	}

	scenarios := generator.GenerateScenario(config)

	typeCount := make(map[models.ScenarioType]int)
	for _, s := range scenarios {
		typeCount[s.Type]++
	}

	// Level review should generate all three types
	if typeCount[models.ScenarioTypeDocReview] == 0 {
		t.Error("no DocReview scenarios generated")
	}
	if typeCount[models.ScenarioTypeSiteVisit] == 0 {
		t.Error("no SiteVisit scenarios generated")
	}
	if typeCount[models.ScenarioTypeInterview] == 0 {
		t.Error("no Interview scenarios generated")
	}
}

// TestIntegrationClauseIDsValid tests that all clause IDs in scenarios exist in database
func TestIntegrationClauseIDsValid(t *testing.T) {
	db := clause.SeedData(nil)
	generator := NewScenarioGenerator(db, 42)

	config := models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 180,
	}

	scenarios := generator.GenerateScenario(config)
	allClauses := db.GetAllClauses()

	// Build set of valid clause IDs
	validIDs := make(map[string]bool)
	for _, c := range allClauses {
		validIDs[c.ID] = true
	}

	// Check all scenario clause IDs
	for _, s := range scenarios {
		for _, clauseID := range s.Clauses {
			if !validIDs[clauseID] {
				t.Errorf("scenario %s references invalid clause ID: %s", s.ID, clauseID)
			}
		}
	}
}

// TestIntegrationDurationCalculation tests that total scenario duration matches config
func TestIntegrationDurationCalculation(t *testing.T) {
	db := clause.SeedData(nil)
	generator := NewScenarioGenerator(db, 42)

	config := models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 120,
	}

	scenarios := generator.GenerateScenario(config)

	totalDuration := 0
	for _, s := range scenarios {
		totalDuration += s.Duration
	}

	// Total duration should be reasonable relative to config
	// (Not exact, but shouldn't be way off)
	if totalDuration < config.Duration/2 {
		t.Errorf("total scenario duration %d is much less than config %d", totalDuration, config.Duration)
	}
	if totalDuration > config.Duration*3 {
		t.Errorf("total scenario duration %d is much more than config %d", totalDuration, config.Duration)
	}
}

// TestIntegrationMixedScenario tests mixed scenario generation
func TestIntegrationMixedScenario(t *testing.T) {
	db := clause.SeedData(nil)
	generator := NewScenarioGenerator(db, 42)

	// Create individual scenarios
	docScenario := models.Scenario{
		ID:       "DOC-1",
		Name:     "文档审查",
		Type:     models.ScenarioTypeDocReview,
		Clauses:  []string{"1.1.1", "1.1.2"},
		Duration: 20,
		Methods:  []string{"查阅"},
	}
	siteScenario := models.Scenario{
		ID:       "SITE-1",
		Name:     "现场走访",
		Type:     models.ScenarioTypeSiteVisit,
		Clauses:  []string{"2.1.1"},
		Duration: 25,
		Methods:  []string{"查看"},
	}

	combined := generator.combineScenarios([]models.Scenario{docScenario, siteScenario})

	if combined.Type != models.ScenarioTypeMixed {
		t.Errorf("combined type = %s, want Mixed", combined.Type)
	}

	if len(combined.Clauses) != 3 {
		t.Errorf("combined has %d clauses, want 3", len(combined.Clauses))
	}

	if combined.Duration != 45 {
		t.Errorf("combined duration = %d, want 45", combined.Duration)
	}

	// Methods should be deduplicated
	for i, m := range combined.Methods {
		for j := i + 1; j < len(combined.Methods); j++ {
			if m == combined.Methods[j] {
				t.Errorf("combined methods contain duplicate: %s", m)
			}
		}
	}
}
