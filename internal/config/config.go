package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
type Config struct {
	InspectionType  string
	DurationMinutes int
	Seed            int64
	PriorityDepts   string
	OutputFormat    string
	LogLevel        string
	Port            int
	ClauseDBPath    string
	HistoryPath     string
	DeptMappingPath string
}

// LoadConfig loads configuration from config.yaml with environment variable overrides
func LoadConfig(configPath string) (*Config, error) {
	v := viper.New()

	// Set defaults
	v.SetDefault("inspection_type", "等级评审")
	v.SetDefault("duration_minutes", 120)
	v.SetDefault("seed", 0)
	v.SetDefault("priority_departments", "医务科,信息科,护理部,院感科")
	v.SetDefault("output_format", "text")
	v.SetDefault("log_level", "info")
	v.SetDefault("port", 8080)
	v.SetDefault("clause_db_path", "data/clause_database.json")
	v.SetDefault("history_path", "data/simulated_history.json")
	v.SetDefault("department_mapping_path", "data/department_mapping.json")

	// Load from config file if provided
	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		// Search for config.yaml in common locations
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
		v.AddConfigPath("data")
		v.AddConfigPath("../data")
	}

	// Read config file (don't fail if not found, use defaults)
	if err := v.ReadInConfig(); err != nil {
		// Only warn if config file was expected but not found
		if configPath != "" {
			fmt.Printf("Warning: config file not found at %s: %v\n", configPath, err)
		}
	}

	// Environment variable overrides
	v.SetEnvPrefix("INSPECTION")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Bind env vars explicitly
	_ = v.BindEnv("inspection_type", "INSPECTION_TYPE")
	_ = v.BindEnv("duration_minutes", "DURATION_MINUTES")
	_ = v.BindEnv("seed", "SEED")
	_ = v.BindEnv("priority_departments", "PRIORITY_DEPTS")
	_ = v.BindEnv("output_format", "OUTPUT_FORMAT")
	_ = v.BindEnv("log_level", "LOG_LEVEL")
	_ = v.BindEnv("port", "PORT")
	_ = v.BindEnv("clause_db_path", "CLAUSE_DB_PATH")
	_ = v.BindEnv("history_path", "HISTORY_PATH")
	_ = v.BindEnv("department_mapping_path", "DEPT_MAPPING_PATH")

	cfg := &Config{
		InspectionType:  v.GetString("inspection_type"),
		DurationMinutes: v.GetInt("duration_minutes"),
		Seed:            v.GetInt64("seed"),
		PriorityDepts:   v.GetString("priority_departments"),
		OutputFormat:    v.GetString("output_format"),
		LogLevel:        v.GetString("log_level"),
		Port:            v.GetInt("port"),
		ClauseDBPath:    v.GetString("clause_db_path"),
		HistoryPath:     v.GetString("history_path"),
		DeptMappingPath: v.GetString("department_mapping_path"),
	}

	return cfg, nil
}

// GetInspectionType returns the inspection type
func (c *Config) GetInspectionType() string {
	return c.InspectionType
}

// GetDuration returns the duration in minutes
func (c *Config) GetDuration() int {
	return c.DurationMinutes
}

// GetSeed returns the random seed
func (c *Config) GetSeed() int64 {
	return c.Seed
}

// GetPriorityDepts returns the priority departments as a slice
func (c *Config) GetPriorityDepts() []string {
	if c.PriorityDepts == "" {
		return []string{}
	}
	depts := strings.Split(c.PriorityDepts, ",")
	result := make([]string, 0, len(depts))
	for _, d := range depts {
		d = strings.TrimSpace(d)
		if d != "" {
			result = append(result, d)
		}
	}
	return result
}

// GetOutputFormat returns the output format
func (c *Config) GetOutputFormat() string {
	return c.OutputFormat
}

// GetLogLevel returns the log level
func (c *Config) GetLogLevel() string {
	return c.LogLevel
}

// GetPort returns the web server port
func (c *Config) GetPort() int {
	return c.Port
}

// GetClauseDBPath returns the clause database path
func (c *Config) GetClauseDBPath() string {
	return c.ClauseDBPath
}

// GetHistoryPath returns the history data path
func (c *Config) GetHistoryPath() string {
	return c.HistoryPath
}

// GetDeptMappingPath returns the department mapping path
func (c *Config) GetDeptMappingPath() string {
	return c.DeptMappingPath
}

// LoadConfigFromEnv loads configuration only from environment variables (for testing)
func LoadConfigFromEnv() (*Config, error) {
	v := viper.New()
	v.SetEnvPrefix("INSPECTION")
	v.AutomaticEnv()

	cfg := &Config{
		InspectionType:  v.GetString("inspection_type"),
		DurationMinutes: v.GetInt("duration_minutes"),
		Seed:            v.GetInt64("seed"),
		PriorityDepts:   v.GetString("priority_departments"),
		OutputFormat:    v.GetString("output_format"),
		LogLevel:        v.GetString("log_level"),
		Port:            v.GetInt("port"),
		ClauseDBPath:    v.GetString("clause_db_path"),
		HistoryPath:     v.GetString("history_path"),
		DeptMappingPath: v.GetString("department_mapping_path"),
	}

	return cfg, nil
}

// EnsureDataDirs ensures required data directories exist
func EnsureDataDirs() error {
	dirs := []string{"data", "logs", "templates"}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}
	return nil
}
