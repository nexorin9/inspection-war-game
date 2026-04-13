package reporter

import (
	"encoding/json"
	"testing"

	"inspection-war-game/internal/models"
)

func TestFormatJSONReport_ValidReport(t *testing.T) {
	r := NewLedgerReporter()

	report := &LedgerReport{
		ScenarioID:   "TEST-001",
		ScenarioName: "测试场景",
		TotalClauses: 5,
		Ranking: []RankingItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "依法执业", Category: "依法执业", Chapter: "第一章", OmissionScore: 0.8, IsCore: true},
			{Rank: 2, ClauseID: "2.1.1", ClauseName: "患者安全", Category: "患者安全", Chapter: "第二章", OmissionScore: 0.5, IsCore: false},
		},
		Remediation: []RemediationItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "依法执业", Priority: "紧急优先", Remediation: "立即整改", Deadline: "3个工作日内"},
		},
		Summary: &LedgerSummary{
			TotalClauses:      5,
			HighRiskCount:     1,
			MediumRiskCount:   1,
			LowRiskCount:      3,
			AvgOmissionScore:  0.45,
			PredictedPassRate: 0.64,
			CoreClauseCount:   2,
		},
	}

	jsonStr, err := r.FormatJSONReport(report)
	if err != nil {
		t.Errorf("FormatJSONReport should not return error: %v", err)
	}

	// Verify it's valid JSON
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		t.Errorf("FormatJSONReport should return valid JSON: %v", err)
	}

	// Check key fields
	if parsed["scenario_id"] != "TEST-001" {
		t.Errorf("expected scenario_id 'TEST-001', got '%v'", parsed["scenario_id"])
	}
	if parsed["scenario_name"] != "测试场景" {
		t.Errorf("expected scenario_name '测试场景', got '%v'", parsed["scenario_name"])
	}
	if parsed["total_clauses"].(float64) != 5 {
		t.Errorf("expected total_clauses 5, got %v", parsed["total_clauses"])
	}
}

func TestFormatJSONReport_NilSummary(t *testing.T) {
	r := NewLedgerReporter()

	report := &LedgerReport{
		ScenarioID:   "TEST-001",
		ScenarioName: "测试场景",
		Summary:      nil,
	}

	jsonStr, err := r.FormatJSONReport(report)
	if err != nil {
		t.Errorf("FormatJSONReport should not return error with nil summary: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		t.Errorf("FormatJSONReport should return valid JSON even with nil summary: %v", err)
	}
}

func TestFormatJSONReport_EmptyRanking(t *testing.T) {
	r := NewLedgerReporter()

	report := &LedgerReport{
		ScenarioID:   "TEST-001",
		ScenarioName: "测试场景",
		Ranking:      []RankingItem{},
		Summary: &LedgerSummary{
			TotalClauses: 0,
		},
	}

	jsonStr, err := r.FormatJSONReport(report)
	if err != nil {
		t.Errorf("FormatJSONReport should not return error: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		t.Errorf("FormatJSONReport should return valid JSON: %v", err)
	}

	ranking := parsed["ranking"].([]interface{})
	if len(ranking) != 0 {
		t.Errorf("expected empty ranking, got %d items", len(ranking))
	}
}

func TestFormatJSONReport_AllRiskLevels(t *testing.T) {
	r := NewLedgerReporter()

	report := &LedgerReport{
		ScenarioID:   "TEST-002",
		ScenarioName: "风险等级测试",
		Ranking: []RankingItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "高风险条款", OmissionScore: 0.8, IsCore: true},
			{Rank: 2, ClauseID: "2.1.1", ClauseName: "中风险条款", OmissionScore: 0.5, IsCore: false},
			{Rank: 3, ClauseID: "3.1.1", ClauseName: "低风险条款", OmissionScore: 0.2, IsCore: false},
		},
		Summary: &LedgerSummary{
			TotalClauses:      3,
			HighRiskCount:     1,
			MediumRiskCount:   1,
			LowRiskCount:      1,
			AvgOmissionScore:  0.5,
			PredictedPassRate: 0.6,
			CoreClauseCount:   1,
		},
	}

	jsonStr, err := r.FormatJSONReport(report)
	if err != nil {
		t.Errorf("FormatJSONReport should not return error: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		t.Errorf("FormatJSONReport should return valid JSON: %v", err)
	}

	summary := parsed["summary"].(map[string]interface{})
	if summary["high_risk_count"].(float64) != 1 {
		t.Errorf("expected high_risk_count 1, got %v", summary["high_risk_count"])
	}
	if summary["medium_risk_count"].(float64) != 1 {
		t.Errorf("expected medium_risk_count 1, got %v", summary["medium_risk_count"])
	}
	if summary["low_risk_count"].(float64) != 1 {
		t.Errorf("expected low_risk_count 1, got %v", summary["low_risk_count"])
	}
}

func TestJSONSerialization_InspectionType(t *testing.T) {
	r := NewLedgerReporter()

	report := &LedgerReport{
		ScenarioID:     "TEST-003",
		ScenarioName:   "检查类型测试",
		InspectionType: models.InspectionTypeLevelReview,
		Duration:       120,
		TotalClauses:   10,
		Ranking:        []RankingItem{},
		Remediation:    []RemediationItem{},
		Summary:        nil,
	}

	jsonStr, err := r.FormatJSONReport(report)
	if err != nil {
		t.Errorf("FormatJSONReport should not return error: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		t.Errorf("FormatJSONReport should return valid JSON: %v", err)
	}

	if parsed["inspection_type"] != "等级评审" {
		t.Errorf("expected inspection_type '等级评审', got '%v'", parsed["inspection_type"])
	}
	if parsed["duration"].(float64) != 120 {
		t.Errorf("expected duration 120, got %v", parsed["duration"])
	}
}

func TestJSONSerialization_Remediation(t *testing.T) {
	r := NewLedgerReporter()

	report := &LedgerReport{
		ScenarioID:   "TEST-004",
		ScenarioName: "整改清单测试",
		Ranking:      []RankingItem{},
		Remediation: []RemediationItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "依法执业", Priority: "紧急优先", Remediation: "立即整改", Deadline: "3个工作日内"},
			{Rank: 2, ClauseID: "2.1.1", ClauseName: "患者安全", Priority: "高优先级", Remediation: "加强培训", Deadline: "7个工作日内"},
		},
		Summary: nil,
	}

	jsonStr, err := r.FormatJSONReport(report)
	if err != nil {
		t.Errorf("FormatJSONReport should not return error: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		t.Errorf("FormatJSONReport should return valid JSON: %v", err)
	}

	remediation := parsed["remediation"].([]interface{})
	if len(remediation) != 2 {
		t.Errorf("expected 2 remediation items, got %d", len(remediation))
	}

	first := remediation[0].(map[string]interface{})
	if first["clause_id"] != "1.1.1" {
		t.Errorf("expected first remediation clause_id '1.1.1', got '%v'", first["clause_id"])
	}
	if first["priority"] != "紧急优先" {
		t.Errorf("expected first remediation priority '紧急优先', got '%v'", first["priority"])
	}
}

func TestJSONSerialization_AllCoreClauses(t *testing.T) {
	r := NewLedgerReporter()

	report := &LedgerReport{
		ScenarioID:   "TEST-005",
		ScenarioName: "核心条款测试",
		Ranking: []RankingItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "核心1", OmissionScore: 0.9, IsCore: true},
			{Rank: 2, ClauseID: "1.1.2", ClauseName: "核心2", OmissionScore: 0.8, IsCore: true},
			{Rank: 3, ClauseID: "1.1.3", ClauseName: "非核心", OmissionScore: 0.7, IsCore: false},
		},
		Summary: &LedgerSummary{
			TotalClauses:    3,
			CoreClauseCount: 2,
		},
	}

	jsonStr, err := r.FormatJSONReport(report)
	if err != nil {
		t.Errorf("FormatJSONReport should not return error: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		t.Errorf("FormatJSONReport should return valid JSON: %v", err)
	}

	ranking := parsed["ranking"].([]interface{})
	coreCount := 0
	for _, r := range ranking {
		item := r.(map[string]interface{})
		if item["is_core"].(bool) {
			coreCount++
		}
	}
	if coreCount != 2 {
		t.Errorf("expected 2 core clauses in ranking, got %d", coreCount)
	}
}

func TestJSONRoundTrip(t *testing.T) {
	r := NewLedgerReporter()

	original := &LedgerReport{
		ScenarioID:     "TEST-ROUNDTRIP",
		ScenarioName:   "往返测试",
		InspectionType: models.InspectionTypeSpotCheck,
		Duration:       90,
		TotalClauses:   15,
		Ranking: []RankingItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "测试条款", Category: "测试类别", Chapter: "第一章", OmissionScore: 0.75, RiskLevel: "高风险", IsCore: true},
		},
		Remediation: []RemediationItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "测试条款", Priority: "紧急优先", Remediation: "测试整改", Deadline: "3个工作日内"},
		},
		Summary: &LedgerSummary{
			TotalClauses:      15,
			HighRiskCount:     5,
			MediumRiskCount:   5,
			LowRiskCount:      5,
			AvgOmissionScore:  0.5,
			PredictedPassRate: 0.6,
			CoreClauseCount:   3,
		},
	}

	jsonStr, err := r.FormatJSONReport(original)
	if err != nil {
		t.Errorf("FormatJSONReport should not return error: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		t.Errorf("Should be valid JSON: %v", err)
	}

	// Re-marshal to verify no data loss
	reJSON, err := json.MarshalIndent(parsed, "", "  ")
	if err != nil {
		t.Errorf("Should be able to re-marshal: %v", err)
	}

	if len(reJSON) == 0 {
		t.Error("Re-marshaled JSON should not be empty")
	}
}

func TestFormatJSONReport_SpecialCharacters(t *testing.T) {
	r := NewLedgerReporter()

	report := &LedgerReport{
		ScenarioID:   "TEST-SPECIAL",
		ScenarioName: "特殊字符测试 <>&\"'",
		Ranking: []RankingItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "条款\"引号'", Category: "类别<>&", Chapter: "第一章", OmissionScore: 0.5, IsCore: false},
		},
		Summary: nil,
	}

	jsonStr, err := r.FormatJSONReport(report)
	if err != nil {
		t.Errorf("FormatJSONReport should not return error: %v", err)
	}

	// Should be valid JSON
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		t.Errorf("FormatJSONReport should return valid JSON with special chars: %v", err)
	}
}

func TestFormatJSONReport_EmptyReport(t *testing.T) {
	r := NewLedgerReporter()

	report := &LedgerReport{
		ScenarioID:   "",
		ScenarioName: "",
		Ranking:      []RankingItem{},
		Remediation:  []RemediationItem{},
		Summary:      nil,
	}

	jsonStr, err := r.FormatJSONReport(report)
	if err != nil {
		t.Errorf("FormatJSONReport should not return error with empty report: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		t.Errorf("FormatJSONReport should return valid JSON for empty report: %v", err)
	}
}

func TestFormatJSONReport_LargeNumbers(t *testing.T) {
	r := NewLedgerReporter()

	report := &LedgerReport{
		ScenarioID:   "TEST-LARGE",
		ScenarioName: "大数字测试",
		TotalClauses: 10000,
		Ranking:      []RankingItem{},
		Summary: &LedgerSummary{
			TotalClauses:      10000,
			HighRiskCount:     3000,
			MediumRiskCount:   4000,
			LowRiskCount:      3000,
			AvgOmissionScore:  0.45,
			PredictedPassRate: 0.64,
			CoreClauseCount:   500,
		},
	}

	jsonStr, err := r.FormatJSONReport(report)
	if err != nil {
		t.Errorf("FormatJSONReport should not return error: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		t.Errorf("FormatJSONReport should return valid JSON: %v", err)
	}

	summary := parsed["summary"].(map[string]interface{})
	if summary["total_clauses"].(float64) != 10000 {
		t.Errorf("expected total_clauses 10000, got %v", summary["total_clauses"])
	}
}

func TestFormatJSONReport_Precision(t *testing.T) {
	r := NewLedgerReporter()

	report := &LedgerReport{
		ScenarioID:   "TEST-PRECISION",
		ScenarioName: "精度测试",
		Ranking: []RankingItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "测试", OmissionScore: 0.333333333, IsCore: true},
		},
		Summary: &LedgerSummary{
			TotalClauses:      1,
			AvgOmissionScore:  0.333333333,
			PredictedPassRate: 0.733333333,
		},
	}

	jsonStr, err := r.FormatJSONReport(report)
	if err != nil {
		t.Errorf("FormatJSONReport should not return error: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		t.Errorf("FormatJSONReport should return valid JSON: %v", err)
	}

	// JSON numbers are typically floats in Go, precision should be maintained
	ranking := parsed["ranking"].([]interface{})
	score := ranking[0].(map[string]interface{})["omission_score"].(float64)
	if score != 0.333333333 {
		t.Errorf("expected omission_score 0.333333333, got %v", score)
	}
}
