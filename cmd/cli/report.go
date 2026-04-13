package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/spf13/cobra"

	"inspection-war-game/internal/clause"
	"inspection-war-game/internal/cli"
	"inspection-war-game/internal/engine"
	"inspection-war-game/internal/models"
	"inspection-war-game/internal/reporter"
)

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "生成评估报告",
	Long: `根据已有场景或条款数据生成评估报告。

示例：
  inspection-war-game report --scenario-id SCEN-001
  inspection-war-game report -f json -o report.json`,
	Run: func(cmd *cobra.Command, args []string) {
		runReport()
	},
}

// Report flags
var (
	reportScenarioID string
	listCategories   string
	listChapters     bool
	listCoreOnly     bool
)

func init() {
	reportCmd.Flags().StringVar(&reportScenarioID, "scenario-id", "", "场景ID（用于生成特定场景报告）")
	reportCmd.Flags().StringVarP(&listCategories, "category", "c", "", "按类别筛选条款")
	reportCmd.Flags().BoolVarP(&listChapters, "chapters", "", false, "按章节分组显示")
	reportCmd.Flags().BoolVarP(&listCoreOnly, "core", "", false, "仅显示核心条款")
}

func runReport() {
	dataDir := getDataDir()

	// Load clause database
	db, err := clause.Load(filepath.Join(dataDir, "clause_database.json"))
	if err != nil {
		// Try seed data
		db = clause.New()
		clause.SeedData(nil)
	}

	formatter := cli.NewFormatter()

	// Get clauses based on filters
	var clauses []models.Clause

	if listCategories != "" {
		clauses = db.GetClausesByCategory(listCategories)
	} else if listCoreOnly {
		clauses = db.GetCoreClauses()
	} else {
		clauses = db.GetAllClauses()
	}

	if len(clauses) == 0 {
		fmt.Println("未找到匹配的条款")
		return
	}

	// Format output
	var output string
	if listChapters {
		output = formatter.FormatClauseListByCategory(clauses)
	} else {
		output = formatter.FormatClauseList(clauses)
	}

	// Generate priority analysis
	prioritizer := engine.NewClausePrioritizer()
	priorityItems := make([]models.PriorityItem, 0, len(clauses))

	for _, c := range clauses {
		score := prioritizer.EvaluateClausePriority(c)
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

	// Sort by omission score
	sortPriorityItems(priorityItems)

	// Build config for summary
	config := &models.WarGameConfig{
		Type:     models.InspectionType(inspectionType),
		Duration: duration,
		Seed:     seed,
	}

	stats := calculateStats(priorityItems, len(clauses))

	// Add priority ranking to output
	output += "\n"
	output += formatter.FormatPriorityRanking(priorityItems)
	output += "\n"
	output += formatter.FormatSummary(stats, config)

	// Handle output
	if outputPath != "" {
		writeOutputFile(output, outputPath, outputFormat, priorityItems, config)
	} else {
		fmt.Print(output)
	}
}

func writeOutputFile(content string, path string, format string, priorityItems []models.PriorityItem, config *models.WarGameConfig) {
	var data []byte
	var err error

	switch format {
	case "json":
		// Create structured JSON report
		reportData := map[string]interface{}{
			"content":        content,
			"format":         format,
			"priority_items": priorityItems,
			"config":         config,
		}
		data, err = json.MarshalIndent(reportData, "", "  ")
	case "html":
		// Generate HTML report
		htmlReporter := reporter.NewLedgerReporter()
		// Build evaluation result from priority items
		sortedItems := make([]models.PriorityItem, len(priorityItems))
		copy(sortedItems, priorityItems)
		sort.Slice(sortedItems, func(i, j int) bool {
			return sortedItems[i].OmissionScore > sortedItems[j].OmissionScore
		})
		result := &models.EvaluationResult{
			ScenarioID:    "REPORT-" + fmt.Sprintf("%d", os.Getpid()),
			ScenarioName:  "评估报告",
			PriorityItems: sortedItems,
			Stats:         calculateStats(sortedItems, len(sortedItems)),
		}
		htmlContent, htmlErr := htmlReporter.FormatHTMLReportFromResult(result, config)
		if htmlErr != nil {
			fmt.Fprintf(os.Stderr, "错误: 无法生成HTML报告: %v\n", htmlErr)
			os.Exit(1)
		}
		data = []byte(htmlContent)
	default:
		data = []byte(content)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: 无法格式化输出: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "错误: 无法写入输出文件: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("报告已保存到: %s\n", path)
}
