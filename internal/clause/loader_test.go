package clause

import (
	"testing"
)

func TestLoadFromBytes_EmptyDatabase(t *testing.T) {
	// Empty clauses array - valid JSON but no clauses
	emptyJSON := []byte(`{"version":"1.0","name":"空数据库","chapters":[],"clauses":[]}`)

	db, err := LoadFromBytes(emptyJSON)
	if err != nil {
		t.Fatalf("LoadFromBytes with empty database should not error, got: %v", err)
	}
	if db == nil {
		t.Fatal("LoadFromBytes returned nil database")
	}
	clauses := db.GetAllClauses()
	if len(clauses) != 0 {
		t.Errorf("expected 0 clauses, got %d", len(clauses))
	}
	core := db.GetCoreClauses()
	if len(core) != 0 {
		t.Errorf("expected 0 core clauses, got %d", len(core))
	}
}

func TestLoadFromBytes_CorruptedJSON(t *testing.T) {
	// Completely invalid JSON
	badJSON := []byte(`{this is not valid json}`)

	db, err := LoadFromBytes(badJSON)
	if err == nil {
		t.Error("LoadFromBytes with corrupted JSON should return an error")
	}
	if db != nil {
		t.Error("LoadFromBytes with corrupted JSON should return nil database")
	}
}

func TestLoadFromBytes_TruncatedJSON(t *testing.T) {
	// Truncated JSON
	truncated := []byte(`{"version":"1.0","name":"截断","chapters":[`)

	_, err := LoadFromBytes(truncated)
	if err == nil {
		t.Error("LoadFromBytes with truncated JSON should return an error")
	}
}

func TestLoadFromBytes_EmptyInput(t *testing.T) {
	// Empty byte slice
	_, err := LoadFromBytes([]byte{})
	if err == nil {
		t.Error("LoadFromBytes with empty input should return an error")
	}
}

func TestLoad_NonExistentFile(t *testing.T) {
	// Non-existent file path
	_, err := Load("/tmp/nonexistent_file_inspection_war_game_test_abc.json")
	if err == nil {
		t.Error("Load with non-existent file should return an error")
	}
}

func TestLoadFromBytes_SingleClause(t *testing.T) {
	singleClauseJSON := []byte(`{
		"version": "1.0",
		"name": "单条款测试",
		"chapters": [{"id": "ch1", "name": "第一章", "categories": ["质量"]}],
		"clauses": [
			{
				"id": "C1.1",
				"name": "质量管理",
				"category": "质量",
				"chapter": "ch1",
				"is_core": true,
				"history_rate": 0.75
			}
		]
	}`)

	db, err := LoadFromBytes(singleClauseJSON)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	clauses := db.GetAllClauses()
	if len(clauses) != 1 {
		t.Fatalf("expected 1 clause, got %d", len(clauses))
	}
	c := clauses[0]
	if c.ID != "C1.1" {
		t.Errorf("expected clause ID 'C1.1', got '%s'", c.ID)
	}
	if !c.IsCore {
		t.Error("expected clause to be core")
	}
	if c.HistoryRate != 0.75 {
		t.Errorf("expected history rate 0.75, got %f", c.HistoryRate)
	}

	// GetClauseByID
	found := db.GetClauseByID("C1.1")
	if found == nil {
		t.Error("GetClauseByID should find the clause")
	}
	notFound := db.GetClauseByID("NONEXISTENT")
	if notFound != nil {
		t.Error("GetClauseByID should return nil for non-existent ID")
	}
}

func TestLoadFromBytes_FilterByCategory(t *testing.T) {
	json := []byte(`{
		"version": "1.0",
		"name": "分类测试",
		"chapters": [],
		"clauses": [
			{"id": "A1", "name": "质量A", "category": "医疗质量", "chapter": "ch1", "is_core": false, "history_rate": 0.8},
			{"id": "B1", "name": "安全B", "category": "患者安全", "chapter": "ch1", "is_core": true, "history_rate": 0.6},
			{"id": "A2", "name": "质量C", "category": "医疗质量", "chapter": "ch2", "is_core": true, "history_rate": 0.7}
		]
	}`)

	db, err := LoadFromBytes(json)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	qualityClauses := db.GetClausesByCategory("医疗质量")
	if len(qualityClauses) != 2 {
		t.Errorf("expected 2 medical quality clauses, got %d", len(qualityClauses))
	}

	safetyClauses := db.GetClausesByCategory("患者安全")
	if len(safetyClauses) != 1 {
		t.Errorf("expected 1 patient safety clause, got %d", len(safetyClauses))
	}

	coreClauses := db.GetCoreClauses()
	if len(coreClauses) != 2 {
		t.Errorf("expected 2 core clauses, got %d", len(coreClauses))
	}

	nonexistentClauses := db.GetClausesByCategory("不存在分类")
	if len(nonexistentClauses) != 0 {
		t.Errorf("expected 0 clauses for nonexistent category, got %d", len(nonexistentClauses))
	}
}
