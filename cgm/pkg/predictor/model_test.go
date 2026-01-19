package predictor

import (
	"testing"
	"time"

	"github.com/sugarfit/cgm/pkg/data"
)

func TestNewSpikePredictor(t *testing.T) {
	pred := NewSpikePredictor()
	if pred == nil {
		t.Error("NewSpikePredictor should return non-nil predictor")
	}

	if pred.model == nil {
		t.Error("Predictor should have initialized model")
	}
}

func TestLogisticRegression_Sigmoid(t *testing.T) {
	tests := []struct {
		input     float64
		expected  float64
		tolerance float64
	}{
		{0, 0.5, 0.001},
		{10, 0.99995, 0.001},
		{-10, 0.00005, 0.001},
	}

	for _, test := range tests {
		result := sigmoid(test.input)
		if diff := result - test.expected; diff < -test.tolerance || diff > test.tolerance {
			t.Errorf("sigmoid(%f) = %f, expected %f", test.input, result, test.expected)
		}
	}
}

func TestPredict_BasicFunctionality(t *testing.T) {
	pred := NewSpikePredictor()

	baseTime := time.Date(2024, 1, 15, 8, 0, 0, 0, time.UTC)
	readings := []data.CGMReading{
		{Timestamp: baseTime, Glucose: 95, Carbs: 0},
		{Timestamp: baseTime.Add(15 * time.Minute), Glucose: 100, Carbs: 0},
		{Timestamp: baseTime.Add(30 * time.Minute), Glucose: 105, Carbs: 0},
		{Timestamp: baseTime.Add(45 * time.Minute), Glucose: 110, Carbs: 0},
	}

	prediction := pred.Predict(readings)

	if prediction.RiskScore < 0 || prediction.RiskScore > 1 {
		t.Errorf("Risk score should be between 0 and 1, got %f", prediction.RiskScore)
	}

	if prediction.Explanation == "" {
		t.Error("Prediction should include explanation")
	}
}

func TestPredict_HighRiskScenario(t *testing.T) {
	pred := NewSpikePredictor()

	baseTime := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	readings := []data.CGMReading{
		{Timestamp: baseTime, Glucose: 100, Carbs: 0},
		{Timestamp: baseTime.Add(15 * time.Minute), Glucose: 120, Carbs: 70, MealType: "Lunch"},
		{Timestamp: baseTime.Add(30 * time.Minute), Glucose: 150, Carbs: 0},
		{Timestamp: baseTime.Add(45 * time.Minute), Glucose: 170, Carbs: 0},
	}

	prediction := pred.Predict(readings)

	t.Logf("High risk scenario - Risk score: %.2f, WillSpike: %v", prediction.RiskScore, prediction.WillSpike)
}

func TestPredict_LowRiskScenario(t *testing.T) {
	pred := NewSpikePredictor()

	baseTime := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	readings := []data.CGMReading{
		{Timestamp: baseTime, Glucose: 95, Carbs: 0},
		{Timestamp: baseTime.Add(15 * time.Minute), Glucose: 94, Carbs: 0},
		{Timestamp: baseTime.Add(30 * time.Minute), Glucose: 96, Carbs: 0},
		{Timestamp: baseTime.Add(45 * time.Minute), Glucose: 95, Carbs: 0},
		{Timestamp: baseTime.Add(60 * time.Minute), Glucose: 97, Carbs: 0},
	}

	prediction := pred.Predict(readings)

	t.Logf("Low risk scenario - Risk score: %.2f, WillSpike: %v", prediction.RiskScore, prediction.WillSpike)
}

func TestTrainOnSyntheticData(t *testing.T) {
	pred := NewSpikePredictor()
	gen := data.NewSyntheticGenerator(42)

	startDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	var allData []data.UserData

	for i := 0; i < 3; i++ {
		userData := gen.GenerateUserData("USR_001", 3, startDate)
		allData = append(allData, userData)
	}

	pred.TrainOnSyntheticData(allData)

	if !pred.model.IsTrained {
		t.Error("Model should be marked as trained after training")
	}
}

func TestEvaluateModel(t *testing.T) {
	pred := NewSpikePredictor()
	gen := data.NewSyntheticGenerator(42)

	startDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	var allData []data.UserData

	for i := 0; i < 5; i++ {
		userData := gen.GenerateUserData("USR_001", 5, startDate)
		allData = append(allData, userData)
	}

	metrics := pred.EvaluateModel(allData, 0.8)

	t.Logf("Model Metrics:")
	t.Logf("  Accuracy:  %.2f", metrics.Accuracy)
	t.Logf("  Precision: %.2f", metrics.Precision)
	t.Logf("  Recall:    %.2f", metrics.Recall)
	t.Logf("  F1 Score:  %.2f", metrics.F1Score)

	if metrics.Accuracy < 0 || metrics.Accuracy > 1 {
		t.Error("Accuracy should be between 0 and 1")
	}
}
