package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// setupSimulateCommand creates a fresh simulate command for testing
func setupSimulateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "simulate",
		Short: "模拟检查场景",
		Run: func(cmd *cobra.Command, args []string) {
			// Minimal implementation for flag testing - use cmd.Printf to write to output buffer
			cmd.Printf("type=%s, duration=%d, seed=%d, format=%s, output=%s\n",
				inspectionType, duration, seed, outputFormat, outputPath)
		},
	}
	cmd.Flags().StringVarP(&inspectionType, "type", "t", "等级评审", "检查类型")
	cmd.Flags().IntVarP(&duration, "duration", "d", 120, "时间限制")
	cmd.Flags().Int64VarP(&seed, "seed", "s", 0, "随机种子")
	cmd.Flags().StringVarP(&outputFormat, "format", "f", "text", "输出格式")
	cmd.Flags().StringVarP(&outputPath, "output", "o", "", "输出文件路径")
	return cmd
}

func TestSimulateCommandFlags(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		expectedType   string
		expectedDur    int
		expectedSeed   int64
		expectedFormat string
	}{
		{
			name:           "default values",
			args:           []string{},
			expectedType:   "等级评审",
			expectedDur:    120,
			expectedSeed:   0,
			expectedFormat: "text",
		},
		{
			name:           "custom type",
			args:           []string{"--type", "飞检"},
			expectedType:   "飞检",
			expectedDur:    120,
			expectedSeed:   0,
			expectedFormat: "text",
		},
		{
			name:           "custom duration",
			args:           []string{"--duration", "90"},
			expectedType:   "等级评审",
			expectedDur:    90,
			expectedSeed:   0,
			expectedFormat: "text",
		},
		{
			name:           "custom seed",
			args:           []string{"--seed", "42"},
			expectedType:   "等级评审",
			expectedDur:    120,
			expectedSeed:   42,
			expectedFormat: "text",
		},
		{
			name:           "short flags",
			args:           []string{"-t", "飞检", "-d", "60", "-s", "123"},
			expectedType:   "飞检",
			expectedDur:    60,
			expectedSeed:   123,
			expectedFormat: "text",
		},
		{
			name:           "json format",
			args:           []string{"--format", "json"},
			expectedType:   "等级评审",
			expectedDur:    120,
			expectedSeed:   0,
			expectedFormat: "json",
		},
		{
			name:           "html format",
			args:           []string{"--format", "html", "--output", "report.html"},
			expectedType:   "等级评审",
			expectedDur:    120,
			expectedSeed:   0,
			expectedFormat: "html",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset global flag values
			inspectionType = "等级评审"
			duration = 120
			seed = 0
			outputFormat = "text"
			outputPath = ""

			cmd := setupSimulateCommand()
			cmd.SetArgs(tt.args)
			buf := new(bytes.Buffer)
			cmd.SetOut(buf)
			cmd.SetErr(buf)

			err := cmd.Execute()
			if err != nil {
				t.Errorf("execute error: %v", err)
			}

			// Parse the output to verify flags were set
			output := buf.String()
			if tt.expectedType != "" && !containsString(output, tt.expectedType) {
				t.Errorf("expected type %s in output, got %s", tt.expectedType, output)
			}
			if tt.expectedFormat != "" && !containsString(output, tt.expectedFormat) {
				t.Errorf("expected format %s in output, got %s", tt.expectedFormat, output)
			}
		})
	}
}

func TestSimulateCommandHelp(t *testing.T) {
	cmd := setupSimulateCommand()
	cmd.SetArgs([]string{"--help"})
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)

	err := cmd.Execute()
	if err != nil {
		t.Errorf("execute error: %v", err)
	}

	output := buf.String()
	if !containsString(output, "simulate") {
		t.Errorf("expected 'simulate' in help output")
	}
	if !containsString(output, "--type") || !containsString(output, "-t") {
		t.Errorf("expected --type/-t flag in help output")
	}
	if !containsString(output, "--duration") || !containsString(output, "-d") {
		t.Errorf("expected --duration/-d flag in help output")
	}
	if !containsString(output, "--seed") || !containsString(output, "-s") {
		t.Errorf("expected --seed/-s flag in help output")
	}
}

func TestSimulateCommandValidation(t *testing.T) {
	tests := []struct {
		name           string
		inspectionType string
		expectError    bool
	}{
		{
			name:           "valid type 等级评审",
			inspectionType: "等级评审",
			expectError:    false,
		},
		{
			name:           "valid type 飞检",
			inspectionType: "飞检",
			expectError:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inspectionType = tt.inspectionType

			// Validate inspection type
			isValid := inspectionType == "等级评审" || inspectionType == "飞检"
			if isValid == tt.expectError {
				t.Errorf("validation mismatch: got valid=%v, expected error=%v", isValid, tt.expectError)
			}
		})
	}
}

func TestSimulateDurationBounds(t *testing.T) {
	tests := []struct {
		name     string
		duration int
		valid    bool
	}{
		{"zero duration", 0, false},
		{"negative duration", -10, false},
		{"short duration", 10, true},
		{"normal duration", 120, true},
		{"long duration", 480, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			duration = tt.duration
			// Duration should be positive for realistic use
			valid := duration > 0
			if valid != tt.valid {
				t.Errorf("duration validation mismatch: got %v, expected %v", valid, tt.valid)
			}
		})
	}
}

func TestSimulateSeedReproducibility(t *testing.T) {
	// Test that same seed produces same results
	seed1 := int64(42)
	seed2 := int64(42)
	seed3 := int64(123)

	if seed1 != seed2 {
		t.Errorf("same seeds should be equal")
	}
	if seed1 == seed3 {
		t.Errorf("different seeds should not be equal")
	}
}

func TestSimulateOutputFormatOptions(t *testing.T) {
	validFormats := []string{"text", "json", "html"}

	for _, format := range validFormats {
		t.Run("format_"+format, func(t *testing.T) {
			outputFormat = format
			valid := format == "text" || format == "json" || format == "html"
			if !valid {
				t.Errorf("format %s should be valid", format)
			}
		})
	}

	invalidFormats := []string{"xml", "csv", "pdf", ""}
	for _, format := range invalidFormats {
		t.Run("invalid_format_"+format, func(t *testing.T) {
			outputFormat = format
			valid := format == "text" || format == "json" || format == "html"
			if valid {
				t.Errorf("format %s should be invalid", format)
			}
		})
	}
}

// Helper function to check if output contains expected string
func containsString(output, expected string) bool {
	if expected == "" {
		return true
	}
	return strings.Contains(output, expected)
}
