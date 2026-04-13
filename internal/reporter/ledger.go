package reporter

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"inspection-war-game/internal/models"
)

// LedgerReporter generates ledger-style evaluation reports
type LedgerReporter struct{}

// NewLedgerReporter creates a new LedgerReporter
func NewLedgerReporter() *LedgerReporter {
	return &LedgerReporter{}
}

// LedgerReport represents the complete ledger-style report
type LedgerReport struct {
	ScenarioID     string                `json:"scenario_id"`
	ScenarioName   string                `json:"scenario_name"`
	InspectionType models.InspectionType `json:"inspection_type"`
	Duration       int                   `json:"duration"`
	TotalClauses   int                   `json:"total_clauses"`
	Ranking        []RankingItem         `json:"ranking"`
	Remediation    []RemediationItem     `json:"remediation"`
	Summary        *LedgerSummary        `json:"summary"`
}

// RankingItem represents a clause in the priority ranking
type RankingItem struct {
	Rank          int     `json:"rank"`
	ClauseID      string  `json:"clause_id"`
	ClauseName    string  `json:"clause_name"`
	Category      string  `json:"category"`
	Chapter       string  `json:"chapter"`
	OmissionScore float64 `json:"omission_score"`
	RiskLevel     string  `json:"risk_level"`
	IsCore        bool    `json:"is_core"`
}

// RemediationItem represents a remediation suggestion
type RemediationItem struct {
	Rank        int    `json:"rank"`
	ClauseID    string `json:"clause_id"`
	ClauseName  string `json:"clause_name"`
	Priority    string `json:"priority"`
	Remediation string `json:"remediation"`
	Deadline    string `json:"deadline"`
}

// LedgerSummary contains statistical summary
type LedgerSummary struct {
	TotalClauses      int     `json:"total_clauses"`
	HighRiskCount     int     `json:"high_risk_count"`
	MediumRiskCount   int     `json:"medium_risk_count"`
	LowRiskCount      int     `json:"low_risk_count"`
	AvgOmissionScore  float64 `json:"avg_omission_score"`
	PredictedPassRate float64 `json:"predicted_pass_rate"`
	CoreClauseCount   int     `json:"core_clause_count"`
}

// FormatTextReport generates a ledger-style text report
func (r *LedgerReporter) FormatTextReport(report *LedgerReport) string {
	var sb strings.Builder

	// Header
	sb.WriteString("\n")
	sb.WriteString("┌" + strings.Repeat("─", 64) + "┐\n")
	sb.WriteString("│" + fmt.Sprintf("%-64s", " 评审判定台账 - 评审检查场景沙盘推演报告") + "│\n")
	sb.WriteString("└" + strings.Repeat("─", 64) + "┘\n\n")

	// Report metadata
	sb.WriteString("【报告信息】\n")
	sb.WriteString(fmt.Sprintf("  场景编号：%s\n", report.ScenarioID))
	sb.WriteString(fmt.Sprintf("  场景名称：%s\n", report.ScenarioName))
	sb.WriteString(fmt.Sprintf("  检查类型：%s\n", report.InspectionType))
	sb.WriteString(fmt.Sprintf("  时间限制：%d 分钟\n", report.Duration))
	sb.WriteString("\n")

	// Summary statistics
	if report.Summary != nil {
		sb.WriteString("【统计摘要】\n")
		sb.WriteString(fmt.Sprintf("  涉及条款总数：%d\n", report.Summary.TotalClauses))
		sb.WriteString(fmt.Sprintf("  高风险条款：%d\n", report.Summary.HighRiskCount))
		sb.WriteString(fmt.Sprintf("  中风险条款：%d\n", report.Summary.MediumRiskCount))
		sb.WriteString(fmt.Sprintf("  低风险条款：%d\n", report.Summary.LowRiskCount))
		sb.WriteString(fmt.Sprintf("  核心条款数：%d\n", report.Summary.CoreClauseCount))
		sb.WriteString(fmt.Sprintf("  平均遗漏概率：%.1f%%\n", report.Summary.AvgOmissionScore*100))
		sb.WriteString(fmt.Sprintf("  预测通过率：%.1f%%\n", report.Summary.PredictedPassRate*100))
		sb.WriteString("\n")
	}

	// Clause ranking
	sb.WriteString(r.formatRankingSection(report.Ranking))
	sb.WriteString("\n")

	// Remediation list
	sb.WriteString(r.formatRemediationSection(report.Remediation))

	// Footer
	sb.WriteString("┌" + strings.Repeat("─", 64) + "┐\n")
	sb.WriteString("│" + fmt.Sprintf("%-64s", " 本报告由评审检查场景沙盘推演器自动生成") + "│\n")
	sb.WriteString("└" + strings.Repeat("─", 64) + "┘\n")

	return sb.String()
}

// formatRankingSection formats the clause ranking section
func (r *LedgerReporter) formatRankingSection(ranking []RankingItem) string {
	var sb strings.Builder

	sb.WriteString("【条款优先级排行榜】按遗漏概率从高到低排序\n")
	sb.WriteString(strings.Repeat("─", 64) + "\n")
	sb.WriteString(fmt.Sprintf("  %-6s %-10s %-20s %-8s %s\n",
		"排名", "条款ID", "条款名称", "遗漏概率", "风险等级"))
	sb.WriteString(strings.Repeat("─", 64) + "\n")

	for _, item := range ranking {
		// Truncate clause name if too long
		name := item.ClauseName
		if len(name) > 18 {
			name = name[:18] + "..."
		}
		riskTag := r.getRiskTag(item.OmissionScore)
		coreTag := ""
		if item.IsCore {
			coreTag = "[核]"
		}
		sb.WriteString(fmt.Sprintf("  %-6d %-10s %-20s %-7.0f%% %s%s\n",
			item.Rank, item.ClauseID, name, item.OmissionScore*100, riskTag, coreTag))
	}

	sb.WriteString(strings.Repeat("─", 64) + "\n")
	return sb.String()
}

// formatRemediationSection formats the remediation list section
func (r *LedgerReporter) formatRemediationSection(remediation []RemediationItem) string {
	var sb strings.Builder

	sb.WriteString("【优先整改清单】TOP 10\n")
	sb.WriteString(strings.Repeat("─", 64) + "\n")

	for i, item := range remediation {
		if i >= 10 {
			break
		}
		sb.WriteString(fmt.Sprintf("  【%d】%s - %s\n", i+1, item.ClauseID, item.ClauseName))
		sb.WriteString(fmt.Sprintf("      优先级：%s\n", item.Priority))
		sb.WriteString(fmt.Sprintf("      整改建议：%s\n", item.Remediation))
		if item.Deadline != "" {
			sb.WriteString(fmt.Sprintf("      建议完成时间：%s\n", item.Deadline))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// getRiskTag returns risk level tag based on omission score
func (r *LedgerReporter) getRiskTag(score float64) string {
	switch {
	case score >= 0.7:
		return "【高风险】"
	case score >= 0.4:
		return "【中风险】"
	default:
		return "【低风险】"
	}
}

// FormatJSONReport generates JSON format report
func (r *LedgerReporter) FormatJSONReport(report *LedgerReport) (string, error) {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON report: %w", err)
	}
	return string(data), nil
}

// BuildClauseRanking builds ranking items from priority items (sorted by omission score descending)
func (r *LedgerReporter) BuildClauseRanking(items []models.PriorityItem) []RankingItem {
	// Sort items by omission score descending first
	sorted := make([]models.PriorityItem, len(items))
	copy(sorted, items)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].OmissionScore > sorted[j].OmissionScore
	})

	ranking := make([]RankingItem, 0, len(sorted))

	for i, item := range sorted {
		riskLevel := r.getRiskLevel(item.OmissionScore)
		ranking = append(ranking, RankingItem{
			Rank:          i + 1,
			ClauseID:      item.ClauseID,
			ClauseName:    item.ClauseName,
			Category:      item.Category,
			Chapter:       item.Chapter,
			OmissionScore: item.OmissionScore,
			RiskLevel:     riskLevel,
			IsCore:        item.IsCore,
		})
	}

	return ranking
}

// BuildRemediationList builds remediation items from priority items
func (r *LedgerReporter) BuildRemediationList(items []models.PriorityItem) []RemediationItem {
	remediation := make([]RemediationItem, 0, len(items))

	for i, item := range items {
		priority := r.getPriority(item.OmissionScore, item.IsCore)
		deadline := r.getDeadline(item.OmissionScore)
		remediation = append(remediation, RemediationItem{
			Rank:        i + 1,
			ClauseID:    item.ClauseID,
			ClauseName:  item.ClauseName,
			Priority:    priority,
			Remediation: item.Remediation,
			Deadline:    deadline,
		})
	}

	return remediation
}

// BuildSummary builds summary statistics from priority items
func (r *LedgerReporter) BuildSummary(items []models.PriorityItem, totalClauses int) *LedgerSummary {
	highCount := 0
	medCount := 0
	lowCount := 0
	coreCount := 0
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
		if item.IsCore {
			coreCount++
		}
		totalScore += item.OmissionScore
	}

	avgScore := 0.0
	if len(items) > 0 {
		avgScore = totalScore / float64(len(items))
	}

	// Predict pass rate
	predictedPass := 1.0 - (avgScore * 0.8)

	return &LedgerSummary{
		TotalClauses:      totalClauses,
		HighRiskCount:     highCount,
		MediumRiskCount:   medCount,
		LowRiskCount:      lowCount,
		AvgOmissionScore:  avgScore,
		PredictedPassRate: predictedPass,
		CoreClauseCount:   coreCount,
	}
}

// BuildReport builds a complete ledger report from evaluation result
func (r *LedgerReporter) BuildReport(result *models.EvaluationResult, config *models.WarGameConfig) *LedgerReport {
	// Sort items by omission score descending
	sortedItems := make([]models.PriorityItem, len(result.PriorityItems))
	copy(sortedItems, result.PriorityItems)
	sort.Slice(sortedItems, func(i, j int) bool {
		return sortedItems[i].OmissionScore > sortedItems[j].OmissionScore
	})

	ranking := r.BuildClauseRanking(sortedItems)
	remediation := r.BuildRemediationList(sortedItems)
	summary := r.BuildSummary(sortedItems, result.Stats.TotalClauses)

	return &LedgerReport{
		ScenarioID:     result.ScenarioID,
		ScenarioName:   result.ScenarioName,
		InspectionType: config.Type,
		Duration:       config.Duration,
		TotalClauses:   result.Stats.TotalClauses,
		Ranking:        ranking,
		Remediation:    remediation,
		Summary:        summary,
	}
}

// getRiskLevel returns risk level string based on omission score
func (r *LedgerReporter) getRiskLevel(score float64) string {
	switch {
	case score >= 0.7:
		return "高风险"
	case score >= 0.4:
		return "中风险"
	default:
		return "低风险"
	}
}

// getPriority returns priority string based on score and core status
func (r *LedgerReporter) getPriority(score float64, isCore bool) string {
	if isCore {
		return "紧急优先"
	}
	switch {
	case score >= 0.7:
		return "高优先级"
	case score >= 0.4:
		return "中优先级"
	default:
		return "低优先级"
	}
}

// getDeadline returns suggested deadline based on risk level
func (r *LedgerReporter) getDeadline(score float64) string {
	switch {
	case score >= 0.7:
		return "3个工作日内"
	case score >= 0.4:
		return "7个工作日内"
	default:
		return "30个工作日内"
	}
}

// SortRankingByScore sorts ranking items by omission score descending
func (r *LedgerReporter) SortRankingByScore(items []RankingItem) []RankingItem {
	sorted := make([]RankingItem, len(items))
	copy(sorted, items)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].OmissionScore > sorted[j].OmissionScore
	})
	// Update ranks after sorting
	for i := range sorted {
		sorted[i].Rank = i + 1
	}
	return sorted
}

// FilterRankingByRisk filters ranking items by minimum risk level
func (r *LedgerReporter) FilterRankingByRisk(items []RankingItem, minScore float64) []RankingItem {
	filtered := make([]RankingItem, 0)
	for _, item := range items {
		if item.OmissionScore >= minScore {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

// FilterRankingByChapter filters ranking items by chapter
func (r *LedgerReporter) FilterRankingByChapter(items []RankingItem, chapter string) []RankingItem {
	filtered := make([]RankingItem, 0)
	for _, item := range items {
		if item.Chapter == chapter {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

// FilterRankingByCategory filters ranking items by category
func (r *LedgerReporter) FilterRankingByCategory(items []RankingItem, category string) []RankingItem {
	filtered := make([]RankingItem, 0)
	for _, item := range items {
		if item.Category == category {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

// FormatHTMLReportFromResult generates HTML report from EvaluationResult
func (r *LedgerReporter) FormatHTMLReportFromResult(result *models.EvaluationResult, config *models.WarGameConfig) (string, error) {
	report := r.BuildReport(result, config)
	return FormatStandaloneHTML(report)
}
