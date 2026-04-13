package server

import (
	"net/http"

	"inspection-war-game/internal/clause"
	"inspection-war-game/internal/engine"
	"inspection-war-game/internal/models"
	"inspection-war-game/internal/reporter"

	"github.com/gin-gonic/gin"
)

// AppState holds the application state shared across handlers
type AppState struct {
	db       *clause.ClauseDatabase
	gen      *engine.ScenarioGenerator
	reporter *reporter.LedgerReporter
}

// appState is the global application state
var appState *AppState

// InitAppState initializes the global application state
func InitAppState(db *clause.ClauseDatabase) {
	appState = &AppState{
		db:       db,
		gen:      engine.NewScenarioGenerator(db, 0),
		reporter: reporter.NewLedgerReporter(),
	}
}

// InitAppStateForTesting initializes the global application state for testing
func InitAppStateForTesting() {
	db := clause.SeedData(nil)
	appState = &AppState{
		db:       db,
		gen:      engine.NewScenarioGenerator(db, 0),
		reporter: reporter.NewLedgerReporter(),
	}
}

// healthHandler handles GET /api/health
func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// getClausesHandler handles GET /api/clauses
func getClausesHandler(c *gin.Context) {
	db := clause.SeedData(nil)
	clauses := db.GetAllClauses()

	c.JSON(http.StatusOK, gin.H{
		"clauses": clauses,
		"total":   len(clauses),
	})
}

// simulateHandler handles POST /api/simulate
func simulateHandler(c *gin.Context) {
	var config models.WarGameConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body: " + err.Error()})
		return
	}

	// Apply defaults if not provided
	if config.Duration == 0 {
		config.Duration = 120
	}
	if config.Type == "" {
		config.Type = models.InspectionTypeLevelReview
	}
	if config.Seed == 0 {
		config.Seed = 42
	}

	// Load clause database
	db := clause.SeedData(nil)

	// Create generator with config seed
	gen := engine.NewScenarioGenerator(db, config.Seed)

	// Generate scenarios
	scenarios := gen.GenerateScenario(config)

	// Build evaluation results for each scenario
	results := make([]interface{}, 0, len(scenarios))
	for _, s := range scenarios {
		priorityItems := buildPriorityItems(db, s.Clauses)
		stats := buildStats(priorityItems)

		result := &models.EvaluationResult{
			ScenarioID:    s.ID,
			ScenarioName:  s.Name,
			Clauses:       s.Clauses,
			PriorityItems: priorityItems,
			Stats:         stats,
		}

		// Build ledger report
		report := appState.reporter.BuildReport(result, &config)

		results = append(results, gin.H{
			"scenario": s,
			"report":   report,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"scenarios": scenarios,
		"results":   results,
		"config":    config,
	})
}

// getReportHandler handles GET /api/report/:id
func getReportHandler(c *gin.Context) {
	scenarioID := c.Param("id")
	if scenarioID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "scenario id is required"})
		return
	}

	// Generate a report for the given scenario ID
	db := clause.SeedData(nil)
	allClauses := db.GetAllClauses()

	clauseIDs := make([]string, len(allClauses))
	for i, cl := range allClauses {
		clauseIDs[i] = cl.ID
	}

	priorityItems := buildPriorityItems(db, clauseIDs)
	stats := buildStats(priorityItems)

	result := &models.EvaluationResult{
		ScenarioID:    scenarioID,
		ScenarioName:  "场景报告",
		Clauses:       clauseIDs,
		PriorityItems: priorityItems,
		Stats:         stats,
	}

	config := &models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 120,
		Seed:     42,
	}

	report := appState.reporter.BuildReport(result, config)

	c.JSON(http.StatusOK, report)
}

// exportHTMLReportHandler handles GET /api/report/:id/export/html
func exportHTMLReportHandler(c *gin.Context) {
	scenarioID := c.Param("id")
	if scenarioID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "scenario id is required"})
		return
	}

	// Generate a report for the given scenario ID
	db := clause.SeedData(nil)
	allClauses := db.GetAllClauses()

	clauseIDs := make([]string, len(allClauses))
	for i, cl := range allClauses {
		clauseIDs[i] = cl.ID
	}

	priorityItems := buildPriorityItems(db, clauseIDs)
	stats := buildStats(priorityItems)

	result := &models.EvaluationResult{
		ScenarioID:    scenarioID,
		ScenarioName:  "场景报告",
		Clauses:       clauseIDs,
		PriorityItems: priorityItems,
		Stats:         stats,
	}

	config := &models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 120,
		Seed:     42,
	}

	// Generate HTML report using FormatStandaloneHTML (no embed dependency)
	htmlReport, err := appState.reporter.FormatHTMLReportFromResult(result, config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate HTML report: " + err.Error()})
		return
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, htmlReport)
}

// buildPriorityItems builds priority items for given clause IDs
func buildPriorityItems(db *clause.ClauseDatabase, clauseIDs []string) []models.PriorityItem {
	allClauses := db.GetAllClauses()
	clauseMap := make(map[string]models.Clause)
	for _, cl := range allClauses {
		clauseMap[cl.ID] = cl
	}

	items := make([]models.PriorityItem, 0, len(clauseIDs))
	for _, id := range clauseIDs {
		if cl, ok := clauseMap[id]; ok {
			score := calculateOmissionScore(cl.HistoryRate, cl.IsCore)
			items = append(items, models.PriorityItem{
				ClauseID:      cl.ID,
				ClauseName:    cl.Name,
				Category:      cl.Category,
				Chapter:       cl.Chapter,
				OmissionScore: score,
				Remediation:   getRemediation(cl),
				IsCore:        cl.IsCore,
			})
		}
	}
	return items
}

// calculateOmissionScore calculates the omission probability score
func calculateOmissionScore(historyRate float64, isCore bool) float64 {
	score := 1.0 - historyRate
	if isCore {
		score += 0.2
	}
	if score > 1.0 {
		score = 1.0
	}
	return float64(int(score*100)) / 100
}

// getRemediation returns a remediation suggestion based on clause
func getRemediation(cl models.Clause) string {
	if cl.IsCore {
		return "【紧急】该条款为核心条款，建议立即整改，3个工作日内完成"
	}

	switch {
	case cl.HistoryRate < 0.7:
		return "该条款历史通过率较低，建议优先整改，7个工作日内完成"
	case cl.HistoryRate < 0.85:
		return "建议对照标准完善相关制度和流程，30个工作日内完成"
	default:
		return "建议定期自查，确保持续符合要求"
	}
}

// buildStats builds stats summary from priority items
func buildStats(items []models.PriorityItem) *models.StatsSummary {
	highCount := 0
	medCount := 0
	lowCount := 0
	totalScore := 0.0

	for _, item := range items {
		switch {
		case item.OmissionScore >= 0.7:
			highCount++
		case item.OmissionScore >= 0.4:
			medCount++
		default:
			lowCount++
		}
		totalScore += item.OmissionScore
	}

	avgScore := 0.0
	if len(items) > 0 {
		avgScore = totalScore / float64(len(items))
	}

	predictedPass := 1.0 - (avgScore * 0.8)

	return &models.StatsSummary{
		TotalClauses:      len(items),
		HighRiskCount:     highCount,
		MediumRiskCount:   medCount,
		LowRiskCount:      lowCount,
		AvgOmissionScore:  avgScore,
		PredictedPassRate: predictedPass,
	}
}
