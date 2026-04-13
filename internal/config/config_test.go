package config

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// Test loading from non-existent config (should use defaults)
	cfg, err := LoadConfig("")
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	// Check defaults
	if cfg.InspectionType != "等级评审" {
		t.Errorf("Expected default inspection_type '等级评审', got '%s'", cfg.InspectionType)
	}
	if cfg.DurationMinutes != 120 {
		t.Errorf("Expected default duration_minutes 120, got %d", cfg.DurationMinutes)
	}
	if cfg.Seed != 0 {
		t.Errorf("Expected default seed 0, got %d", cfg.Seed)
	}
	if cfg.Port != 8080 {
		t.Errorf("Expected default port 8080, got %d", cfg.Port)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("Expected default log_level 'info', got '%s'", cfg.LogLevel)
	}
}

func TestLoadConfigFromFile(t *testing.T) {
	// Create a temporary config file
	tmpDir := t.TempDir()
	configContent := `
inspection_type: "飞检"
duration_minutes: 90
seed: 12345
priority_departments: "信息科,医务科"
output_format: "json"
log_level: "debug"
port: 9090
`
	tmpFile, err := os.CreateTemp(tmpDir, "config-*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(configContent); err != nil {
		t.Fatalf("Failed to write config: %v", err)
	}
	tmpFile.Close()

	cfg, err := LoadConfig(tmpFile.Name())
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.InspectionType != "飞检" {
		t.Errorf("Expected inspection_type '飞检', got '%s'", cfg.InspectionType)
	}
	if cfg.DurationMinutes != 90 {
		t.Errorf("Expected duration_minutes 90, got %d", cfg.DurationMinutes)
	}
	if cfg.Seed != 12345 {
		t.Errorf("Expected seed 12345, got %d", cfg.Seed)
	}
	if cfg.Port != 9090 {
		t.Errorf("Expected port 9090, got %d", cfg.Port)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("Expected log_level 'debug', got '%s'", cfg.LogLevel)
	}
}

func TestGetPriorityDepts(t *testing.T) {
	cfg := &Config{PriorityDepts: "医务科,信息科,护理部"}

	depts := cfg.GetPriorityDepts()
	if len(depts) != 3 {
		t.Errorf("Expected 3 departments, got %d", len(depts))
	}
	if depts[0] != "医务科" || depts[1] != "信息科" || depts[2] != "护理部" {
		t.Errorf("Unexpected departments: %v", depts)
	}
}

func TestGetPriorityDeptsEmpty(t *testing.T) {
	cfg := &Config{PriorityDepts: ""}

	depts := cfg.GetPriorityDepts()
	if len(depts) != 0 {
		t.Errorf("Expected 0 departments for empty string, got %d", len(depts))
	}
}

func TestGetPriorityDeptsWithSpaces(t *testing.T) {
	cfg := &Config{PriorityDepts: "医务科, 信息科 , 护理部"}

	depts := cfg.GetPriorityDepts()
	if len(depts) != 3 {
		t.Errorf("Expected 3 departments, got %d", len(depts))
	}
	if depts[0] != "医务科" || depts[1] != "信息科" || depts[2] != "护理部" {
		t.Errorf("Unexpected departments: %v", depts)
	}
}

func TestEnsureDataDirs(t *testing.T) {
	tmpDir := t.TempDir()
	oldCwd, _ := os.Getwd()
	defer os.Chdir(oldCwd)

	os.Chdir(tmpDir)

	err := EnsureDataDirs()
	if err != nil {
		t.Fatalf("EnsureDataDirs failed: %v", err)
	}

	// Check directories exist
	for _, dir := range []string{"data", "logs", "templates"} {
		info, err := os.Stat(dir)
		if err != nil {
			t.Errorf("Directory %s does not exist: %v", dir, err)
		} else if !info.IsDir() {
			t.Errorf("Path %s exists but is not a directory", dir)
		}
	}
}
