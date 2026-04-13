package clause

import (
	"inspection-war-game/internal/models"
)

// FilterOptions contains filtering criteria for clauses
type FilterOptions struct {
	Chapter  string
	Category string
	IsCore   *bool // nil means don't filter by core status
	MinRate  float64
	MaxRate  float64
}

// Filter applies filtering options to the clause database and returns matching clauses
func (db *ClauseDatabase) Filter(opts FilterOptions) []models.Clause {
	result := make([]models.Clause, 0)

	for _, c := range db.clauses {
		if opts.Chapter != "" && c.Chapter != opts.Chapter {
			continue
		}
		if opts.Category != "" && c.Category != opts.Category {
			continue
		}
		if opts.IsCore != nil && c.IsCore != *opts.IsCore {
			continue
		}
		if opts.MinRate > 0 && c.HistoryRate < opts.MinRate {
			continue
		}
		if opts.MaxRate > 0 && c.HistoryRate > opts.MaxRate {
			continue
		}
		result = append(result, c)
	}

	return result
}

// GetChapters returns all unique chapters in the database
func (db *ClauseDatabase) GetChapters() []string {
	seen := make(map[string]bool)
	var chapters []string
	for _, c := range db.clauses {
		if !seen[c.Chapter] {
			seen[c.Chapter] = true
			chapters = append(chapters, c.Chapter)
		}
	}
	return chapters
}

// GetCategories returns all unique categories in the database
func (db *ClauseDatabase) GetCategories() []string {
	seen := make(map[string]bool)
	var categories []string
	for _, c := range db.clauses {
		if !seen[c.Category] {
			seen[c.Category] = true
			categories = append(categories, c.Category)
		}
	}
	return categories
}

// GetCategoriesByChapter returns categories for a specific chapter
func (db *ClauseDatabase) GetCategoriesByChapter(chapter string) []string {
	seen := make(map[string]bool)
	var categories []string
	for _, c := range db.clauses {
		if c.Chapter == chapter && !seen[c.Category] {
			seen[c.Category] = true
			categories = append(categories, c.Category)
		}
	}
	return categories
}

// GetClausesByChapter returns all clauses in a specific chapter
func (db *ClauseDatabase) GetClausesByChapter(chapter string) []models.Clause {
	return db.Filter(FilterOptions{Chapter: chapter})
}

// GetClausesByCategory returns all clauses in a specific category
func (db *ClauseDatabase) GetClausesByCategory(category string) []models.Clause {
	return db.Filter(FilterOptions{Category: category})
}

// GetCoreClauses returns only core clauses
func (db *ClauseDatabase) GetCoreClauses() []models.Clause {
	isCore := true
	return db.Filter(FilterOptions{IsCore: &isCore})
}

// GetLowPassRateClauses returns clauses with pass rate below threshold
func (db *ClauseDatabase) GetLowPassRateClauses(threshold float64) []models.Clause {
	return db.Filter(FilterOptions{MaxRate: threshold})
}

// GetClauseByID returns a clause by its ID
func (db *ClauseDatabase) GetClauseByID(id string) *models.Clause {
	for i := range db.clauses {
		if db.clauses[i].ID == id {
			return &db.clauses[i]
		}
	}
	return nil
}

// Count returns the total number of clauses
func (db *ClauseDatabase) Count() int {
	return len(db.clauses)
}

// CountByChapter returns the number of clauses per chapter
func (db *ClauseDatabase) CountByChapter() map[string]int {
	counts := make(map[string]int)
	for _, c := range db.clauses {
		counts[c.Chapter]++
	}
	return counts
}

// CountByCategory returns the number of clauses per category
func (db *ClauseDatabase) CountByCategory() map[string]int {
	counts := make(map[string]int)
	for _, c := range db.clauses {
		counts[c.Category]++
	}
	return counts
}
