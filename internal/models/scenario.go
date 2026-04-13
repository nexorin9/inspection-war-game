package models

// ScenarioType represents the type of inspection scenario
type ScenarioType string

const (
	ScenarioTypeDocReview ScenarioType = "文档审查"
	ScenarioTypeSiteVisit ScenarioType = "现场走访"
	ScenarioTypeInterview ScenarioType = "人员访谈"
	ScenarioTypeMixed     ScenarioType = "混合场景"
)

// Scenario represents an inspection scenario
type Scenario struct {
	ID       string       `json:"id"`
	Name     string       `json:"name"`
	Type     ScenarioType `json:"type"`
	Clauses  []string     `json:"clauses"`
	Duration int          `json:"duration"`
	Methods  []string     `json:"methods"` // 检查方式：文档/现场/访谈
}

// NewScenario creates a new Scenario instance
func NewScenario(id, name string, scenarioType ScenarioType, clauses []string, duration int) *Scenario {
	return &Scenario{
		ID:       id,
		Name:     name,
		Type:     scenarioType,
		Clauses:  clauses,
		Duration: duration,
		Methods:  []string{},
	}
}
