package models

// EvaluationResult represents the result of a war game evaluation
type EvaluationResult struct {
	ScenarioID    string         `json:"scenario_id"`
	ScenarioName  string         `json:"scenario_name"`
	Clauses       []string       `json:"clauses"`
	PriorityItems []PriorityItem `json:"priority_items"`
	Stats         *StatsSummary  `json:"stats"`
}

// PriorityItem represents a high-priority clause to address
type PriorityItem struct {
	ClauseID      string  `json:"clause_id"`
	ClauseName    string  `json:"clause_name"`
	Category      string  `json:"category"`
	Chapter       string  `json:"chapter"`
	OmissionScore float64 `json:"omission_score"`
	Remediation   string  `json:"remediation"`
	IsCore        bool    `json:"is_core"`
}

// StatsSummary contains statistical summary of the evaluation
type StatsSummary struct {
	TotalClauses      int     `json:"total_clauses"`
	HighRiskCount     int     `json:"high_risk_count"`
	MediumRiskCount   int     `json:"medium_risk_count"`
	LowRiskCount      int     `json:"low_risk_count"`
	AvgOmissionScore  float64 `json:"avg_omission_score"`
	PredictedPassRate float64 `json:"predicted_pass_rate"`
}

// NewEvaluationResult creates a new EvaluationResult instance
func NewEvaluationResult(scenarioID string) *EvaluationResult {
	return &EvaluationResult{
		ScenarioID:    scenarioID,
		Clauses:       []string{},
		PriorityItems: []PriorityItem{},
		Stats:         &StatsSummary{},
	}
}

// NewPriorityItem creates a new PriorityItem instance
func NewPriorityItem(clauseID, clauseName, category, chapter, remediation string, omissionScore float64, isCore bool) PriorityItem {
	return PriorityItem{
		ClauseID:      clauseID,
		ClauseName:    clauseName,
		Category:      category,
		Chapter:       chapter,
		OmissionScore: omissionScore,
		Remediation:   remediation,
		IsCore:        isCore,
	}
}
