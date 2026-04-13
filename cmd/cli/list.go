package main

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"inspection-war-game/internal/clause"
	"inspection-war-game/internal/cli"
	"inspection-war-game/internal/models"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "列出所有条款",
	Long: `列出条款数据库中的所有条款，支持多种筛选方式。

示例：
  inspection-war-game list
  inspection-war-game list --category 医疗质量
  inspection-war-game list --chapter 第一章
  inspection-war-game list --core
  inspection-war-game list --chapters`,
	Run: func(cmd *cobra.Command, args []string) {
		runList()
	},
}

// List flags
var (
	listCategory  string
	listChapter   string
	listCore      bool
	listByChapter bool
)

func init() {
	listCmd.Flags().StringVarP(&listCategory, "category", "c", "", "按类别筛选条款")
	listCmd.Flags().StringVarP(&listChapter, "chapter", "", "", "按章节筛选条款")
	listCmd.Flags().BoolVarP(&listCore, "core", "", false, "仅显示核心条款")
	listCmd.Flags().BoolVarP(&listByChapter, "chapters", "", false, "按章节分组显示")
}

func runList() {
	dataDir := getDataDir()

	// Load clause database
	db, err := clause.Load(filepath.Join(dataDir, "clause_database.json"))
	if err != nil {
		// Try seed data
		db = clause.New()
		clause.SeedData(nil)
	}

	formatter := cli.NewFormatter()
	var clauses []models.Clause

	// Apply filters
	switch {
	case listCategory != "":
		clauses = db.GetClausesByCategory(listCategory)
		if len(clauses) == 0 {
			fmt.Printf("未找到类别 '%s' 的条款\n", listCategory)
			listAvailableCategories(db)
			return
		}
	case listChapter != "":
		clauses = db.GetClausesByChapter(listChapter)
		if len(clauses) == 0 {
			fmt.Printf("未找到章节 '%s' 的条款\n", listChapter)
			listAvailableChapters(db)
			return
		}
	case listCore:
		clauses = db.GetCoreClauses()
	case listByChapter:
		clauses = db.GetAllClauses()
		formatter.FormatClauseListByCategory(clauses)
	default:
		clauses = db.GetAllClauses()
	}

	if len(clauses) == 0 {
		fmt.Println("未找到匹配的条款")
		return
	}

	// Format output
	var output string
	if listByChapter {
		output = formatter.FormatClauseListByCategory(clauses)
	} else {
		output = formatter.FormatClauseList(clauses)
	}

	fmt.Print(output)
}

func listAvailableCategories(db *clause.ClauseDatabase) {
	clauses := db.GetAllClauses()
	categories := make(map[string]int)
	for _, c := range clauses {
		categories[c.Category]++
	}

	fmt.Println("\n可用类别:")
	for cat, count := range categories {
		fmt.Printf("  %s (%d条)\n", cat, count)
	}
}

func listAvailableChapters(db *clause.ClauseDatabase) {
	clauses := db.GetAllClauses()
	chapters := make(map[string]int)
	for _, c := range clauses {
		chapters[c.Chapter]++
	}

	fmt.Println("\n可用章节:")
	for ch, count := range chapters {
		fmt.Printf("  %s (%d条)\n", ch, count)
	}
}

// ListClauses returns a list of clauses with optional filters
func ListClauses(dataDir string, filterType, filterValue string) ([]models.Clause, error) {
	db, err := clause.Load(filepath.Join(dataDir, "clause_database.json"))
	if err != nil {
		db = clause.New()
		clause.SeedData(nil)
	}

	var clauses []models.Clause

	switch filterType {
	case "category":
		clauses = db.GetClausesByCategory(filterValue)
	case "chapter":
		clauses = db.GetClausesByChapter(filterValue)
	case "core":
		clauses = db.GetCoreClauses()
	default:
		clauses = db.GetAllClauses()
	}

	return clauses, nil
}

// FormatClausesSimple returns a simple formatted list of clauses
func FormatClausesSimple(clauses []models.Clause) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("共 %d 条条款:\n\n", len(clauses)))

	// Sort by ID
	sort.Slice(clauses, func(i, j int) bool {
		return clauses[i].ID < clauses[j].ID
	})

	for _, c := range clauses {
		coreTag := ""
		if c.IsCore {
			coreTag = " [核心]"
		}
		sb.WriteString(fmt.Sprintf("[%s] %s%s - %s\n", c.ID, c.Name, coreTag, c.Category))
	}

	return sb.String()
}
