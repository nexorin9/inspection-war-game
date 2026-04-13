package reporter

import (
	"strings"
	"testing"

	"inspection-war-game/internal/models"
)

func TestFormatStandaloneHTML_ValidReport(t *testing.T) {
	report := &LedgerReport{
		ScenarioID:     "TEST-HTML-001",
		ScenarioName:   "HTML测试场景",
		InspectionType: models.InspectionTypeLevelReview,
		Duration:       120,
		TotalClauses:   5,
		Ranking: []RankingItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "依法执业", Category: "依法执业", Chapter: "第一章", OmissionScore: 0.8, IsCore: true},
			{Rank: 2, ClauseID: "2.1.1", ClauseName: "患者安全", Category: "患者安全", Chapter: "第二章", OmissionScore: 0.5, IsCore: false},
		},
		Remediation: []RemediationItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "依法执业", Priority: "紧急优先", Remediation: "立即整改", Deadline: "3个工作日内"},
			{Rank: 2, ClauseID: "2.1.1", ClauseName: "患者安全", Priority: "高优先级", Remediation: "加强培训", Deadline: "7个工作日内"},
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

	html, err := FormatStandaloneHTML(report)
	if err != nil {
		t.Errorf("FormatStandaloneHTML should not return error: %v", err)
	}

	// Verify it's HTML
	if !strings.Contains(html, "<!DOCTYPE html>") {
		t.Error("HTML should contain DOCTYPE declaration")
	}
	if !strings.Contains(html, "<html") {
		t.Error("HTML should contain html tag")
	}

	// Verify key content
	if !strings.Contains(html, "TEST-HTML-001") {
		t.Error("HTML should contain scenario ID")
	}
	if !strings.Contains(html, "HTML测试场景") {
		t.Error("HTML should contain scenario name")
	}
	if !strings.Contains(strings.ToLower(html), "chart.js") {
		t.Error("HTML should include Chart.js CDN")
	}
}

func TestFormatStandaloneHTML_NilSummary(t *testing.T) {
	report := &LedgerReport{
		ScenarioID:   "TEST-NIL-SUMMARY",
		ScenarioName: "空摘要测试",
		Ranking:      []RankingItem{},
		Summary:      nil,
	}

	html, err := FormatStandaloneHTML(report)
	if err != nil {
		t.Errorf("FormatStandaloneHTML should not return error with nil summary: %v", err)
	}

	if !strings.Contains(html, "<!DOCTYPE html>") {
		t.Error("HTML should be generated even with nil summary")
	}
}

func TestFormatStandaloneHTML_EmptyRanking(t *testing.T) {
	report := &LedgerReport{
		ScenarioID:   "TEST-EMPTY-RANKING",
		ScenarioName: "空排行榜测试",
		Ranking:      []RankingItem{},
		Summary: &LedgerSummary{
			TotalClauses: 0,
		},
	}

	html, err := FormatStandaloneHTML(report)
	if err != nil {
		t.Errorf("FormatStandaloneHTML should not return error: %v", err)
	}

	// Should still have table headers
	if !strings.Contains(html, "<table>") {
		t.Error("HTML should contain table element")
	}
}

func TestFormatStandaloneHTML_HighRiskClauses(t *testing.T) {
	report := &LedgerReport{
		ScenarioID:   "TEST-HIGH-RISK",
		ScenarioName: "高风险条款测试",
		Ranking: []RankingItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "高风险条款", OmissionScore: 0.9, IsCore: true},
			{Rank: 2, ClauseID: "1.1.2", ClauseName: "高风险条款2", OmissionScore: 0.75, IsCore: true},
		},
		Summary: &LedgerSummary{
			TotalClauses:      2,
			HighRiskCount:     2,
			MediumRiskCount:   0,
			LowRiskCount:      0,
			AvgOmissionScore:  0.825,
			PredictedPassRate: 0.34,
			CoreClauseCount:   2,
		},
	}

	html, err := FormatStandaloneHTML(report)
	if err != nil {
		t.Errorf("FormatStandaloneHTML should not return error: %v", err)
	}

	// Check risk tag classes
	if !strings.Contains(html, "risk-high") {
		t.Error("HTML should contain risk-high class for high risk items")
	}
	if !strings.Contains(html, "高风险") {
		t.Error("HTML should contain 高风险 label")
	}
}

func TestFormatStandaloneHTML_MediumRiskClauses(t *testing.T) {
	report := &LedgerReport{
		ScenarioID:   "TEST-MEDIUM-RISK",
		ScenarioName: "中风险条款测试",
		Ranking: []RankingItem{
			{Rank: 1, ClauseID: "2.1.1", ClauseName: "中风险条款", OmissionScore: 0.5, IsCore: false},
		},
		Summary: &LedgerSummary{
			TotalClauses:      1,
			HighRiskCount:     0,
			MediumRiskCount:   1,
			LowRiskCount:      0,
			AvgOmissionScore:  0.5,
			PredictedPassRate: 0.6,
			CoreClauseCount:   0,
		},
	}

	html, err := FormatStandaloneHTML(report)
	if err != nil {
		t.Errorf("FormatStandaloneHTML should not return error: %v", err)
	}

	if !strings.Contains(html, "risk-medium") {
		t.Error("HTML should contain risk-medium class for medium risk items")
	}
	if !strings.Contains(html, "中风险") {
		t.Error("HTML should contain 中风险 label")
	}
}

func TestFormatStandaloneHTML_LowRiskClauses(t *testing.T) {
	report := &LedgerReport{
		ScenarioID:   "TEST-LOW-RISK",
		ScenarioName: "低风险条款测试",
		Ranking: []RankingItem{
			{Rank: 1, ClauseID: "3.1.1", ClauseName: "低风险条款", OmissionScore: 0.2, IsCore: false},
		},
		Summary: &LedgerSummary{
			TotalClauses:      1,
			HighRiskCount:     0,
			MediumRiskCount:   0,
			LowRiskCount:      1,
			AvgOmissionScore:  0.2,
			PredictedPassRate: 0.84,
			CoreClauseCount:   0,
		},
	}

	html, err := FormatStandaloneHTML(report)
	if err != nil {
		t.Errorf("FormatStandaloneHTML should not return error: %v", err)
	}

	if !strings.Contains(html, "risk-low") {
		t.Error("HTML should contain risk-low class for low risk items")
	}
	if !strings.Contains(html, "低风险") {
		t.Error("HTML should contain 低风险 label")
	}
}

func TestFormatStandaloneHTML_CoreClauseTag(t *testing.T) {
	report := &LedgerReport{
		ScenarioID:   "TEST-CORE-TAG",
		ScenarioName: "核心条款标签测试",
		Ranking: []RankingItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "核心条款", OmissionScore: 0.8, IsCore: true},
			{Rank: 2, ClauseID: "2.1.1", ClauseName: "非核心条款", OmissionScore: 0.8, IsCore: false},
		},
		Summary: &LedgerSummary{
			TotalClauses:    2,
			CoreClauseCount: 1,
		},
	}

	html, err := FormatStandaloneHTML(report)
	if err != nil {
		t.Errorf("FormatStandaloneHTML should not return error: %v", err)
	}

	if !strings.Contains(html, "core-tag") {
		t.Error("HTML should contain core-tag class for core clauses")
	}
	if !strings.Contains(html, "核心") {
		t.Error("HTML should contain 核心 tag text")
	}
}

func TestFormatStandaloneHTML_RemediationPriorities(t *testing.T) {
	report := &LedgerReport{
		ScenarioID:   "TEST-REMEDIATION",
		ScenarioName: "整改清单测试",
		Ranking:      []RankingItem{},
		Remediation: []RemediationItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "紧急整改", Priority: "紧急优先", Remediation: "立即处理", Deadline: "3个工作日内"},
			{Rank: 2, ClauseID: "2.1.1", ClauseName: "高优先级", Priority: "高优先级", Remediation: "尽快处理", Deadline: "7个工作日内"},
			{Rank: 3, ClauseID: "3.1.1", ClauseName: "中优先级", Priority: "中优先级", Remediation: "计划处理", Deadline: "30个工作日内"},
		},
		Summary: nil,
	}

	html, err := FormatStandaloneHTML(report)
	if err != nil {
		t.Errorf("FormatStandaloneHTML should not return error: %v", err)
	}

	if !strings.Contains(html, "remediation-item") {
		t.Error("HTML should contain remediation-item class")
	}
	if !strings.Contains(html, "紧急优先") {
		t.Error("HTML should contain 紧急优先 priority")
	}
	if !strings.Contains(html, "3个工作日内") {
		t.Error("HTML should contain deadline")
	}
}

func TestFormatStandaloneHTML_Top10Remediation(t *testing.T) {
	report := &LedgerReport{
		ScenarioID:   "TEST-TOP10",
		ScenarioName: "TOP10限制测试",
		Ranking:      []RankingItem{},
		Remediation: []RemediationItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "第1条", Priority: "紧急优先", Remediation: "整改1", Deadline: "3个工作日内"},
			{Rank: 2, ClauseID: "2.1.1", ClauseName: "第2条", Priority: "紧急优先", Remediation: "整改2", Deadline: "3个工作日内"},
			{Rank: 3, ClauseID: "3.1.1", ClauseName: "第3条", Priority: "紧急优先", Remediation: "整改3", Deadline: "3个工作日内"},
			{Rank: 4, ClauseID: "4.1.1", ClauseName: "第4条", Priority: "紧急优先", Remediation: "整改4", Deadline: "3个工作日内"},
			{Rank: 5, ClauseID: "5.1.1", ClauseName: "第5条", Priority: "紧急优先", Remediation: "整改5", Deadline: "3个工作日内"},
			{Rank: 6, ClauseID: "6.1.1", ClauseName: "第6条", Priority: "紧急优先", Remediation: "整改6", Deadline: "3个工作日内"},
			{Rank: 7, ClauseID: "7.1.1", ClauseName: "第7条", Priority: "紧急优先", Remediation: "整改7", Deadline: "3个工作日内"},
			{Rank: 8, ClauseID: "8.1.1", ClauseName: "第8条", Priority: "紧急优先", Remediation: "整改8", Deadline: "3个工作日内"},
			{Rank: 9, ClauseID: "9.1.1", ClauseName: "第9条", Priority: "紧急优先", Remediation: "整改9", Deadline: "3个工作日内"},
			{Rank: 10, ClauseID: "10.1.1", ClauseName: "第10条", Priority: "紧急优先", Remediation: "整改10", Deadline: "3个工作日内"},
			{Rank: 11, ClauseID: "11.1.1", ClauseName: "第11条（不应显示）", Priority: "紧急优先", Remediation: "整改11", Deadline: "3个工作日内"},
		},
		Summary: nil,
	}

	html, err := FormatStandaloneHTML(report)
	if err != nil {
		t.Errorf("FormatStandaloneHTML should not return error: %v", err)
	}

	// Should contain first 10 items
	if !strings.Contains(html, "第1条") {
		t.Error("HTML should contain first remediation item")
	}
	if !strings.Contains(html, "第10条") {
		t.Error("HTML should contain 10th remediation item")
	}
	// Should NOT contain 11th item (beyond TOP 10)
	if strings.Contains(html, "第11条") {
		t.Error("HTML should NOT contain 11th remediation item (TOP 10 limit)")
	}
}

func TestFormatStandaloneHTML_ChartData(t *testing.T) {
	report := &LedgerReport{
		ScenarioID:   "TEST-CHART",
		ScenarioName: "图表数据测试",
		Ranking:      []RankingItem{},
		Summary: &LedgerSummary{
			TotalClauses:      10,
			HighRiskCount:     3,
			MediumRiskCount:   4,
			LowRiskCount:      3,
			AvgOmissionScore:  0.45,
			PredictedPassRate: 0.64,
			CoreClauseCount:   2,
		},
	}

	html, err := FormatStandaloneHTML(report)
	if err != nil {
		t.Errorf("FormatStandaloneHTML should not return error: %v", err)
	}

	// Chart data should be embedded
	if !strings.Contains(html, "chartData") {
		t.Error("HTML should contain chartData variable")
	}
	if !strings.Contains(html, "high") {
		t.Error("HTML should contain high risk count in chart data")
	}
	if !strings.Contains(html, "medium") {
		t.Error("HTML should contain medium risk count in chart data")
	}
	if !strings.Contains(html, "low") {
		t.Error("HTML should contain low risk count in chart data")
	}
}

func TestFormatStandaloneHTML_ChineseText(t *testing.T) {
	report := &LedgerReport{
		ScenarioID:     "TEST-CHINESE",
		ScenarioName:   "中文文本测试场景",
		InspectionType: models.InspectionTypeSpotCheck,
		Duration:       90,
		Ranking: []RankingItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "依法执业与职业道德", Category: "人员管理", Chapter: "第一章", OmissionScore: 0.75, IsCore: true},
		},
		Summary: &LedgerSummary{
			TotalClauses:      1,
			HighRiskCount:     1,
			MediumRiskCount:   0,
			LowRiskCount:      0,
			AvgOmissionScore:  0.75,
			PredictedPassRate: 0.4,
			CoreClauseCount:   1,
		},
	}

	html, err := FormatStandaloneHTML(report)
	if err != nil {
		t.Errorf("FormatStandaloneHTML should not return error: %v", err)
	}

	// Verify Chinese text is preserved
	if !strings.Contains(html, "中文文本测试场景") {
		t.Error("HTML should preserve Chinese scenario name")
	}
	if !strings.Contains(html, "依法执业与职业道德") {
		t.Error("HTML should preserve Chinese clause name")
	}
	if !strings.Contains(html, "飞检") {
		t.Error("HTML should contain Chinese inspection type")
	}
}

func TestFormatStandaloneHTML_InspectionTypes(t *testing.T) {
	testCases := []struct {
		inspectionType models.InspectionType
		expected       string
	}{
		{models.InspectionTypeLevelReview, "等级评审"},
		{models.InspectionTypeSpotCheck, "飞检"},
	}

	for _, tc := range testCases {
		report := &LedgerReport{
			ScenarioID:     "TEST-INSP-TYPE",
			ScenarioName:   "检查类型测试",
			InspectionType: tc.inspectionType,
			Summary:        nil,
		}

		html, err := FormatStandaloneHTML(report)
		if err != nil {
			t.Errorf("FormatStandaloneHTML should not return error for %s: %v", tc.expected, err)
		}

		if !strings.Contains(html, tc.expected) {
			t.Errorf("HTML should contain %s for inspection type %v", tc.expected, tc.inspectionType)
		}
	}
}

func TestFormatStandaloneHTML_SelfContained(t *testing.T) {
	report := &LedgerReport{
		ScenarioID:   "TEST-SELF",
		ScenarioName: "自包含测试",
		Ranking: []RankingItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "测试条款", OmissionScore: 0.5, IsCore: false},
		},
		Summary: &LedgerSummary{
			TotalClauses:     1,
			AvgOmissionScore: 0.5,
		},
	}

	html, err := FormatStandaloneHTML(report)
	if err != nil {
		t.Errorf("FormatStandaloneHTML should not return error: %v", err)
	}

	// Should be self-contained (no external dependencies except CDN)
	if !strings.Contains(html, "<style>") {
		t.Error("HTML should contain embedded styles")
	}
	if !strings.Contains(html, "<script>") {
		t.Error("HTML should contain embedded scripts")
	}
	// Should reference Chart.js CDN
	if !strings.Contains(html, "chart.js") {
		t.Error("HTML should reference Chart.js CDN")
	}
}

func TestFormatStandaloneHTML_StructuredOutput(t *testing.T) {
	report := &LedgerReport{
		ScenarioID:   "TEST-STRUCT",
		ScenarioName: "结构化输出测试",
		TotalClauses: 10,
		Ranking: []RankingItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "条款1", Category: "类别A", Chapter: "第一章", OmissionScore: 0.9, RiskLevel: "高风险", IsCore: true},
		},
		Remediation: []RemediationItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "条款1", Priority: "紧急优先", Remediation: "立即整改", Deadline: "3个工作日内"},
		},
		Summary: &LedgerSummary{
			TotalClauses:      10,
			HighRiskCount:     3,
			MediumRiskCount:   3,
			LowRiskCount:      4,
			AvgOmissionScore:  0.5,
			PredictedPassRate: 0.6,
			CoreClauseCount:   2,
		},
	}

	html, err := FormatStandaloneHTML(report)
	if err != nil {
		t.Errorf("FormatStandaloneHTML should not return error: %v", err)
	}

	// Check for key sections
	sections := []string{
		"报告信息",
		"统计摘要",
		"风险分布",
		"条款优先级排行榜",
		"优先整改清单",
	}

	for _, section := range sections {
		if !strings.Contains(html, section) {
			t.Errorf("HTML should contain section: %s", section)
		}
	}
}

func TestFormatHTMLReportFromResult(t *testing.T) {
	r := NewLedgerReporter()

	result := &models.EvaluationResult{
		ScenarioID:   "TEST-FROM-RESULT",
		ScenarioName: "从结果生成测试",
		PriorityItems: []models.PriorityItem{
			{ClauseID: "1.1.1", ClauseName: "测试条款", Category: "测试", Chapter: "第一章", OmissionScore: 0.8, IsCore: true, Remediation: "立即整改"},
		},
		Stats: &models.StatsSummary{
			TotalClauses:      1,
			HighRiskCount:     1,
			MediumRiskCount:   0,
			LowRiskCount:      0,
			AvgOmissionScore:  0.8,
			PredictedPassRate: 0.36,
		},
	}

	config := &models.WarGameConfig{
		Type:     models.InspectionTypeLevelReview,
		Duration: 120,
	}

	html, err := r.FormatHTMLReportFromResult(result, config)
	if err != nil {
		t.Errorf("FormatHTMLReportFromResult should not return error: %v", err)
	}

	if !strings.Contains(html, "<!DOCTYPE html>") {
		t.Error("HTML should be valid")
	}
	if !strings.Contains(html, "TEST-FROM-RESULT") {
		t.Error("HTML should contain scenario ID")
	}
}

func TestFormatStandaloneHTML_AllRiskLevelsInSummary(t *testing.T) {
	report := &LedgerReport{
		ScenarioID:   "TEST-ALL-RISKS",
		ScenarioName: "所有风险等级测试",
		TotalClauses: 30,
		Ranking: []RankingItem{
			{Rank: 1, ClauseID: "1.1.1", ClauseName: "高风险", OmissionScore: 0.85, IsCore: true},
			{Rank: 2, ClauseID: "2.1.1", ClauseName: "中风险", OmissionScore: 0.55, IsCore: false},
			{Rank: 3, ClauseID: "3.1.1", ClauseName: "低风险", OmissionScore: 0.25, IsCore: false},
		},
		Summary: &LedgerSummary{
			TotalClauses:      30,
			HighRiskCount:     10,
			MediumRiskCount:   10,
			LowRiskCount:      10,
			AvgOmissionScore:  0.55,
			PredictedPassRate: 0.56,
			CoreClauseCount:   5,
		},
	}

	html, err := FormatStandaloneHTML(report)
	if err != nil {
		t.Errorf("FormatStandaloneHTML should not return error: %v", err)
	}

	// Check all three stat boxes exist
	if !strings.Contains(html, "stat-box high") {
		t.Error("HTML should contain high risk stat box")
	}
	if !strings.Contains(html, "stat-box medium") {
		t.Error("HTML should contain medium risk stat box")
	}
	if !strings.Contains(html, "stat-box low") {
		t.Error("HTML should contain low risk stat box")
	}
}
