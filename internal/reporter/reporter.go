package reporter

// Report represents an evaluation report (alias for backward compatibility)
type Report = LedgerReport

// PriorityItem represents a high-priority clause (alias for backward compatibility)
type PriorityItem = RankingItem

// GenerateReport generates a report for the given scenario
// Deprecated: Use LedgerReporter.BuildReport instead
func GenerateReport(scenarioID string, clauses []string) *Report {
	return &Report{
		ScenarioID:   scenarioID,
		TotalClauses: len(clauses),
		ScenarioName: "Generated Report",
	}
}
