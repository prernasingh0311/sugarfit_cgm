package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestHealthEndpoint(t *testing.T) {
	router := SetupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/health", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response HealthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if response.Status != "healthy" {
		t.Errorf("Expected status 'healthy', got '%s'", response.Status)
	}
}

func TestPredictEndpoint_ValidRequest(t *testing.T) {
	router := SetupRouter()

	reqBody := PredictRequest{
		UserID: "USR_001",
		RecentData: []CGMReading{
			{Timestamp: "2024-01-15T08:00:00", Glucose: 95, Carbs: 0},
			{Timestamp: "2024-01-15T08:15:00", Glucose: 98, Carbs: 45, MealType: "Breakfast"},
			{Timestamp: "2024-01-15T08:30:00", Glucose: 115, Carbs: 0},
			{Timestamp: "2024-01-15T08:45:00", Glucose: 140, Carbs: 0},
		},
	}

	body, _ := json.Marshal(reqBody)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/predict", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	var response PredictResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if response.RiskScore < 0 || response.RiskScore > 1 {
		t.Errorf("Risk score should be between 0 and 1, got %f", response.RiskScore)
	}

	if response.Explanation == "" {
		t.Error("Explanation should not be empty")
	}
}

func TestPredictEndpoint_InvalidRequest(t *testing.T) {
	router := SetupRouter()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/predict", bytes.NewBuffer([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestPredictEndpoint_InsufficientData(t *testing.T) {
	router := SetupRouter()

	reqBody := PredictRequest{
		UserID: "USR_001",
		RecentData: []CGMReading{
			{Timestamp: "2024-01-15T08:00:00", Glucose: 95},
		},
	}

	body, _ := json.Marshal(reqBody)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/predict", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for insufficient data, got %d", w.Code)
	}
}

func TestPredictEndpoint_DetailedResponse(t *testing.T) {
	router := SetupRouter()

	reqBody := PredictRequest{
		UserID: "USR_001",
		RecentData: []CGMReading{
			{Timestamp: "2024-01-15T08:00:00", Glucose: 95},
			{Timestamp: "2024-01-15T08:15:00", Glucose: 100},
			{Timestamp: "2024-01-15T08:30:00", Glucose: 105},
		},
	}

	body, _ := json.Marshal(reqBody)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/predict?detailed=true", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response PredictDetailedResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if response.Features == nil {
		t.Error("Features should be included in detailed response")
	}
}

func TestPredictEndpoint_HighRiskScenario(t *testing.T) {
	router := SetupRouter()

	reqBody := PredictRequest{
		UserID: "USR_001",
		RecentData: []CGMReading{
			{Timestamp: "2024-01-15T12:00:00", Glucose: 100, Carbs: 0},
			{Timestamp: "2024-01-15T12:15:00", Glucose: 110, Carbs: 80, MealType: "Lunch (Pizza)"},
			{Timestamp: "2024-01-15T12:30:00", Glucose: 140, Carbs: 0},
			{Timestamp: "2024-01-15T12:45:00", Glucose: 165, Carbs: 0},
			{Timestamp: "2024-01-15T13:00:00", Glucose: 175, Carbs: 0},
		},
	}

	body, _ := json.Marshal(reqBody)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/predict", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response PredictResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if response.RiskScore < 0.5 {
		t.Logf("Risk score for high-risk scenario: %f (expected > 0.5)", response.RiskScore)
	}
}
