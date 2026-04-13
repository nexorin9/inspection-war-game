package reporter

import (
	"encoding/json"
	"strings"
	"testing"

	"inspection-war-game/internal/models"
)

func TestNewLedgerReporter(t *testing.T) {
	r := NewLedgerReporter()
	if r == nil {
		t.Error("NewLedgerReporter should not return nil")
	}
}

func TestBuildClauseRanking(t *testing.T) {
	r := NewLedgerReporter()

	items := []models.PriorityItem{
		{ClauseID: "1.1.1", ClauseName: "依法执业", Category: "依法执业", Chapter: "第一章", OmissionScore: 0.3, IsCore: true},
		{ClauseID: "2.1.1", ClauseName: "患者安全", Category: "患者安全", Chapter: "第二章", OmissionScore: 0.8, IsCore: true},
		{ClauseID: "3.1.1", ClauseName: "人力资源", Category: "人力资源", Chapter: "第三章", OmissionScore: 0.5, IsCore: false},
	}

	ranking := r.BuildClauseRanking(items)

	if len(ranking) != 3 {
		t.Errorf("expected 3 ranking items, got %d", len(ranking))
	}

	// Should be sorted by omission score descending
	if ranking[0].OmissionScore != 0.8 {
		t.Errorf("expected first item score 0.8, got %f", ranking[0].OmissionScore)
	}
	if ranking[1].OmissionScore != 0.5 {
		t.Errorf("expected second item score 0.5, got %f", ranking[1].OmissionScore)
	}
	if ranking[2].OmissionScore != 0.3 {
		t.Errorf("expected third item score 0.3, got %f", ranking[2].OmissionScore)
	}

	// Check ranks
	for i, item := range ranking {
		if item.Rank != i+1 {
			t.Errorf("expected rank %d, got %d", i+1, item.Rank)
		}
	}
}

func TestBuildClauseRanking_Empty(t *testing.T) {
	r := NewLedgerReporter()
	ranking := r.BuildClauseRanking([]models.PriorityItem{})
	if len(ranking) != 0 {
		t.Errorf("expected 0 ranking items, got %d", len(ranking))
	}
}

func TestBuildRemediationList(t *testing.T) {
	r := NewLedgerReporter()

	items := []models.PriorityItem{
		{ClauseID: "1.1.1", ClauseName: "依法执业", OmissionScore: 0.8, IsCore: true, Remediation: "立即整改"},
		{ClauseID: "2.1.1", ClauseName: "患者安全", OmissionScore: 0.3, IsCore: false, Remediation: "常规改进"},
	}

	remediation := r.BuildRemediationList(items)

	if len(remediation) != 2 {
		t.Errorf("expected 2 remediation items, got %d", len(remediation))
	}

	// First item should be high priority (score 0.8 + core)
	if remediation[0].Priority != "紧急优先" {
		t.Errorf("expected priority '紧急优先', got '%s'", remediation[0].Priority)
	}

	// Second item should be low priority (score 0.3, not core)
	if remediation[1].Priority != "低优先级" {
		t.Errorf("expected priority '低优先级', got '%s'", remediation[1].Priority)
	}

	// Check deadlines
	if remediation[0].Deadline != "3个工作日内" {
		t.Errorf("expected deadline '3个工作日内', got '%s'", remediation[0].Deadline)
	}
}

func TestBuildSummary(t *testing.T) {
	r := NewLedgerReporter()

	items := []models.PriorityItem{
		{OmissionScore: 0.8, IsCore: true},
		{OmissionScore: 0.5, IsCore: true},
		{OmissionScore: 0.3, IsCore: false},
		{OmissionScore: 0.2, IsCore: false},
	}

	summary := r.BuildSummary(items, 10)

	if summary.TotalClauses != 10 {
		t.Errorf("expected TotalClauses 10, got %d", summary.TotalClauses)
	}
	if summary.HighRiskCount != 1 {
		t.Errorf("expected HighRiskCount 1, got %d", summary.HighRiskCount)
	}
	if summary.MediumRiskCount != 1 {
		t.Errorf("expected MediumRiskCount 1, got %d", summary.MediumRiskCount)
	}
	if summary.LowRiskCount != 2 {
		t.Errorf("expected LowRiskCount 2, got %d", summary.LowRiskCount)
	}
	if summary.CoreClauseCount != 2 {
		t.Errorf("expected CoreClauseCount 2, got %d", summary.CoreClauseCount)
	}

	// Avg = (0.8 + 0.5 + 0.3 + 0.2) / 4 = 0.45
	expectedAvg := 0.45
	if summary.AvgOmissionScore != expectedAvg {
		t.Errorf("expected AvgOmissionScore %f, got %f", expectedAvg, summary.AvgOmissionScore)
	}
}

func TestBuildSummary_Empty(t *testing.T) {
	r := NewLedgerReporter()
	summary := r.BuildSummary([]models.PriorityItem{}, 0)

	if summary.TotalClauses != 0 {
		t.Errorf("expected TotalClauses 0, got %d", summary.TotalClauses)
	}
	if summary.AvgOmissionScore != 0 {
		t.Errorf("expected AvgOmissionScore 0, got %f", summary.AvgOmissionScore)
	}
	if summary.PredictedPassRate != 1.0 {
		t.Errorf("expected PredictedPassRate 1.0, got %f", summary.PredictedPassRate)
	}
}

func TestFormatTextReport(t *testing.T) {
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

	text := r.FormatTextReport(report)

	// Check that key elements are present
	if !strings.Contains(text, "TEST-001") {
		t.Error("report should contain scenario ID")
	}
	if !strings.Contains(text, "测试场景") {
		t.Error("report should contain scenario name")
	}
	if !strings.Contains(text, "1.1.1") {
		t.Error("report should contain clause ID")
	}
	if !strings.Contains(text, "依法执业") {
		t.Error("report should contain clause name")
	}
	if !strings.Contains(text, "高风险") {
		t.Error("report should contain risk tag")
	}
	if !strings.Contains(text, "紧急优先") {
		t.Error("report should contain priority")
	}
}

func TestFormatJSONReport(t *testing.T) {
	r := NewLedgerReporter()

	report := &LedgerReport{
		ScenarioID:   "TEST-001",
		ScenarioName: "测试场景",
		Summary: &LedgerSummary{
			TotalClauses:    5,
			HighRiskCount:   1,
			MediumRiskCount: 1,
			LowRiskCount:    3,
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
}

func TestFormatJSONReport_Invalid(t *testing.T) {
	r := NewLedgerReporter()

	// Test with nil summary to ensure JSON marshaling handles it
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

func TestGetRiskTag(t *testing.T) {
	r := NewLedgerReporter()

	tests := []struct {
		score    float64
		expected string
	}{
		{0.8, "【高风险】"},
		{0.7, "【高风险】"},
		{0.69, "【中风险】"},
		{0.4, "【中风险】"},
		{0.39, "【低风险】"},
		{0.1, "【低风险】"},
	}

	for _, test := range tests {
		result := r.getRiskTag(test.score)
		if result != test.expected {
			t.Errorf("getRiskTag(%f) = '%s', expected '%s'", test.score, result, test.expected)
		}
	}
}

func TestGetRiskLevel(t *testing.T) {
	r := NewLedgerReporter()

	tests := []struct {
		score    float64
		expected string
	}{
		{0.8, "高风险"},
		{0.4, "中风险"},
		{0.1, "低风险"},
	}

	for _, test := range tests {
		result := r.getRiskLevel(test.score)
		if result != test.expected {
			t.Errorf("getRiskLevel(%f) = '%s', expected '%s'", test.score, result, test.expected)
		}
	}
}

func TestGetPriority(t *testing.T) {
	r := NewLedgerReporter()

	tests := []struct {
		score    float64
		isCore   bool
		expected string
	}{
		{0.8, true, "紧急优先"},
		{0.8, false, "高优先级"},
		{0.5, false, "中优先级"},
		{0.3, false, "低优先级"},
	}

	for _, test := range tests {
		result := r.getPriority(test.score, test.isCore)
		if result != test.expected {
			t.Errorf("getPriority(%f, %v) = '%s', expected '%s'", test.score, test.isCore, result, test.expected)
		}
	}
}

func TestGetDeadline(t *testing.T) {
	r := NewLedgerReporter()

	tests := []struct {
		score    float64
		expected string
	}{
		{0.8, "3个工作日内"},
		{0.4, "7个工作日内"},
		{0.1, "30个工作日内"},
	}

	for _, test := range tests {
		result := r.getDeadline(test.score)
		if result != test.expected {
			t.Errorf("getDeadline(%f) = '%s', expected '%s'", test.score, result, test.expected)
		}
	}
}

func TestSortRankingByScore(t *testing.T) {
	r := NewLedgerReporter()

	items := []RankingItem{
		{Rank: 3, ClauseID: "1.1.1", OmissionScore: 0.3},
		{Rank: 1, ClauseID: "2.1.1", OmissionScore: 0.8},
		{Rank: 2, ClauseID: "3.1.1", OmissionScore: 0.5},
	}

	sorted := r.SortRankingByScore(items)

	// Should be sorted descending by score
	if sorted[0].OmissionScore != 0.8 {
		t.Errorf("expected first score 0.8, got %f", sorted[0].OmissionScore)
	}
	if sorted[1].OmissionScore != 0.5 {
		t.Errorf("expected second score 0.5, got %f", sorted[1].OmissionScore)
	}
	if sorted[2].OmissionScore != 0.3 {
		t.Errorf("expected third score 0.3, got %f", sorted[2].OmissionScore)
	}

	// Ranks should be updated
	if sorted[0].Rank != 1 {
		t.Errorf("expected first rank 1, got %d", sorted[0].Rank)
	}
}

func TestFilterRankingByRisk(t *testing.T) {
	r := NewLedgerReporter()

	items := []RankingItem{
		{Rank: 1, ClauseID: "1.1.1", OmissionScore: 0.8},
		{Rank: 2, ClauseID: "2.1.1", OmissionScore: 0.5},
		{Rank: 3, ClauseID: "3.1.1", OmissionScore: 0.3},
	}

	// Filter for high risk (>= 0.7)
	filtered := r.FilterRankingByRisk(items, 0.7)
	if len(filtered) != 1 {
		t.Errorf("expected 1 filtered item, got %d", len(filtered))
	}
	if filtered[0].ClauseID != "1.1.1" {
		t.Errorf("expected clause 1.1.1, got %s", filtered[0].ClauseID)
	}
}

func TestFilterRankingByChapter(t *testing.T) {
	r := NewLedgerReporter()

	items := []RankingItem{
		{Rank: 1, ClauseID: "1.1.1", Chapter: "第一章"},
		{Rank: 2, ClauseID: "2.1.1", Chapter: "第二章"},
		{Rank: 3, ClauseID: "1.2.1", Chapter: "第一章"},
	}

	filtered := r.FilterRankingByChapter(items, "第一章")
	if len(filtered) != 2 {
		t.Errorf("expected 2 filtered items, got %d", len(filtered))
	}
}

func TestFilterRankingByCategory(t *testing.T) {
	r := NewLedgerReporter()

	items := []RankingItem{
		{Rank: 1, ClauseID: "1.1.1", Category: "依法执业"},
		{Rank: 2, ClauseID: "2.1.1", Category: "患者安全"},
		{Rank: 3, ClauseID: "1.2.1", Category: "依法执业"},
	}

	filtered := r.FilterRankingByCategory(items, "依法执业")
	if len(filtered) != 2 {
		t.Errorf("expected 2 filtered items, got %d", len(filtered))
	}
}

func TestBuildReport(t *testing.T) {
	r := NewLedgerReporter()

	result := &models.EvaluationResult{
		ScenarioID:   "TEST-001",
		ScenarioName: "测试场景",
		PriorityItems: []models.PriorityItem{
			{ClauseID: "1.1.1", ClauseName: "依法执业", Category: "依法执业", Chapter: "第一章", OmissionScore: 0.8, IsCore: true, Remediation: "立即整改"},
			{ClauseID: "2.1.1", ClauseName: "患者安全", Category: "患者安全", Chapter: "第二章", OmissionScore: 0.3, IsCore: false, Remediation: "常规改进"},
		},
		Stats: &models.StatsSummary{
			TotalClauses:      2,
			HighRiskCount:     1,
			MediumRiskCount:   0,
			LowRiskCount:      1,
			AvgOmissionScore:  0.55,
			PredictedPassRate: 0.56,
		},
	}

	config := &models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 120,
	}

	report := r.BuildReport(result, config)

	if report.ScenarioID != "TEST-001" {
		t.Errorf("expected ScenarioID 'TEST-001', got '%s'", report.ScenarioID)
	}
	if report.ScenarioName != "测试场景" {
		t.Errorf("expected ScenarioName '测试场景', got '%s'", report.ScenarioName)
	}
	if report.InspectionType != models.InspectionTypeLevelReview {
		t.Errorf("expected InspectionType '等级评审', got '%s'", report.InspectionType)
	}
	if report.Duration != 120 {
		t.Errorf("expected Duration 120, got %d", report.Duration)
	}
	if len(report.Ranking) != 2 {
		t.Errorf("expected 2 ranking items, got %d", len(report.Ranking))
	}
	if len(report.Remediation) != 2 {
		t.Errorf("expected 2 remediation items, got %d", len(report.Remediation))
	}
	if report.Summary == nil {
		t.Error("expected non-nil summary")
	}
}

func TestBuildReport_SortOrder(t *testing.T) {
	r := NewLedgerReporter()

	// Items are intentionally in wrong order
	result := &models.EvaluationResult{
		ScenarioID:   "TEST-001",
		ScenarioName: "测试场景",
		PriorityItems: []models.PriorityItem{
			{ClauseID: "3.1.1", ClauseName: "低分", OmissionScore: 0.2, IsCore: false},
			{ClauseID: "1.1.1", ClauseName: "高分", OmissionScore: 0.9, IsCore: true},
			{ClauseID: "2.1.1", ClauseName: "中分", OmissionScore: 0.5, IsCore: false},
		},
		Stats: &models.StatsSummary{
			TotalClauses: 3,
		},
	}

	config := &models.WarGameConfig{}

	report := r.BuildReport(result, config)

	// Ranking should be sorted by omission score descending
	if report.Ranking[0].ClauseID != "1.1.1" {
		t.Errorf("expected first ranked clause '1.1.1', got '%s'", report.Ranking[0].ClauseID)
	}
	if report.Ranking[1].ClauseID != "2.1.1" {
		t.Errorf("expected second ranked clause '2.1.1', got '%s'", report.Ranking[1].ClauseID)
	}
	if report.Ranking[2].ClauseID != "3.1.1" {
		t.Errorf("expected third ranked clause '3.1.1', got '%s'", report.Ranking[2].ClauseID)
	}

	// Remediation should also be sorted
	if report.Remediation[0].ClauseID != "1.1.1" {
		t.Errorf("expected first remediation clause '1.1.1', got '%s'", report.Remediation[0].ClauseID)
	}
}
