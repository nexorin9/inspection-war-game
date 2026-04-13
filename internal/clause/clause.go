package clause

import (
	"inspection-war-game/internal/models"
)

// ClauseDatabase provides access to the inspection clause data
type ClauseDatabase struct {
	Version  string
	Name     string
	Chapters []Chapter
	clauses  []models.Clause
}

// Clause represents a single clause in the inspection database
// Deprecated: Use models.Clause instead. This type alias is kept for compatibility.
type Clause = models.Clause

// New creates a new empty ClauseDatabase
func New() *ClauseDatabase {
	return &ClauseDatabase{
		clauses: []models.Clause{},
	}
}

// GetAllClauses returns all clauses
func (db *ClauseDatabase) GetAllClauses() []models.Clause {
	return db.clauses
}
