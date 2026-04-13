package models

// InspectionType represents the type of inspection
type InspectionType string

const (
	InspectionTypeLevelReview InspectionType = "等级评审" // 等级医院评审
	InspectionTypeSpotCheck   InspectionType = "飞检"   // 飞行检查
)

// WarGameConfig represents the configuration for a war game session
type WarGameConfig struct {
	Type          InspectionType `json:"type"`
	Duration      int            `json:"duration"`       // 时间限制（分钟）
	PriorityDepts []string       `json:"priority_depts"` // 优先检查科室
	Seed          int64          `json:"seed"`           // 随机种子
	OutputFormat  string         `json:"output_format"`  // 输出格式: text/json/html
	OutputPath    string         `json:"output_path"`    // 输出文件路径
}

// NewWarGameConfig creates a new WarGameConfig with default values
func NewWarGameConfig() *WarGameConfig {
	return &WarGameConfig{
		Type:          InspectionTypeLevelReview,
		Duration:      120,
		PriorityDepts: []string{},
		Seed:          0,
		OutputFormat:  "text",
		OutputPath:    "",
	}
}
