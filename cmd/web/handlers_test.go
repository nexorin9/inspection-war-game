package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"inspection-war-game/internal/models"
	"inspection-war-game/internal/server"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// setupTestRouter creates a router with app state initialized for testing
func setupTestRouter() *gin.Engine {
	// Initialize app state before setting up router
	server.InitAppStateForTesting()
	r := server.SetupRouter()
	return r
}

// req returns a new HTTP request
func req(method, path string, body interface{}) *http.Request {
	var req *http.Request
	if body != nil {
		jsonBody, _ := json.Marshal(body)
		req, _ = http.NewRequest(method, path, bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req, _ = http.NewRequest(method, path, nil)
	}
	return req
}

// TestGETHealth tests GET /api/health endpoint
func TestGETHealth(t *testing.T) {
	router := setupTestRouter()

	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "health check returns 200",
			path:       "/api/health",
			wantStatus: http.StatusOK,
			wantBody:   `"status":"ok"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req("GET", tt.path, nil))

			if w.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, w.Code)
			}

			if tt.wantBody != "" && !bytes.Contains(w.Body.Bytes(), []byte(tt.wantBody)) {
				t.Errorf("expected body to contain %q, got %q", tt.wantBody, w.Body.String())
			}
		})
	}
}

// TestGETClauses tests GET /api/clauses endpoint
func TestGETClauses(t *testing.T) {
	router := setupTestRouter()

	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantTotal  int
	}{
		{
			name:       "get all clauses returns 200",
			path:       "/api/clauses",
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req("GET", tt.path, nil))

			if w.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, w.Code)
			}

			// Parse response to check structure
			var resp map[string]interface{}
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("failed to parse JSON response: %v", err)
			}

			// Check that response has "clauses" and "total" fields
			if _, ok := resp["clauses"]; !ok {
				t.Error("expected response to have 'clauses' field")
			}
			if _, ok := resp["total"]; !ok {
				t.Error("expected response to have 'total' field")
			}

			// Verify total is positive
			total, ok := resp["total"].(float64)
			if !ok || total <= 0 {
				t.Errorf("expected 'total' to be positive number, got %v", resp["total"])
			}

			// Verify clauses is an array
			clauses, ok := resp["clauses"].([]interface{})
			if !ok {
				t.Error("expected 'clauses' to be an array")
			}

			// Verify total matches clauses length
			if int(total) != len(clauses) {
				t.Errorf("expected total %d to match clauses length %d", int(total), len(clauses))
			}
		})
	}
}

// TestPOSTSimulate tests POST /api/simulate endpoint
func TestPOSTSimulate(t *testing.T) {
	router := setupTestRouter()

	tests := []struct {
		name       string
		body       interface{}
		wantStatus int
	}{
		{
			name: "simulate with default config",
			body: models.WarGameConfig{
				Type:     models.InspectionTypeLevelReview,
				Duration: 60,
				Seed:     42,
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "simulate with spot check type",
			body: models.WarGameConfig{
				Type:     models.InspectionTypeSpotCheck,
				Duration: 90,
				Seed:     123,
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "simulate with minimal config (uses defaults)",
			body:       models.WarGameConfig{},
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req("POST", "/api/simulate", tt.body))

			if w.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d. body: %s", tt.wantStatus, w.Code, w.Body.String())
			}

			// Parse response to check structure
			var resp map[string]interface{}
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("failed to parse JSON response: %v", err)
			}

			// Check that response has expected fields
			if _, ok := resp["scenarios"]; !ok {
				t.Error("expected response to have 'scenarios' field")
			}
			if _, ok := resp["results"]; !ok {
				t.Error("expected response to have 'results' field")
			}
			if _, ok := resp["config"]; !ok {
				t.Error("expected response to have 'config' field")
			}
		})
	}
}

// TestPOSTSimulateInvalid tests POST /api/simulate with invalid input
func TestPOSTSimulateInvalid(t *testing.T) {
	router := setupTestRouter()

	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "invalid JSON",
			body:       "{invalid json}",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty body",
			body:       "",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req, _ := http.NewRequest("POST", "/api/simulate", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, w.Code)
			}
		})
	}
}

// TestGETReport tests GET /api/report/:id endpoint
func TestGETReport(t *testing.T) {
	router := setupTestRouter()

	tests := []struct {
		name       string
		scenarioID string
		wantStatus int
	}{
		{
			name:       "get valid report",
			scenarioID: "test-scenario-123",
			wantStatus: http.StatusOK,
		},
		{
			name:       "get report with numeric id",
			scenarioID: "456",
			wantStatus: http.StatusOK,
		},
		{
			name:       "get report with empty id",
			scenarioID: "",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := "/api/report/" + tt.scenarioID
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req("GET", path, nil))

			if w.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d. body: %s", tt.wantStatus, w.Code, w.Body.String())
			}
		})
	}
}

// TestGETReportInvalid tests GET /api/report/:id with invalid scenario IDs
func TestGETReportInvalid(t *testing.T) {
	router := setupTestRouter()

	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{
			name:       "invalid scenario id format",
			path:       "/api/report/invalid-id-!@#$",
			wantStatus: http.StatusOK, // The handler doesn't validate ID format, just returns a generated report
		},
		{
			name:       "missing id",
			path:       "/api/report/",
			wantStatus: http.StatusNotFound, // Gin returns 404 for missing path parameter
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req("GET", tt.path, nil))

			if w.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, w.Code)
			}
		})
	}
}

// TestGETReportExportHTML tests GET /api/report/:id/export/html endpoint
func TestGETReportExportHTML(t *testing.T) {
	router := setupTestRouter()

	tests := []struct {
		name         string
		scenarioID   string
		wantStatus   int
		wantContType string
	}{
		{
			name:         "export HTML report",
			scenarioID:   "test-export-123",
			wantStatus:   http.StatusOK,
			wantContType: "text/html",
		},
		{
			name:         "export HTML with numeric id",
			scenarioID:   "999",
			wantStatus:   http.StatusOK,
			wantContType: "text/html",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := "/api/report/" + tt.scenarioID + "/export/html"
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req("GET", path, nil))

			if w.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d. body: %s", tt.wantStatus, w.Code, w.Body.String())
			}

			// Check Content-Type header
			contentType := w.Header().Get("Content-Type")
			if !bytes.Contains([]byte(contentType), []byte(tt.wantContType)) {
				t.Errorf("expected Content-Type to contain %q, got %q", tt.wantContType, contentType)
			}

			// Check that response body is not empty
			if len(w.Body.Bytes()) == 0 {
				t.Error("expected non-empty response body")
			}

			// Check that response contains HTML structure
			body := w.Body.String()
			if !bytes.Contains([]byte(body), []byte("<html")) && !bytes.Contains([]byte(body), []byte("<!DOCTYPE")) {
				t.Error("expected response body to contain HTML structure")
			}
		})
	}
}

// TestGETReportExportHTMLInvalid tests GET /api/report/:id/export/html with invalid inputs
func TestGETReportExportHTMLInvalid(t *testing.T) {
	router := setupTestRouter()

	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{
			name:       "missing id",
			path:       "/api/report//export/html",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req("GET", tt.path, nil))

			if w.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, w.Code)
			}
		})
	}
}

// TestJSONContentType tests that all API endpoints return proper JSON content type
func TestJSONContentType(t *testing.T) {
	router := setupTestRouter()

	// Test non-HTML endpoints return JSON
	tests := []struct {
		name   string
		method string
		path   string
		body   interface{}
	}{
		{"GET /api/health", "GET", "/api/health", nil},
		{"GET /api/clauses", "GET", "/api/clauses", nil},
		{"POST /api/simulate", "POST", "/api/simulate", models.WarGameConfig{Type: models.InspectionTypeLevelReview, Duration: 60}},
		{"GET /api/report/test123", "GET", "/api/report/test123", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req(tt.method, tt.path, tt.body))

			contentType := w.Header().Get("Content-Type")
			if !bytes.Contains([]byte(contentType), []byte("application/json")) {
				t.Errorf("expected Content-Type to contain 'application/json', got %q", contentType)
			}
		})
	}
}

// TestSimulateConfigDefaults tests that simulate endpoint applies defaults correctly
func TestSimulateConfigDefaults(t *testing.T) {
	router := setupTestRouter()

	// Send empty config - should apply defaults
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req("POST", "/api/simulate", models.WarGameConfig{}))

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d. body: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse JSON response: %v", err)
	}

	// Check config was returned with defaults applied
	config, ok := resp["config"].(map[string]interface{})
	if !ok {
		t.Fatal("expected 'config' to be a map")
	}

	// Check duration default (120)
	if dur, ok := config["duration"].(float64); !ok || dur != 120 {
		t.Errorf("expected duration to be 120 (default), got %v", config["duration"])
	}

	// Check type default (等级评审)
	if typ, ok := config["type"].(string); !ok || typ != "等级评审" {
		t.Errorf("expected type to be '等级评审' (default), got %v", config["type"])
	}
}
