package engine

import (
	"fmt"
	"math/rand"

	"inspection-war-game/internal/clause"
	"inspection-war-game/internal/models"
)

// ScenarioGenerator generates inspection scenarios based on configuration
type ScenarioGenerator struct {
	db   *clause.ClauseDatabase
	rng  *rand.Rand
	seed int64
}

// NewScenarioGenerator creates a new ScenarioGenerator
func NewScenarioGenerator(db *clause.ClauseDatabase, seed int64) *ScenarioGenerator {
	src := rand.NewSource(seed)
	rng := rand.New(src)
	return &ScenarioGenerator{
		db:   db,
		rng:  rng,
		seed: seed,
	}
}

// GenerateScenario generates a list of scenarios based on the configuration
func (g *ScenarioGenerator) GenerateScenario(config models.WarGameConfig) []models.Scenario {
	allClauses := g.db.GetAllClauses()
	if len(allClauses) == 0 {
		return []models.Scenario{}
	}

	// Determine scenario count based on duration
	// Assume average 5-10 minutes per scenario
	scenarioCount := g.calculateScenarioCount(config.Duration, len(allClauses))

	// Generate scenarios based on inspection type
	switch config.Type {
	case models.InspectionTypeLevelReview:
		return g.generateLevelReviewScenarios(allClauses, scenarioCount)
	case models.InspectionTypeSpotCheck:
		return g.generateSpotCheckScenarios(allClauses, scenarioCount)
	default:
		return g.generateLevelReviewScenarios(allClauses, scenarioCount)
	}
}

// calculateScenarioCount determines how many scenarios to generate based on duration and clause count
func (g *ScenarioGenerator) calculateScenarioCount(duration int, clauseCount int) int {
	// Average time per scenario: 15-20 minutes
	avgTimePerScenario := 18
	count := duration / avgTimePerScenario

	// Limit scenarios based on available clauses (each scenario needs 3-8 clauses)
	maxScenarios := clauseCount / 3
	if count > maxScenarios {
		count = maxScenarios
	}

	if count < 1 {
		count = 1
	}

	return count
}

// generateLevelReviewScenarios generates scenarios for level hospital review
func (g *ScenarioGenerator) generateLevelReviewScenarios(allClauses []models.Clause, count int) []models.Scenario {
	scenarios := make([]models.Scenario, 0, count)

	// Distribute scenarios across three types: doc review, site visit, interview
	typeDistribution := g.distributeScenarios(count, []models.ScenarioType{
		models.ScenarioTypeDocReview,
		models.ScenarioTypeSiteVisit,
		models.ScenarioTypeInterview,
	})

	docCount := typeDistribution[models.ScenarioTypeDocReview]
	siteCount := typeDistribution[models.ScenarioTypeSiteVisit]
	interviewCount := typeDistribution[models.ScenarioTypeInterview]

	// Generate each type of scenario
	if docCount > 0 {
		scenarios = append(scenarios, g.buildDocReviewScenario(allClauses, docCount)...)
	}
	if siteCount > 0 {
		scenarios = append(scenarios, g.buildSiteVisitScenario(allClauses, siteCount)...)
	}
	if interviewCount > 0 {
		scenarios = append(scenarios, g.buildInterviewScenario(allClauses, interviewCount)...)
	}

	return scenarios
}

// generateSpotCheckScenarios generates scenarios for spot inspection (飞行检查)
func (g *ScenarioGenerator) generateSpotCheckScenarios(allClauses []models.Clause, count int) []models.Scenario {
	// Spot checks tend to be more focused and intensive
	// Usually fewer scenarios but more clauses per scenario
	scenarios := make([]models.Scenario, 0, count)

	// Spot check focuses more on site visits and interviews
	typeDistribution := g.distributeScenarios(count, []models.ScenarioType{
		models.ScenarioTypeSiteVisit,
		models.ScenarioTypeInterview,
		models.ScenarioTypeDocReview,
	})

	siteCount := typeDistribution[models.ScenarioTypeSiteVisit]
	interviewCount := typeDistribution[models.ScenarioTypeInterview]
	docCount := typeDistribution[models.ScenarioTypeDocReview]

	if siteCount > 0 {
		scenarios = append(scenarios, g.buildSiteVisitScenario(allClauses, siteCount)...)
	}
	if interviewCount > 0 {
		scenarios = append(scenarios, g.buildInterviewScenario(allClauses, interviewCount)...)
	}
	if docCount > 0 {
		scenarios = append(scenarios, g.buildDocReviewScenario(allClauses, docCount)...)
	}

	return scenarios
}

// distributeScenarios distributes scenario count across different types
func (g *ScenarioGenerator) distributeScenarios(total int, types []models.ScenarioType) map[models.ScenarioType]int {
	distribution := make(map[models.ScenarioType]int)
	perType := total / len(types)
	remainder := total % len(types)

	for _, t := range types {
		distribution[t] = perType
	}

	// Distribute remainder randomly
	for i := 0; i < remainder; i++ {
		idx := g.rng.Intn(len(types))
		distribution[types[idx]]++
	}

	return distribution
}

// buildDocReviewScenario generates document review scenarios
func (g *ScenarioGenerator) buildDocReviewScenario(allClauses []models.Clause, count int) []models.Scenario {
	scenarios := make([]models.Scenario, 0, count)

	// Filter clauses suitable for document review (typically policies, procedures, records)
	docReviewClauses := g.filterClausesForDocReview(allClauses)

	// Group clauses by category for meaningful scenarios
	categoryGroups := g.groupClausesByCategory(docReviewClauses)

	categories := make([]string, 0, len(categoryGroups))
	for cat := range categoryGroups {
		categories = append(categories, cat)
	}

	g.rng.Shuffle(len(categories), func(i, j int) {
		categories[i], categories[j] = categories[j], categories[i]
	})

	for i := 0; i < count && i < len(categories); i++ {
		cat := categories[i]
		catClauses := categoryGroups[cat]

		// Select 4-8 clauses per scenario
		numClauses := 4 + g.rng.Intn(5)
		if numClauses > len(catClauses) {
			numClauses = len(catClauses)
		}

		selected := g.selectRandomSubset(catClauses, numClauses)
		clauseIDs := make([]string, len(selected))
		for j, c := range selected {
			clauseIDs[j] = c.ID
		}

		scenario := models.Scenario{
			ID:       fmt.Sprintf("DOC-%s-%d", g.sanitizeCategory(cat), g.rng.Intn(10000)),
			Name:     fmt.Sprintf("文档审查：%s", cat),
			Type:     models.ScenarioTypeDocReview,
			Clauses:  clauseIDs,
			Duration: 20 + g.rng.Intn(20),
			Methods:  []string{"查阅制度文件", "核对记录表单", "追溯执行轨迹"},
		}
		scenarios = append(scenarios, scenario)
	}

	return scenarios
}

// buildSiteVisitScenario generates site visit scenarios
func (g *ScenarioGenerator) buildSiteVisitScenario(allClauses []models.Clause, count int) []models.Scenario {
	scenarios := make([]models.Scenario, 0, count)

	// Filter clauses suitable for site visits (typically physical inspection, equipment, environment)
	siteVisitClauses := g.filterClausesForSiteVisit(allClauses)

	// Group clauses by chapter for meaningful scenarios
	chapterGroups := g.groupClausesByChapter(siteVisitClauses)

	chapters := make([]string, 0, len(chapterGroups))
	for ch := range chapterGroups {
		chapters = append(chapters, ch)
	}

	g.rng.Shuffle(len(chapters), func(i, j int) {
		chapters[i], chapters[j] = chapters[j], chapters[i]
	})

	for i := 0; i < count && i < len(chapters); i++ {
		ch := chapters[i]
		chClauses := chapterGroups[ch]

		// Select 3-6 clauses per scenario (site visits are more focused)
		numClauses := 3 + g.rng.Intn(4)
		if numClauses > len(chClauses) {
			numClauses = len(chClauses)
		}

		selected := g.selectRandomSubset(chClauses, numClauses)
		clauseIDs := make([]string, len(selected))
		for j, c := range selected {
			clauseIDs[j] = c.ID
		}

		scenario := models.Scenario{
			ID:       fmt.Sprintf("SITE-%s-%d", g.sanitizeCategory(ch), g.rng.Intn(10000)),
			Name:     fmt.Sprintf("现场走访：%s", ch),
			Type:     models.ScenarioTypeSiteVisit,
			Clauses:  clauseIDs,
			Duration: 25 + g.rng.Intn(15),
			Methods:  []string{"现场观察", "实物检查", "人员询问", "操作演示"},
		}
		scenarios = append(scenarios, scenario)
	}

	return scenarios
}

// buildInterviewScenario generates interview scenarios
func (g *ScenarioGenerator) buildInterviewScenario(allClauses []models.Clause, count int) []models.Scenario {
	scenarios := make([]models.Scenario, 0, count)

	// Filter clauses suitable for interviews (typically staff knowledge, process understanding)
	interviewClauses := g.filterClausesForInterview(allClauses)

	// Group clauses by category for meaningful scenarios
	categoryGroups := g.groupClausesByCategory(interviewClauses)

	categories := make([]string, 0, len(categoryGroups))
	for cat := range categoryGroups {
		categories = append(categories, cat)
	}

	g.rng.Shuffle(len(categories), func(i, j int) {
		categories[i], categories[j] = categories[j], categories[i]
	})

	for i := 0; i < count && i < len(categories); i++ {
		cat := categories[i]
		catClauses := categoryGroups[cat]

		// Select 2-5 clauses per scenario (interviews are more focused)
		numClauses := 2 + g.rng.Intn(4)
		if numClauses > len(catClauses) {
			numClauses = len(catClauses)
		}

		selected := g.selectRandomSubset(catClauses, numClauses)
		clauseIDs := make([]string, len(selected))
		for j, c := range selected {
			clauseIDs[j] = c.ID
		}

		scenario := models.Scenario{
			ID:       fmt.Sprintf("INT-%s-%d", g.sanitizeCategory(cat), g.rng.Intn(10000)),
			Name:     fmt.Sprintf("人员访谈：%s", cat),
			Type:     models.ScenarioTypeInterview,
			Clauses:  clauseIDs,
			Duration: 15 + g.rng.Intn(15),
			Methods:  []string{"一对一访谈", "问答测试", "情景模拟"},
		}
		scenarios = append(scenarios, scenario)
	}

	return scenarios
}

// combineScenarios combines multiple scenarios into a mixed scenario
func (g *ScenarioGenerator) combineScenarios(scenarios []models.Scenario) models.Scenario {
	if len(scenarios) == 0 {
		return models.Scenario{}
	}

	allClauseIDs := make([]string, 0)
	methods := make([]string, 0)
	totalDuration := 0

	for _, s := range scenarios {
		allClauseIDs = append(allClauseIDs, s.Clauses...)
		methods = append(methods, s.Methods...)
		totalDuration += s.Duration
	}

	return models.Scenario{
		ID:       fmt.Sprintf("MIXED-%d", g.rng.Intn(10000)),
		Name:     "混合场景综合检查",
		Type:     models.ScenarioTypeMixed,
		Clauses:  allClauseIDs,
		Duration: totalDuration,
		Methods:  g.deduplicateMethods(methods),
	}
}

// filterClausesForDocReview filters clauses suitable for document review
func (g *ScenarioGenerator) filterClausesForDocReview(clauses []models.Clause) []models.Clause {
	// Clauses related to documentation, policies, procedures
	docKeywords := []string{"制度", "规范", "文件", "记录", "表单", "档案", "流程", "程序"}
	return g.filterClausesByKeywords(clauses, docKeywords)
}

// filterClausesForSiteVisit filters clauses suitable for site visits
func (g *ScenarioGenerator) filterClausesForSiteVisit(clauses []models.Clause) []models.Clause {
	// Clauses related to physical inspection, equipment, environment
	siteKeywords := []string{"设备", "环境", "现场", "实物", "操作", "设施", "场所", "物资"}
	return g.filterClausesByKeywords(clauses, siteKeywords)
}

// filterClausesForInterview filters clauses suitable for interviews
func (g *ScenarioGenerator) filterClausesForInterview(clauses []models.Clause) []models.Clause {
	// Clauses related to staff knowledge, process understanding
	interviewKeywords := []string{"培训", "人员", "职责", "流程", "知识", "技能", "能力", "考核"}
	filtered := g.filterClausesByKeywords(clauses, interviewKeywords)
	if len(filtered) == 0 {
		// Fallback: use all clauses if no match
		return clauses
	}
	return filtered
}

// filterClausesByKeywords filters clauses containing any of the keywords
func (g *ScenarioGenerator) filterClausesByKeywords(clauses []models.Clause, keywords []string) []models.Clause {
	result := make([]models.Clause, 0)
	for _, c := range clauses {
		for _, kw := range keywords {
			if contains(c.Name, kw) || contains(c.Category, kw) {
				result = append(result, c)
				break
			}
		}
	}
	// If no matches, return all clauses
	if len(result) == 0 {
		return clauses
	}
	return result
}

// groupClausesByCategory groups clauses by their category
func (g *ScenarioGenerator) groupClausesByCategory(clauses []models.Clause) map[string][]models.Clause {
	groups := make(map[string][]models.Clause)
	for _, c := range clauses {
		groups[c.Category] = append(groups[c.Category], c)
	}
	return groups
}

// groupClausesByChapter groups clauses by their chapter
func (g *ScenarioGenerator) groupClausesByChapter(clauses []models.Clause) map[string][]models.Clause {
	groups := make(map[string][]models.Clause)
	for _, c := range clauses {
		groups[c.Chapter] = append(groups[c.Chapter], c)
	}
	return groups
}

// selectRandomSubset selects a random subset of clauses
func (g *ScenarioGenerator) selectRandomSubset(clauses []models.Clause, count int) []models.Clause {
	if count >= len(clauses) {
		return clauses
	}

	// Create a copy to shuffle
	copyClause := make([]models.Clause, len(clauses))
	copy(copyClause, clauses)

	g.rng.Shuffle(len(copyClause), func(i, j int) {
		copyClause[i], copyClause[j] = copyClause[j], copyClause[i]
	})

	return copyClause[:count]
}

// sanitizeCategory removes special characters from category for use in ID
func (g *ScenarioGenerator) sanitizeCategory(s string) string {
	result := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' {
			result = append(result, c)
		}
	}
	return string(result)
}

// deduplicateMethods removes duplicate methods
func (g *ScenarioGenerator) deduplicateMethods(methods []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0)
	for _, m := range methods {
		if !seen[m] {
			seen[m] = true
			result = append(result, m)
		}
	}
	return result
}

// contains checks if s contains substr
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
