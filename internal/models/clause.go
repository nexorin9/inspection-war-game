package models

// Clause represents a single clause in the inspection database
type Clause struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	Chapter     string  `json:"chapter"`
	IsCore      bool    `json:"is_core"`
	HistoryRate float64 `json:"history_rate"`
}

// NewClause creates a new Clause instance
func NewClause(id, name, category, chapter string, isCore bool, historyRate float64) *Clause {
	return &Clause{
		ID:          id,
		Name:        name,
		Category:    category,
		Chapter:     chapter,
		IsCore:      isCore,
		HistoryRate: historyRate,
	}
}
