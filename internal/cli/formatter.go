package cli

import (
	"fmt"
	"strings"

	"inspection-war-game/internal/engine"
	"inspection-war-game/internal/models"
)

// Formatter formats CLI output in various formats
type Formatter struct{}

// NewFormatter creates a new Formatter
func NewFormatter() *Formatter {
	return &Formatter{}
}

// FormatScenarioList formats a list of scenarios for CLI output
func (f *Formatter) FormatScenarioList(scenarios []models.Scenario) string {
	var sb strings.Builder

	sb.WriteString("=" + strings.Repeat("=", 60) + "\n")
	sb.WriteString("  场景清单\n")
	sb.WriteString("=" + strings.Repeat("=", 60) + "\n\n")

	for i, s := range scenarios {
		sb.WriteString(fmt.Sprintf("【%d】%s (%s)\n", i+1, s.Name, s.Type))
		sb.WriteString(fmt.Sprintf("    场景ID: %s\n", s.ID))
		sb.WriteString(fmt.Sprintf("    预计时长: %d 分钟\n", s.Duration))
		sb.WriteString(fmt.Sprintf("    涉及条款: %d 条\n", len(s.Clauses)))
		if len(s.Methods) > 0 {
			sb.WriteString(fmt.Sprintf("    检查方式: %s\n", strings.Join(s.Methods, " / ")))
		}
		sb.WriteString(fmt.Sprintf("    条款ID列表: %s\n", strings.Join(s.Clauses, ", ")))
		sb.WriteString("\n")
	}

	return sb.String()
}

// FormatClauseList formats a list of clauses for CLI output
func (f *Formatter) FormatClauseList(clauses []models.Clause) string {
	var sb strings.Builder

	sb.WriteString("=" + strings.Repeat("=", 60) + "\n")
	sb.WriteString("  条款清单\n")
	sb.WriteString("=" + strings.Repeat("=", 60) + "\n\n")

	for _, c := range clauses {
		coreTag := ""
		if c.IsCore {
			coreTag = " [核心条款]"
		}
		sb.WriteString(fmt.Sprintf("【%s】%s%s\n", c.ID, c.Name, coreTag))
		sb.WriteString(fmt.Sprintf("    类别: %s | 章节: %s | 历史通过率: %.0f%%\n",
			c.Category, c.Chapter, c.HistoryRate*100))
		sb.WriteString("\n")
	}

	sb.WriteString(fmt.Sprintf("共 %d 条条款\n", len(clauses)))
	return sb.String()
}

// FormatClauseListByCategory formats clauses grouped by category
func (f *Formatter) FormatClauseListByCategory(clauses []models.Clause) string {
	var sb strings.Builder

	// Group by category
	categoryMap := make(map[string][]models.Clause)
	for _, c := range clauses {
		categoryMap[c.Category] = append(categoryMap[c.Category], c)
	}

	sb.WriteString("=" + strings.Repeat("=", 60) + "\n")
	sb.WriteString("  条款清单（按类别分组）\n")
	sb.WriteString("=" + strings.Repeat("=", 60) + "\n\n")

	for category, catClauses := range categoryMap {
		sb.WriteString(fmt.Sprintf("【%s】(%d条)\n", category, len(catClauses)))
		for _, c := range catClauses {
			coreTag := ""
			if c.IsCore {
				coreTag = " [核心]"
			}
			sb.WriteString(fmt.Sprintf("  ├─ [%s] %s%s\n", c.ID, c.Name, coreTag))
		}
		sb.WriteString("\n")
	}

	sb.WriteString(fmt.Sprintf("共 %d 条条款，%d 个类别\n", len(clauses), len(categoryMap)))
	return sb.String()
}

// FormatPriorityRanking formats priority ranking for CLI
func (f *Formatter) FormatPriorityRanking(items []models.PriorityItem) string {
	var sb strings.Builder

	sb.WriteString("=" + strings.Repeat("=", 60) + "\n")
	sb.WriteString("  优先整改清单\n")
	sb.WriteString("=" + strings.Repeat("=", 60) + "\n\n")

	for i, item := range items {
		coreTag := ""
		if item.IsCore {
			coreTag = " [核心条款]"
		}
		sb.WriteString(fmt.Sprintf("【TOP%d】%s - %s%s\n", i+1, item.ClauseID, item.ClauseName, coreTag))
		sb.WriteString(fmt.Sprintf("    遗漏概率: %.0f%% | 类别: %s | 章节: %s\n",
			item.OmissionScore*100, item.Category, item.Chapter))
		if item.Remediation != "" {
			sb.WriteString(fmt.Sprintf("    整改建议: %s\n", item.Remediation))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// FormatSummary formats evaluation summary for CLI
func (f *Formatter) FormatSummary(stats *models.StatsSummary, config *models.WarGameConfig) string {
	var sb strings.Builder

	sb.WriteString("=" + strings.Repeat("=", 60) + "\n")
	sb.WriteString("  评估摘要\n")
	sb.WriteString("=" + strings.Repeat("=", 60) + "\n\n")

	sb.WriteString(fmt.Sprintf("检查类型: %s\n", config.Type))
	sb.WriteString(fmt.Sprintf("时间限制: %d 分钟\n", config.Duration))
	sb.WriteString(fmt.Sprintf("涉及条款总数: %d\n", stats.TotalClauses))
	sb.WriteString(fmt.Sprintf("高风险条款: %d\n", stats.HighRiskCount))
	sb.WriteString(fmt.Sprintf("中风险条款: %d\n", stats.MediumRiskCount))
	sb.WriteString(fmt.Sprintf("低风险条款: %d\n", stats.LowRiskCount))
	sb.WriteString(fmt.Sprintf("平均遗漏概率: %.1f%%\n", stats.AvgOmissionScore*100))
	sb.WriteString(fmt.Sprintf("预测通过率: %.1f%%\n", stats.PredictedPassRate*100))

	return sb.String()
}

// FormatWarGameResult formats complete war game result for CLI
func (f *Formatter) FormatWarGameResult(
	scenarios []models.Scenario,
	priorityItems []models.PriorityItem,
	stats *models.StatsSummary,
	config *models.WarGameConfig,
	prioritizer *engine.ClausePrioritizer,
) string {
	var sb strings.Builder

	sb.WriteString("\n")
	sb.WriteString("╔" + strings.Repeat("=", 60) + "╗\n")
	sb.WriteString("║" + fmt.Sprintf("%-60s", " 评审检查场景沙盘推演结果") + "║\n")
	sb.WriteString("╚" + strings.Repeat("=", 60) + "╝\n\n")

	// Summary section
	sb.WriteString(f.FormatSummary(stats, config))
	sb.WriteString("\n")

	// Scenarios section
	sb.WriteString(f.FormatScenarioList(scenarios))

	// Priority items section
	sb.WriteString(f.FormatPriorityRanking(priorityItems))

	sb.WriteString("=" + strings.Repeat("=", 60) + "\n")
	sb.WriteString("  演练建议\n")
	sb.WriteString("=" + strings.Repeat("=", 60) + "\n\n")

	if len(priorityItems) > 0 {
		sb.WriteString("根据模拟结果，建议优先关注以下事项：\n")
		for i, item := range priorityItems {
			if i >= 5 {
				sb.WriteString(fmt.Sprintf("  ... 还有 %d 条高优先级条款\n", len(priorityItems)-5))
				break
			}
			sb.WriteString(fmt.Sprintf("  %d. %s [%s]\n", i+1, item.ClauseName, item.ClauseID))
		}
	}

	return sb.String()
}
