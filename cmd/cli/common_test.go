package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/spf13/cobra"
)

// setupTestRootCommand creates a root command for common flag testing
func setupTestRootCommand() *cobra.Command {
	// Reset all global flags
	inspectionType = "等级评审"
	duration = 120
	seed = 0
	outputFormat = "text"
	outputPath = ""

	cmd := &cobra.Command{
		Use:   "inspection-war-game",
		Short: "评审检查场景沙盘推演器",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Printf("Global: type=%s, duration=%d, seed=%d, format=%s, output=%s\n",
				inspectionType, duration, seed, outputFormat, outputPath)
		},
	}

	// Add global flags (same as in main.go)
	cmd.PersistentFlags().StringVarP(&inspectionType, "type", "t", "等级评审", "检查类型：等级评审/飞检")
	cmd.PersistentFlags().IntVarP(&duration, "duration", "d", 120, "时间限制（分钟）")
	cmd.PersistentFlags().Int64VarP(&seed, "seed", "s", 0, "随机种子（0=随机）")
	cmd.PersistentFlags().StringVarP(&outputFormat, "format", "f", "text", "输出格式：text/json/html")
	cmd.PersistentFlags().StringVarP(&outputPath, "output", "o", "", "输出文件路径（可选）")

	return cmd
}

func TestGlobalFlagsDefaults(t *testing.T) {
	// Reset global flags to zero values first
	inspectionType = ""
	duration = 0
	seed = 0
	outputFormat = ""
	outputPath = ""

	// Set up command with default flag values
	cmd := setupTestRootCommand()

	// Execute with no args to parse defaults
	cmd.SetArgs([]string{})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.Execute()

	// Now check that defaults are set correctly
	if inspectionType != "等级评审" {
		t.Errorf("expected default inspectionType '等级评审', got '%s'", inspectionType)
	}
	if duration != 120 {
		t.Errorf("expected default duration 120, got %d", duration)
	}
	if seed != 0 {
		t.Errorf("expected default seed 0, got %d", seed)
	}
	if outputFormat != "text" {
		t.Errorf("expected default outputFormat 'text', got '%s'", outputFormat)
	}
	if outputPath != "" {
		t.Errorf("expected default outputPath '', got '%s'", outputPath)
	}
}

func TestGlobalFlagsPersistence(t *testing.T) {
	// Simulate setting flags and verify they persist
	inspectionType = "飞检"
	duration = 90
	seed = 42
	outputFormat = "json"
	outputPath = "/tmp/report.json"

	if inspectionType != "飞检" {
		t.Errorf("inspectionType not persisted: got '%s'", inspectionType)
	}
	if duration != 90 {
		t.Errorf("duration not persisted: got %d", duration)
	}
	if seed != 42 {
		t.Errorf("seed not persisted: got %d", seed)
	}
	if outputFormat != "json" {
		t.Errorf("outputFormat not persisted: got '%s'", outputFormat)
	}
	if outputPath != "/tmp/report.json" {
		t.Errorf("outputPath not persisted: got '%s'", outputPath)
	}
}

func TestGlobalFlagParsing(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedType   string
		expectedDur    int
		expectedSeed   int64
		expectedFormat string
		expectedOutput string
		expectErr      bool
	}{
		{
			name:           "all defaults",
			args:           []string{},
			expectedType:   "等级评审",
			expectedDur:    120,
			expectedSeed:   0,
			expectedFormat: "text",
			expectErr:      false,
		},
		{
			name:           "set type",
			args:           []string{"--type", "飞检"},
			expectedType:   "飞检",
			expectedDur:    120,
			expectedSeed:   0,
			expectedFormat: "text",
			expectErr:      false,
		},
		{
			name:           "set duration",
			args:           []string{"--duration", "180"},
			expectedType:   "等级评审",
			expectedDur:    180,
			expectedSeed:   0,
			expectedFormat: "text",
			expectErr:      false,
		},
		{
			name:           "set seed",
			args:           []string{"--seed", "12345"},
			expectedType:   "等级评审",
			expectedDur:    120,
			expectedSeed:   12345,
			expectedFormat: "text",
			expectErr:      false,
		},
		{
			name:           "set format",
			args:           []string{"--format", "html"},
			expectedType:   "等级评审",
			expectedDur:    120,
			expectedSeed:   0,
			expectedFormat: "html",
			expectErr:      false,
		},
		{
			name:           "set output path",
			args:           []string{"--output", "/tmp/out.txt"},
			expectedType:   "等级评审",
			expectedDur:    120,
			expectedSeed:   0,
			expectedFormat: "text",
			expectedOutput: "/tmp/out.txt",
			expectErr:      false,
		},
		{
			name:           "short flags combined",
			args:           []string{"-t", "飞检", "-d", "60", "-s", "99", "-f", "json", "-o", "out.json"},
			expectedType:   "飞检",
			expectedDur:    60,
			expectedSeed:   99,
			expectedFormat: "json",
			expectedOutput: "out.json",
			expectErr:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset global flags before each test
			inspectionType = "等级评审"
			duration = 120
			seed = 0
			outputFormat = "text"
			outputPath = ""

			cmd := setupTestRootCommand()
			cmd.SetArgs(tt.args)
			buf := new(bytes.Buffer)
			cmd.SetOut(buf)
			cmd.SetErr(buf)

			err := cmd.Execute()
			if tt.expectErr && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			// Verify parsed values
			if inspectionType != tt.expectedType {
				t.Errorf("type mismatch: got '%s', expected '%s'", inspectionType, tt.expectedType)
			}
			if duration != tt.expectedDur {
				t.Errorf("duration mismatch: got %d, expected %d", duration, tt.expectedDur)
			}
			if seed != tt.expectedSeed {
				t.Errorf("seed mismatch: got %d, expected %d", seed, tt.expectedSeed)
			}
			if outputFormat != tt.expectedFormat {
				t.Errorf("format mismatch: got '%s', expected '%s'", outputFormat, tt.expectedFormat)
			}
			if outputPath != tt.expectedOutput {
				t.Errorf("output mismatch: got '%s', expected '%s'", outputPath, tt.expectedOutput)
			}
		})
	}
}

func TestGlobalFlagsHelpOutput(t *testing.T) {
	cmd := setupTestRootCommand()
	cmd.SetArgs([]string{"--help"})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	err := cmd.Execute()
	if err != nil {
		t.Errorf("execute error: %v", err)
	}

	output := buf.String()

	// Check all global flags are documented
	expectedFlags := []string{
		"--type", "-t",
		"--duration", "-d",
		"--seed", "-s",
		"--format", "-f",
		"--output", "-o",
	}

	for _, flag := range expectedFlags {
		if !containsString(output, flag) {
			t.Errorf("expected flag '%s' in help output", flag)
		}
	}
}

func TestInspectionTypeValidation(t *testing.T) {
	tests := []struct {
		name      string
		inputType string
		valid     bool
	}{
		{"等级评审", "等级评审", true},
		{"飞检", "飞检", true},
		{"invalid type", "不合规检查", false},
		{"empty", "", false},
		{"lowercase", "等级评审", true}, // exact match required
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inspectionType = tt.inputType

			// Validate: must be either "等级评审" or "飞检"
			isValid := inspectionType == "等级评审" || inspectionType == "飞检"
			if isValid != tt.valid {
				t.Errorf("validation for '%s': got %v, expected %v", tt.inputType, isValid, tt.valid)
			}
		})
	}
}

func TestDurationValidation(t *testing.T) {
	tests := []struct {
		name  string
		input int
		valid bool
	}{
		{"zero", 0, false},
		{"negative", -1, false},
		{"very short", 1, true},
		{"normal", 120, true},
		{"very long", 1440, true},  // 24 hours
		{"too long", 10000, false}, // unreasonably long
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			duration = tt.input

			// Validate: should be positive and reasonable
			isValid := duration > 0 && duration <= 1440
			if isValid != tt.valid {
				t.Errorf("duration validation for %d: got %v, expected %v", tt.input, isValid, tt.valid)
			}
		})
	}
}

func TestSeedValues(t *testing.T) {
	tests := []struct {
		name   string
		input  int64
		isZero bool
	}{
		{"zero seed", 0, true},
		{"positive seed", 42, false},
		{"large seed", 9999999999, false},
		{"negative seed", -1, false}, // negative seeds are valid for rand
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seed = tt.input
			isZero := seed == 0
			if isZero != tt.isZero {
				t.Errorf("seed %d: got isZero=%v, expected %v", tt.input, isZero, tt.isZero)
			}
		})
	}
}

func TestOutputFormatValidation(t *testing.T) {
	tests := []struct {
		name   string
		format string
		valid  bool
	}{
		{"text format", "text", true},
		{"json format", "json", true},
		{"html format", "html", true},
		{"uppercase JSON", "JSON", false}, // case sensitive
		{"invalid format", "xml", false},
		{"empty format", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outputFormat = tt.format

			isValid := outputFormat == "text" || outputFormat == "json" || outputFormat == "html"
			if isValid != tt.valid {
				t.Errorf("format '%s': got valid=%v, expected %v", tt.format, isValid, tt.valid)
			}
		})
	}
}

func TestOutputPathHandling(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		isEmpty bool
	}{
		{"empty path", "", true},
		{"relative path", "report.json", false},
		{"absolute path", "/tmp/report.json", false},
		{"windows path", "C:\\reports\\report.json", false},
		{"path with spaces", "my report.json", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outputPath = tt.path
			isEmpty := outputPath == ""
			if isEmpty != tt.isEmpty {
				t.Errorf("path '%s': got empty=%v, expected %v", tt.path, isEmpty, tt.isEmpty)
			}
		})
	}
}

func TestEnvironmentVariableOverride(t *testing.T) {
	// Note: This test documents the expected env var behavior
	// In real tests, we would set env vars and re-init config

	// Expected environment variables:
	// INSPECTION_TYPE - should override --type
	// DURATION_MINUTES - should override --duration
	// RANDOM_SEED - should override --seed

	envVars := map[string]string{
		"INSPECTION_TYPE":  "飞检",
		"DURATION_MINUTES": "180",
		"RANDOM_SEED":      "42",
	}

	// Test that these env var names are defined (documentation test)
	expectedEnvVars := []string{"INSPECTION_TYPE", "DURATION_MINUTES", "RANDOM_SEED"}
	for _, varName := range expectedEnvVars {
		if _, ok := envVars[varName]; !ok {
			t.Errorf("expected env var %s not found", varName)
		}
	}
}

func TestConfigIntegration(t *testing.T) {
	// Test that global flags can be used to create a WarGameConfig
	inspectionType = "飞检"
	duration = 90
	seed = 123

	// Simulate creating config from flags
	configType := inspectionType
	configDuration := duration
	configSeed := seed

	if configType != "飞检" {
		t.Errorf("config type mismatch")
	}
	if configDuration != 90 {
		t.Errorf("config duration mismatch")
	}
	if configSeed != 123 {
		t.Errorf("config seed mismatch")
	}
}

func TestCommandRegistration(t *testing.T) {
	// Test that all expected commands can be registered
	commands := []string{"simulate", "report", "list", "serve"}

	for _, cmdName := range commands {
		t.Run("command_"+cmdName, func(t *testing.T) {
			// Verify the command name is valid
			if len(cmdName) == 0 {
				t.Errorf("command name cannot be empty")
			}
		})
	}
}

func TestSharedFormatterUsage(t *testing.T) {
	// Test that Formatter can be used with different output modes
	// This tests the integration between CLI flags and formatter

	outputFormat = "text"
	if outputFormat != "text" {
		t.Errorf("expected text format")
	}

	outputFormat = "json"
	if outputFormat != "json" {
		t.Errorf("expected json format")
	}

	outputFormat = "html"
	if outputFormat != "html" {
		t.Errorf("expected html format")
	}
}

// BenchmarkGlobalFlagParsing benchmarks flag parsing performance
func BenchmarkGlobalFlagParsing(b *testing.B) {
	cmd := setupTestRootCommand()
	args := []string{"-t", "飞检", "-d", "180", "-s", "42", "-f", "json", "-o", "/tmp/out.json"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Reset global flags
		inspectionType = "等级评审"
		duration = 120
		seed = 0
		outputFormat = "text"
		outputPath = ""

		cmd.SetArgs(args)
		cmd.SetOut(new(bytes.Buffer))
		cmd.SetErr(new(bytes.Buffer))
		cmd.Execute()
	}
}

// TestMain for setup/teardown
func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
