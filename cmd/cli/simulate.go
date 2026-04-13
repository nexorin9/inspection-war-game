package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/spf13/cobra"

	"inspection-war-game/internal/clause"
	"inspection-war-game/internal/engine"
	"inspection-war-game/internal/models"
	"inspection-war-game/internal/reporter"
)

var simulateCmd = &cobra.Command{
	Use:   "simulate",
	Short: "模拟检查场景",
	Long: `模拟检查场景，生成场景清单和优先整改建议。

示例：
  inspection-war-game simulate
  inspection-war-game simulate --type 等级评审 --duration 120 --seed 42
  inspection-war-game simulate -t 飞检 -d 90 -o result.json -f json`,
	Run: func(cmd *cobra.Command, args []string) {
		runSimulate()
	},
}

func runSimulate() {
	// Determine data directory
	dataDir := getDataDir()

	// Load clause database
	db, err := clause.Load(filepath.Join(dataDir, "clause_database.json"))
	if err != nil {
		// Try to use seed data if file not found
		db = clause.New()
		clause.SeedData(nil)
	}

	// Create config from flags
	config := &models.WarGameConfig{
		Type:     models.InspectionType(inspectionType),
		Duration: duration,
		Seed:     seed,
	}

	// Validate inspection type
	if config.Type != models.InspectionTypeLevelReview && config.Type != models.InspectionTypeSpotCheck {
		fmt.Fprintf(os.Stderr, "错误: 无效的检查类型 '%s'，支持的类型: 等级评审/飞检\n", inspectionType)
		os.Exit(1)
	}

	// Create engine components
	generator := engine.NewScenarioGenerator(db, config.Seed)
	prioritizer := engine.NewClausePrioritizer()

	// Generate scenarios
	scenarios := generator.GenerateScenario(*config)
	if len(scenarios) == 0 {
		fmt.Println("警告: 未能生成场景，请检查条款数据库")
		os.Exit(1)
	}

	// Collect all clause IDs from scenarios
	allClauseIDs := make(map[string]bool)
	for _, s := range scenarios {
		for _, cid := range s.Clauses {
			allClauseIDs[cid] = true
		}
	}

	// Get clause details and calculate priorities
	allClauses := db.GetAllClauses()
	clauseMap := make(map[string]models.Clause)
	for _, c := range allClauses {
		clauseMap[c.ID] = c
	}

	priorityItems := make([]models.PriorityItem, 0)
	for cid := range allClauseIDs {
		c, exists := clauseMap[cid]
		if !exists {
			continue
		}
		score := prioritizer.EvaluateClausePriority(c)
		if score >= 0.3 { // Only include medium+ risk items
			priorityItems = append(priorityItems, models.PriorityItem{
				ClauseID:      c.ID,
				ClauseName:    c.Name,
				Category:      c.Category,
				Chapter:       c.Chapter,
				OmissionScore: score,
				Remediation:   generateRemediation(&c),
				IsCore:        c.IsCore,
			})
		}
	}

	// Sort by omission score descending
	sortPriorityItems(priorityItems)

	// Calculate stats
	stats := calculateStats(priorityItems, len(allClauseIDs))

	// Build evaluation result
	result := &models.EvaluationResult{
		ScenarioID:    "SIM-" + fmt.Sprintf("%d", seed),
		ScenarioName:  "模拟检查场景",
		PriorityItems: priorityItems,
		Stats:         stats,
	}

	// Use LedgerReporter for output
	ledgerReporter := reporter.NewLedgerReporter()

	// Format output based on format type
	var output string
	switch outputFormat {
	case "json":
		report := ledgerReporter.BuildReport(result, config)
		var err error
		output, err = ledgerReporter.FormatJSONReport(report)
		if err != nil {
			fmt.Fprintf(os.Stderr, "错误: 生成JSON报告失败: %v\n", err)
			os.Exit(1)
		}
	case "html":
		report := ledgerReporter.BuildReport(result, config)
		var err error
		output, err = reporter.FormatStandaloneHTML(report)
		if err != nil {
			fmt.Fprintf(os.Stderr, "错误: 生成HTML报告失败: %v\n", err)
			os.Exit(1)
		}
	default:
		// Text format using LedgerReporter
		report := ledgerReporter.BuildReport(result, config)
		output = ledgerReporter.FormatTextReport(report)
		// Add scenario list and suggestions
		output += formatScenarioSection(scenarios)
		output += formatSuggestionSection(priorityItems)
	}

	// Handle output
	if outputPath != "" {
		if err := os.WriteFile(outputPath, []byte(output), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "错误: 无法写入输出文件: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("结果已保存到: %s\n", outputPath)
	} else {
		fmt.Print(output)
	}
}

func getDataDir() string {
	// Check if running from project root or subdirectory
	if _, err := os.Stat("data/clause_database.json"); err == nil {
		return "data"
	}
	if _, err := os.Stat("../data/clause_database.json"); err == nil {
		return "../data"
	}
	// Default to data
	return "data"
}

func generateRemediation(c *models.Clause) string {
	if c.IsCore {
		return fmt.Sprintf("【优先整改】%s 为核心条款，建议立即组织相关科室进行自查整改", c.Name)
	}
	if c.HistoryRate < 0.5 {
		return fmt.Sprintf("【重点关注】该条款历史通过率较低，建议熟悉相关法规和操作流程")
	}
	return fmt.Sprintf("建议对照%s类标准要求，完善相关制度和记录", c.Category)
}

func sortPriorityItems(items []models.PriorityItem) {
	sort.Slice(items, func(i, j int) bool {
		return items[i].OmissionScore > items[j].OmissionScore
	})
}

func calculateStats(items []models.PriorityItem, totalClauses int) *models.StatsSummary {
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

	// Predict pass rate inversely proportional to avg omission score
	predictedPass := 1.0 - (avgScore * 0.8)

	return &models.StatsSummary{
		TotalClauses:      totalClauses,
		HighRiskCount:     highCount,
		MediumRiskCount:   medCount,
		LowRiskCount:      lowCount,
		AvgOmissionScore:  avgScore,
		PredictedPassRate: predictedPass,
	}
}

func formatScenarioSection(scenarios []models.Scenario) string {
	var sb []string
	sb = append(sb, "")
	sb = append(sb, "================================================================")
	sb = append(sb, "  场景清单")
	sb = append(sb, "================================================================")
	sb = append(sb, "")

	for i, s := range scenarios {
		methods := ""
		if len(s.Methods) > 0 {
			methods = " / " + joinStrings(s.Methods)
		}
		sb = append(sb, fmt.Sprintf("【%d】%s (%s)%s", i+1, s.Name, s.Type, methods))
		sb = append(sb, fmt.Sprintf("    场景ID: %s | 预计时长: %d 分钟 | 涉及条款: %d 条",
			s.ID, s.Duration, len(s.Clauses)))
		sb = append(sb, fmt.Sprintf("    条款ID列表: %s", joinStrings(s.Clauses)))
		sb = append(sb, "")
	}

	return joinLines(sb)
}

func formatSuggestionSection(items []models.PriorityItem) string {
	var sb []string
	sb = append(sb, "================================================================")
	sb = append(sb, "  演练建议")
	sb = append(sb, "================================================================")
	sb = append(sb, "")
	sb = append(sb, "根据模拟结果，建议优先关注以下事项：")

	maxItems := 5
	if len(items) < maxItems {
		maxItems = len(items)
	}
	for i := 0; i < maxItems; i++ {
		sb = append(sb, fmt.Sprintf("  %d. %s [%s]", i+1, items[i].ClauseName, items[i].ClauseID))
	}

	return joinLines(sb)
}

func joinStrings(arr []string) string {
	result := ""
	for i, s := range arr {
		if i > 0 {
			result += " / "
		}
		result += s
	}
	return result
}

func joinLines(arr []string) string {
	result := ""
	for _, s := range arr {
		result += s + "\n"
	}
	return result
}
