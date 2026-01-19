package features

import (
	"testing"
	"time"

	"github.com/sugarfit/cgm/pkg/data"
)

func TestFeatureExtractor_BasicExtraction(t *testing.T) {
	fe := NewFeatureExtractor()

	baseTime := time.Date(2024, 1, 15, 8, 0, 0, 0, time.UTC)
	readings := []data.CGMReading{
		{Timestamp: baseTime, Glucose: 95, Carbs: 0},
		{Timestamp: baseTime.Add(15 * time.Minute), Glucose: 110, Carbs: 0},
		{Timestamp: baseTime.Add(30 * time.Minute), Glucose: 125, Carbs: 0},
		{Timestamp: baseTime.Add(45 * time.Minute), Glucose: 140, Carbs: 0},
	}

	features := fe.Extract(readings)

	if features.CurrentGlucose != 140 {
		t.Errorf("Expected current glucose 140, got %f", features.CurrentGlucose)
	}

	if features.GlucoseVelocity15m <= 0 {
		t.Errorf("Expected positive velocity for rising glucose, got %f", features.GlucoseVelocity15m)
	}

	if !features.IsRising {
		t.Errorf("Expected IsRising to be true for rising glucose (velocity: %f)", features.GlucoseVelocity15m)
	}
}

func TestFeatureExtractor_MealFeatures(t *testing.T) {
	fe := NewFeatureExtractor()

	baseTime := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	readings := []data.CGMReading{
		{Timestamp: baseTime, Glucose: 100, Carbs: 0},
		{Timestamp: baseTime.Add(15 * time.Minute), Glucose: 105, Carbs: 50, MealType: "Lunch"},
		{Timestamp: baseTime.Add(30 * time.Minute), Glucose: 120, Carbs: 0},
		{Timestamp: baseTime.Add(45 * time.Minute), Glucose: 135, Carbs: 0},
	}

	features := fe.Extract(readings)

	if features.LastMealCarbs != 50 {
		t.Errorf("Expected last meal carbs 50, got %f", features.LastMealCarbs)
	}

	if features.TimeSinceLastMeal != 30 {
		t.Errorf("Expected time since last meal 30, got %f", features.TimeSinceLastMeal)
	}

	if features.TotalCarbs60m != 50 {
		t.Errorf("Expected total carbs 60m to be 50, got %f", features.TotalCarbs60m)
	}
}

func TestFeatureExtractor_EmptyReadings(t *testing.T) {
	fe := NewFeatureExtractor()
	features := fe.Extract([]data.CGMReading{})

	if features.CurrentGlucose != 0 {
		t.Error("Empty readings should return zero features")
	}
}

func TestFeatureExtractor_VelocityCalculation(t *testing.T) {
	fe := NewFeatureExtractor()

	baseTime := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)

	readings := []data.CGMReading{
		{Timestamp: baseTime, Glucose: 100},
		{Timestamp: baseTime.Add(15 * time.Minute), Glucose: 115},
		{Timestamp: baseTime.Add(30 * time.Minute), Glucose: 130},
	}

	features := fe.Extract(readings)

	expectedVelocity := 1.0
	tolerance := 0.1

	if diff := features.GlucoseVelocity15m - expectedVelocity; diff < -tolerance || diff > tolerance {
		t.Errorf("Expected velocity ~1.0, got %f", features.GlucoseVelocity15m)
	}
}

func TestFeatureExtractor_FallingGlucose(t *testing.T) {
	fe := NewFeatureExtractor()

	baseTime := time.Date(2024, 1, 15, 14, 0, 0, 0, time.UTC)
	readings := []data.CGMReading{
		{Timestamp: baseTime, Glucose: 150},
		{Timestamp: baseTime.Add(15 * time.Minute), Glucose: 140},
		{Timestamp: baseTime.Add(30 * time.Minute), Glucose: 130},
		{Timestamp: baseTime.Add(45 * time.Minute), Glucose: 120},
	}

	features := fe.Extract(readings)

	if features.GlucoseVelocity15m >= 0 {
		t.Errorf("Expected negative velocity for falling glucose, got %f", features.GlucoseVelocity15m)
	}

	if !features.IsFalling {
		t.Error("Expected IsFalling to be true for falling glucose")
	}
}

func TestFeaturesToVector(t *testing.T) {
	features := Features{
		CurrentGlucose:      120,
		TimeOfDay:           12.5,
		GlucoseVelocity15m:  0.5,
		GlucoseVelocity30m:  0.4,
		GlucoseVelocity60m:  0.3,
		GlucoseMean30m:      115,
		GlucoseMean60m:      110,
		GlucoseStd30m:       5,
		GlucoseMax60m:       125,
		GlucoseMin60m:       100,
		GlucoseRange60m:     25,
		TimeSinceLastMeal:   45,
		LastMealCarbs:       50,
		TotalCarbs60m:       50,
		TotalCarbs120m:      80,
		CarbsWeightedRecent: 40,
		IsRising:            true,
		IsFalling:           false,
		IsStable:            false,
		AccelerationRate:    0.1,
		DistanceToSpike:     60,
		AboveNormal:         false,
	}

	vector := features.ToVector()

	if len(vector) != len(FeatureNames()) {
		t.Errorf("Vector length %d doesn't match feature names length %d", len(vector), len(FeatureNames()))
	}

	if vector[0] != 120 {
		t.Errorf("First element should be current glucose (120), got %f", vector[0])
	}
}

func TestFeatureNames(t *testing.T) {
	names := FeatureNames()

	if len(names) == 0 {
		t.Error("FeatureNames should return non-empty slice")
	}

	expectedNames := []string{"current_glucose", "glucose_velocity_15m", "last_meal_carbs"}
	for _, expected := range expectedNames {
		found := false
		for _, name := range names {
			if name == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected feature name '%s' not found", expected)
		}
	}
}
