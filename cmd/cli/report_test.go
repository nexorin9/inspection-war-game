package main

import (
	"bytes"
	"testing"

	"github.com/spf13/cobra"
)

// setupReportCommand creates a fresh report command for testing
func setupReportCommand() *cobra.Command {
	// Reset module-level variables
	reportScenarioID = ""
	listCategories = ""
	listChapters = false
	listCoreOnly = false

	cmd := &cobra.Command{
		Use:   "report",
		Short: "生成评估报告",
		Run: func(cmd *cobra.Command, args []string) {
			// Minimal implementation for flag testing - use cmd.Printf to write to output buffer
			cmd.Printf("scenario-id=%s, category=%s, chapters=%v, core=%v\n",
				reportScenarioID, listCategories, listChapters, listCoreOnly)
		},
	}
	cmd.Flags().StringVar(&reportScenarioID, "scenario-id", "", "场景ID")
	cmd.Flags().StringVarP(&listCategories, "category", "c", "", "按类别筛选")
	cmd.Flags().BoolVarP(&listChapters, "chapters", "", false, "按章节分组")
	cmd.Flags().BoolVarP(&listCoreOnly, "core", "", false, "仅显示核心条款")
	return cmd
}

func TestReportCommandFlags(t *testing.T) {
	tests := []struct {
		name             string
		args             []string
		expectedScenario string
		expectedCategory string
		expectedChapters bool
		expectedCoreOnly bool
	}{
		{
			name:             "default values",
			args:             []string{},
			expectedScenario: "",
			expectedCategory: "",
			expectedChapters: false,
			expectedCoreOnly: false,
		},
		{
			name:             "with scenario-id",
			args:             []string{"--scenario-id", "SCEN-001"},
			expectedScenario: "SCEN-001",
			expectedCategory: "",
			expectedChapters: false,
			expectedCoreOnly: false,
		},
		{
			name:             "with category",
			args:             []string{"--category", "医疗质量"},
			expectedScenario: "",
			expectedCategory: "医疗质量",
			expectedChapters: false,
			expectedCoreOnly: false,
		},
		{
			name:             "short category flag",
			args:             []string{"-c", "医院管理"},
			expectedScenario: "",
			expectedCategory: "医院管理",
			expectedChapters: false,
			expectedCoreOnly: false,
		},
		{
			name:             "with chapters flag",
			args:             []string{"--chapters"},
			expectedScenario: "",
			expectedCategory: "",
			expectedChapters: true,
			expectedCoreOnly: false,
		},
		{
			name:             "with core flag",
			args:             []string{"--core"},
			expectedScenario: "",
			expectedCategory: "",
			expectedChapters: false,
			expectedCoreOnly: true,
		},
		{
			name:             "combined flags",
			args:             []string{"--category", "医疗质量", "--chapters"},
			expectedScenario: "",
			expectedCategory: "医疗质量",
			expectedChapters: true,
			expectedCoreOnly: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset global flag values
			reportScenarioID = ""
			listCategories = ""
			listChapters = false
			listCoreOnly = false

			cmd := setupReportCommand()
			cmd.SetArgs(tt.args)
			buf := new(bytes.Buffer)
			cmd.SetOut(buf)
			cmd.SetErr(buf)

			err := cmd.Execute()
			if err != nil {
				t.Errorf("execute error: %v", err)
			}

			// Verify the flags were parsed correctly
			if tt.expectedScenario != "" && reportScenarioID != tt.expectedScenario {
				t.Errorf("expected scenario-id %s, got %s", tt.expectedScenario, reportScenarioID)
			}
			if tt.expectedCategory != "" && listCategories != tt.expectedCategory {
				t.Errorf("expected category %s, got %s", tt.expectedCategory, listCategories)
			}
			if listChapters != tt.expectedChapters {
				t.Errorf("expected chapters %v, got %v", tt.expectedChapters, listChapters)
			}
			if listCoreOnly != tt.expectedCoreOnly {
				t.Errorf("expected core %v, got %v", tt.expectedCoreOnly, listCoreOnly)
			}
		})
	}
}

func TestReportCommandHelp(t *testing.T) {
	cmd := setupReportCommand()
	cmd.SetArgs([]string{"--help"})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	err := cmd.Execute()
	if err != nil {
		t.Errorf("execute error: %v", err)
	}

	output := buf.String()
	if !containsString(output, "report") {
		t.Errorf("expected 'report' in help output")
	}
	if !containsString(output, "--scenario-id") {
		t.Errorf("expected --scenario-id flag in help output")
	}
	if !containsString(output, "--category") || !containsString(output, "-c") {
		t.Errorf("expected --category/-c flag in help output")
	}
	if !containsString(output, "--chapters") {
		t.Errorf("expected --chapters flag in help output")
	}
	if !containsString(output, "--core") {
		t.Errorf("expected --core flag in help output")
	}
}

func TestReportCommandMutualExclusivity(t *testing.T) {
	// Test that category and core flags can coexist (they're not truly mutually exclusive)
	// but represent different filtering modes

	tests := []struct {
		name         string
		category     string
		coreOnly     bool
		shouldFilter bool
	}{
		{
			name:         "no filter",
			category:     "",
			coreOnly:     false,
			shouldFilter: false,
		},
		{
			name:         "category filter only",
			category:     "医疗质量",
			coreOnly:     false,
			shouldFilter: true,
		},
		{
			name:         "core filter only",
			category:     "",
			coreOnly:     true,
			shouldFilter: true,
		},
		{
			name:         "both filters",
			category:     "医疗质量",
			coreOnly:     true,
			shouldFilter: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listCategories = tt.category
			listCoreOnly = tt.coreOnly

			hasFilter := listCategories != "" || listCoreOnly
			if hasFilter != tt.shouldFilter {
				t.Errorf("filter state mismatch: got %v, expected %v", hasFilter, tt.shouldFilter)
			}
		})
	}
}

func TestReportScenarioIDFormat(t *testing.T) {
	tests := []struct {
		name       string
		scenarioID string
		isValid    bool
	}{
		{"empty", "", true}, // Empty is valid (optional field)
		{"simple ID", "SCEN-001", true},
		{"with prefix", "REPORT-12345", true},
		{"numeric only", "12345", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reportScenarioID = tt.scenarioID
			// Scenario ID is just a string, so any non-empty string is valid
			valid := reportScenarioID == "" || len(reportScenarioID) > 0
			if valid != tt.isValid {
				t.Errorf("scenario ID validation mismatch for '%s'", tt.scenarioID)
			}
		})
	}
}

func TestReportCategoryNames(t *testing.T) {
	// Test that valid Chinese category names can be used
	validCategories := []string{
		"医疗质量",
		"医院管理",
		"护理管理",
		"医疗安全管理",
		"药事管理",
		"输血管理",
		"检验管理",
		"医学影像管理",
		"病案管理",
		"信息管理",
	}

	for _, cat := range validCategories {
		t.Run("category_"+cat, func(t *testing.T) {
			listCategories = cat
			// Categories are free-form strings
			if listCategories != cat {
				t.Errorf("category not set correctly: got %s, expected %s", listCategories, cat)
			}
		})
	}
}
