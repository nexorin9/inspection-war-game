package clause

import (
	"encoding/json"
	"fmt"
	"os"

	"inspection-war-game/internal/models"
)

// ClauseDatabaseFile represents the JSON structure of the clause database file
type ClauseDatabaseFile struct {
	Version  string      `json:"version"`
	Name     string      `json:"name"`
	Chapters []Chapter   `json:"chapters"`
	Clauses  []ClauseDTO `json:"clauses"`
}

// Chapter represents a chapter in the inspection standards
type Chapter struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Categories []string `json:"categories"`
}

// ClauseDTO represents a clause as stored in JSON
type ClauseDTO struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	Chapter     string  `json:"chapter"`
	IsCore      bool    `json:"is_core"`
	HistoryRate float64 `json:"history_rate"`
}

// Load reads and parses the clause database from a JSON file
func Load(path string) (*ClauseDatabase, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read clause database file: %w", err)
	}

	var dbFile ClauseDatabaseFile
	if err := json.Unmarshal(data, &dbFile); err != nil {
		return nil, fmt.Errorf("failed to parse clause database JSON: %w", err)
	}

	// Convert DTOs to model clauses
	clauses := make([]models.Clause, 0, len(dbFile.Clauses))
	for _, dto := range dbFile.Clauses {
		clauses = append(clauses, models.Clause{
			ID:          dto.ID,
			Name:        dto.Name,
			Category:    dto.Category,
			Chapter:     dto.Chapter,
			IsCore:      dto.IsCore,
			HistoryRate: dto.HistoryRate,
		})
	}

	return &ClauseDatabase{
		Version:  dbFile.Version,
		Name:     dbFile.Name,
		Chapters: dbFile.Chapters,
		clauses:  clauses,
	}, nil
}

// LoadFromBytes parses clause database from byte slice
func LoadFromBytes(data []byte) (*ClauseDatabase, error) {
	var dbFile ClauseDatabaseFile
	if err := json.Unmarshal(data, &dbFile); err != nil {
		return nil, fmt.Errorf("failed to parse clause database JSON: %w", err)
	}

	clauses := make([]models.Clause, 0, len(dbFile.Clauses))
	for _, dto := range dbFile.Clauses {
		clauses = append(clauses, models.Clause{
			ID:          dto.ID,
			Name:        dto.Name,
			Category:    dto.Category,
			Chapter:     dto.Chapter,
			IsCore:      dto.IsCore,
			HistoryRate: dto.HistoryRate,
		})
	}

	return &ClauseDatabase{
		Version:  dbFile.Version,
		Name:     dbFile.Name,
		Chapters: dbFile.Chapters,
		clauses:  clauses,
	}, nil
}
