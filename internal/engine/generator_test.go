package engine

import (
	"testing"

	"inspection-war-game/internal/clause"
	"inspection-war-game/internal/models"
)

func TestNewScenarioGenerator(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	if g == nil {
		t.Fatal("NewScenarioGenerator returned nil")
	}
	if g.db != db {
		t.Error("db not set correctly")
	}
	if g.seed != 42 {
		t.Errorf("seed = %d, want 42", g.seed)
	}
	if g.rng == nil {
		t.Error("rng is nil")
	}
}

func TestNewScenarioGeneratorZeroSeed(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 0)

	if g == nil {
		t.Fatal("NewScenarioGenerator with seed 0 returned nil")
	}
	if g.seed != 0 {
		t.Errorf("seed = %d, want 0", g.seed)
	}
}

func TestGenerateScenarioEmptyDatabase(t *testing.T) {
	db := clause.SeedData([]models.Clause{})
	g := NewScenarioGenerator(db, 42)

	config := models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 60,
	}

	scenarios := g.GenerateScenario(config)
	if len(scenarios) != 0 {
		t.Errorf("GenerateScenario with empty db = %d scenarios, want 0", len(scenarios))
	}
}

func TestGenerateScenarioLevelReview(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	config := models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 120,
	}

	scenarios := g.GenerateScenario(config)
	if len(scenarios) == 0 {
		t.Fatal("GenerateScenario returned 0 scenarios, want > 0")
	}

	// Check scenario types are distributed
	typeCount := make(map[models.ScenarioType]int)
	for _, s := range scenarios {
		typeCount[s.Type]++
		if s.ID == "" {
			t.Error("scenario ID is empty")
		}
		if s.Name == "" {
			t.Error("scenario Name is empty")
		}
		if s.Duration <= 0 {
			t.Error("scenario Duration should be > 0")
		}
		if len(s.Clauses) == 0 {
			t.Error("scenario Clauses should not be empty")
		}
	}

	// Should have at least doc review and site visit scenarios
	if typeCount[models.ScenarioTypeDocReview] == 0 {
		t.Error("no doc review scenarios generated")
	}
	if typeCount[models.ScenarioTypeSiteVisit] == 0 {
		t.Error("no site visit scenarios generated")
	}
}

func TestGenerateScenarioSpotCheck(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	config := models.WarGameConfig{
		Type:     models.InspectionTypeSpotCheck,
		Duration: 60,
	}

	scenarios := g.GenerateScenario(config)
	if len(scenarios) == 0 {
		t.Fatal("GenerateScenario with spot check returned 0 scenarios")
	}

	// Spot check should favor site visits and interviews
	typeCount := make(map[models.ScenarioType]int)
	for _, s := range scenarios {
		typeCount[s.Type]++
	}

	if typeCount[models.ScenarioTypeSiteVisit] == 0 {
		t.Error("spot check should generate site visit scenarios")
	}
}

func TestGenerateScenarioDefaultType(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	// Use unknown type, should default to level review
	config := models.WarGameConfig{
		Type:     "未知类型",
		Duration: 60,
	}

	scenarios := g.GenerateScenario(config)
	if len(scenarios) == 0 {
		t.Fatal("GenerateScenario with unknown type returned 0 scenarios")
	}
}

func TestCalculateScenarioCount(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	tests := []struct {
		duration    int
		clauseCount int
		wantMin     int
		wantMax     int
	}{
		{60, 50, 1, 4},   // 60/18 = 3, max 50/3 = 16, so 3
		{120, 50, 1, 7},  // 120/18 = 6, max 16, so 6
		{180, 50, 1, 10}, // 180/18 = 10, max 16, so 10
		{30, 50, 1, 2},   // 30/18 = 1, max 16, so 1
		{0, 50, 1, 1},    // 0 duration, min 1
		{120, 3, 1, 1},   // very few clauses, max is 3/3=1
	}

	for _, tt := range tests {
		result := g.calculateScenarioCount(tt.duration, tt.clauseCount)
		if result < tt.wantMin || result > tt.wantMax {
			t.Errorf("calculateScenarioCount(%d, %d) = %d, want between %d and %d",
				tt.duration, tt.clauseCount, result, tt.wantMin, tt.wantMax)
		}
	}
}

func TestDistributeScenarios(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	types := []models.ScenarioType{
		models.ScenarioTypeDocReview,
		models.ScenarioTypeSiteVisit,
		models.ScenarioTypeInterview,
	}

	// Test with 10 scenarios
	dist := g.distributeScenarios(10, types)

	total := 0
	for _, v := range dist {
		total += v
	}

	if total != 10 {
		t.Errorf("distributeScenarios total = %d, want 10", total)
	}

	// Each type should get at least floor(10/3) = 3
	for _, scenarioType := range types {
		if dist[scenarioType] < 3 {
			t.Errorf("type %s got %d, want at least 3", scenarioType, dist[scenarioType])
		}
	}
}

func TestDistributeScenariosSmallCount(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	types := []models.ScenarioType{
		models.ScenarioTypeDocReview,
		models.ScenarioTypeSiteVisit,
		models.ScenarioTypeInterview,
	}

	// Test with 1 scenario
	dist := g.distributeScenarios(1, types)
	total := 0
	for _, v := range dist {
		total += v
	}
	if total != 1 {
		t.Errorf("distributeScenarios(1) total = %d, want 1", total)
	}
}

func TestBuildDocReviewScenario(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	allClauses := db.GetAllClauses()
	scenarios := g.buildDocReviewScenario(allClauses, 3)

	if len(scenarios) == 0 {
		t.Fatal("buildDocReviewScenario returned 0 scenarios")
	}

	for _, s := range scenarios {
		if s.Type != models.ScenarioTypeDocReview {
			t.Errorf("scenario type = %s, want %s", s.Type, models.ScenarioTypeDocReview)
		}
		// Clause count varies based on available clauses matching doc review keywords
		if len(s.Clauses) == 0 {
			t.Errorf("doc review scenario has 0 clauses, expected at least 1")
		}
		if s.Duration < 20 || s.Duration > 40 {
			t.Errorf("doc review duration = %d, want 20-40", s.Duration)
		}
	}
}

func TestBuildSiteVisitScenario(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	allClauses := db.GetAllClauses()
	scenarios := g.buildSiteVisitScenario(allClauses, 3)

	if len(scenarios) == 0 {
		t.Fatal("buildSiteVisitScenario returned 0 scenarios")
	}

	for _, s := range scenarios {
		if s.Type != models.ScenarioTypeSiteVisit {
			t.Errorf("scenario type = %v, want SiteVisit", s.Type)
		}
		// Clause count varies based on available clauses
		if len(s.Clauses) == 0 {
			t.Errorf("site visit scenario has 0 clauses, expected at least 1")
		}
		if s.Duration < 25 || s.Duration > 40 {
			t.Errorf("site visit duration = %d, want 25-40", s.Duration)
		}
	}
}

func TestBuildInterviewScenario(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	allClauses := db.GetAllClauses()
	scenarios := g.buildInterviewScenario(allClauses, 3)

	if len(scenarios) == 0 {
		t.Fatal("buildInterviewScenario returned 0 scenarios")
	}

	for _, s := range scenarios {
		if s.Type != models.ScenarioTypeInterview {
			t.Errorf("scenario type = %v, want Interview", s.Type)
		}
		// Clause count varies based on available clauses matching interview keywords
		if len(s.Clauses) == 0 {
			t.Errorf("interview scenario has 0 clauses, expected at least 1")
		}
		if s.Duration < 15 || s.Duration > 30 {
			t.Errorf("interview duration = %d, want 15-30", s.Duration)
		}
	}
}

func TestCombineScenarios(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	scenarios := []models.Scenario{
		{ID: "S1", Name: "Scenario 1", Type: models.ScenarioTypeDocReview, Clauses: []string{"1.1.1", "1.1.2"}, Duration: 20},
		{ID: "S2", Name: "Scenario 2", Type: models.ScenarioTypeSiteVisit, Clauses: []string{"2.1.1", "2.1.2"}, Duration: 25},
	}

	combined := g.combineScenarios(scenarios)

	if combined.ID == "" {
		t.Error("combined scenario ID is empty")
	}
	if combined.Type != models.ScenarioTypeMixed {
		t.Errorf("combined type = %v, want Mixed", combined.Type)
	}
	if len(combined.Clauses) != 4 {
		t.Errorf("combined has %d clauses, want 4", len(combined.Clauses))
	}
	if combined.Duration != 45 {
		t.Errorf("combined duration = %d, want 45", combined.Duration)
	}
}

func TestCombineScenariosEmpty(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	combined := g.combineScenarios([]models.Scenario{})

	// Empty scenarios should return zero-valued scenario
	if combined.ID != "" {
		t.Errorf("empty combine ID = %s, want empty string", combined.ID)
	}
}

func TestFilterClausesByKeywords(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	clauses := []models.Clause{
		{ID: "1", Name: "医疗制度文件", Category: "制度"},
		{ID: "2", Name: "设备维护记录", Category: "设备"},
		{ID: "3", Name: "人员培训档案", Category: "培训"},
	}

	// Filter by "制度" keyword
	keywords := []string{"制度"}
	filtered := g.filterClausesByKeywords(clauses, keywords)

	if len(filtered) != 1 {
		t.Errorf("filterClausesByKeywords with '制度' returned %d clauses, want 1", len(filtered))
	}
	if len(filtered) > 0 && filtered[0].ID != "1" {
		t.Errorf("filtered clause ID = %s, want 1", filtered[0].ID)
	}
}

func TestFilterClausesByKeywordsNoMatch(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	clauses := []models.Clause{
		{ID: "1", Name: "医疗制度文件", Category: "制度"},
		{ID: "2", Name: "设备维护记录", Category: "设备"},
	}

	// No clauses match "xyz"
	keywords := []string{"xyz"}
	filtered := g.filterClausesByKeywords(clauses, keywords)

	// Should return all clauses when no match
	if len(filtered) != len(clauses) {
		t.Errorf("filterClausesByKeywords with no match returned %d, want %d (all)", len(filtered), len(clauses))
	}
}

func TestGroupClausesByCategory(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	clauses := []models.Clause{
		{ID: "1", Name: "Clause 1", Category: "A"},
		{ID: "2", Name: "Clause 2", Category: "B"},
		{ID: "3", Name: "Clause 3", Category: "A"},
		{ID: "4", Name: "Clause 4", Category: "B"},
		{ID: "5", Name: "Clause 5", Category: "C"},
	}

	groups := g.groupClausesByCategory(clauses)

	if len(groups) != 3 {
		t.Errorf("groupClausesByCategory has %d groups, want 3", len(groups))
	}
	if len(groups["A"]) != 2 {
		t.Errorf("group A has %d clauses, want 2", len(groups["A"]))
	}
	if len(groups["B"]) != 2 {
		t.Errorf("group B has %d clauses, want 2", len(groups["B"]))
	}
	if len(groups["C"]) != 1 {
		t.Errorf("group C has %d clauses, want 1", len(groups["C"]))
	}
}

func TestGroupClausesByChapter(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	clauses := []models.Clause{
		{ID: "1", Name: "Clause 1", Chapter: "第一章"},
		{ID: "2", Name: "Clause 2", Chapter: "第二章"},
		{ID: "3", Name: "Clause 3", Chapter: "第一章"},
	}

	groups := g.groupClausesByChapter(clauses)

	if len(groups) != 2 {
		t.Errorf("groupClausesByChapter has %d groups, want 2", len(groups))
	}
	if len(groups["第一章"]) != 2 {
		t.Errorf("group 第一章 has %d clauses, want 2", len(groups["第一章"]))
	}
	if len(groups["第二章"]) != 1 {
		t.Errorf("group 第二章 has %d clauses, want 1", len(groups["第二章"]))
	}
}

func TestGeneratorSelectRandomSubset(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	clauses := []models.Clause{
		{ID: "1"}, {ID: "2"}, {ID: "3"}, {ID: "4"}, {ID: "5"},
	}

	// Select 3 clauses
	selected := g.selectRandomSubset(clauses, 3)

	if len(selected) != 3 {
		t.Errorf("selectRandomSubset returned %d clauses, want 3", len(selected))
	}

	// Original should not be modified
	if len(clauses) != 5 {
		t.Errorf("original clauses modified, length = %d, want 5", len(clauses))
	}
}

func TestSanitizeCategory(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	// sanitizeCategory only keeps ASCII alphanumeric and underscore for ID safety
	tests := []struct {
		input string
		want  string
	}{
		{"依法执业", ""},     // Chinese characters are stripped (no ASCII bytes)
		{"患者安全(核心)", ""}, // Only Chinese chars and parens (ASCII but not alphanum/underscore)
		{"医疗质量_a", "_a"}, // Only underscore and 'a' are ASCII alphanumeric
		{"A/B*C", "ABC"}, // Only A, B, C are kept
		{"简单", ""},       // Chinese characters stripped
		{"", ""},
		{"ABC123", "ABC123"},             // All ASCII kept
		{"test_123", "test_123"},         // Underscore and alphanumeric kept
		{"_UnderScore_", "_UnderScore_"}, // underscores preserved
	}

	for _, tt := range tests {
		result := g.sanitizeCategory(tt.input)
		if result != tt.want {
			t.Errorf("sanitizeCategory(%q) = %q, want %q", tt.input, result, tt.want)
		}
	}
}

func TestDeduplicateMethods(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	methods := []string{"方法1", "方法2", "方法1", "方法3", "方法2"}
	deduped := g.deduplicateMethods(methods)

	if len(deduped) != 3 {
		t.Errorf("deduplicateMethods returned %d methods, want 3", len(deduped))
	}

	seen := make(map[string]bool)
	for _, m := range deduped {
		if seen[m] {
			t.Errorf("deduplicateMethods has duplicate: %s", m)
		}
		seen[m] = true
	}
}

func TestDeduplicateMethodsEmpty(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	deduped := g.deduplicateMethods([]string{})
	if len(deduped) != 0 {
		t.Errorf("deduplicateMethods with empty returned %d, want 0", len(deduped))
	}
}

func TestContains(t *testing.T) {
	tests := []struct {
		s      string
		substr string
		want   bool
	}{
		{"依法执业", "依法", true},
		{"医疗质量", "质量", true},
		{"患者安全", "安全", true},
		{"医院管理", "感染", false},
		{"", "", true},
		{"ABC", "", true},
		{"", "A", false},
	}

	for _, tt := range tests {
		result := contains(tt.s, tt.substr)
		if result != tt.want {
			t.Errorf("contains(%q, %q) = %v, want %v", tt.s, tt.substr, result, tt.want)
		}
	}
}

func TestGenerateScenarioReproducibility(t *testing.T) {
	db := clause.SeedData(nil)

	// Same seed should produce same number of scenarios with same IDs
	g1 := NewScenarioGenerator(db, 12345)
	g2 := NewScenarioGenerator(db, 12345)

	config := models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 120,
	}

	scenarios1 := g1.GenerateScenario(config)
	scenarios2 := g2.GenerateScenario(config)

	if len(scenarios1) != len(scenarios2) {
		t.Fatalf("different scenarios count: %d vs %d", len(scenarios1), len(scenarios2))
	}

	// Scenario IDs should be identical when using the same seed
	// because the ID is generated from category name + random number
	for i := range scenarios1 {
		if scenarios1[i].ID != scenarios2[i].ID {
			t.Errorf("scenario %d ID differs: %s vs %s", i, scenarios1[i].ID, scenarios2[i].ID)
		}
	}
}

func TestGenerateScenarioDifferentSeeds(t *testing.T) {
	db := clause.SeedData(nil)

	// Different seeds should (likely) produce different results
	g1 := NewScenarioGenerator(db, 11111)
	g2 := NewScenarioGenerator(db, 22222)

	config := models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 120,
	}

	scenarios1 := g1.GenerateScenario(config)
	scenarios2 := g2.GenerateScenario(config)

	// Different seeds should produce different scenarios (with high probability)
	// At minimum, the IDs should differ
	allSame := true
	for i := range scenarios1 {
		if i < len(scenarios2) && scenarios1[i].ID != scenarios2[i].ID {
			allSame = false
			break
		}
	}

	if allSame && len(scenarios1) > 0 {
		t.Error("different seeds produced identical scenarios (highly unlikely)")
	}
}

func TestGenerateScenarioWithZeroDuration(t *testing.T) {
	db := clause.SeedData(nil)
	g := NewScenarioGenerator(db, 42)

	config := models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 0,
	}

	scenarios := g.GenerateScenario(config)

	// With 0 duration, should still generate at least 1 scenario
	if len(scenarios) < 1 {
		t.Errorf("GenerateScenario with duration 0 returned %d scenarios, want >= 1", len(scenarios))
	}
}
