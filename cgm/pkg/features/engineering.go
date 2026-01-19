package features

import (
	"math"
	"sort"
	"time"

	"github.com/sugarfit/cgm/pkg/config"
	"github.com/sugarfit/cgm/pkg/data"
)

type Features struct {
	CurrentGlucose float64 `json:"current_glucose"`
	TimeOfDay      float64 `json:"time_of_day"`

	GlucoseVelocity15m float64 `json:"glucose_velocity_15m"`
	GlucoseVelocity30m float64 `json:"glucose_velocity_30m"`
	GlucoseVelocity60m float64 `json:"glucose_velocity_60m"`

	GlucoseMean30m  float64 `json:"glucose_mean_30m"`
	GlucoseMean60m  float64 `json:"glucose_mean_60m"`
	GlucoseStd30m   float64 `json:"glucose_std_30m"`
	GlucoseMax60m   float64 `json:"glucose_max_60m"`
	GlucoseMin60m   float64 `json:"glucose_min_60m"`
	GlucoseRange60m float64 `json:"glucose_range_60m"`

	TimeSinceLastMeal   float64 `json:"time_since_last_meal"`
	LastMealCarbs       float64 `json:"last_meal_carbs"`
	TotalCarbs60m       float64 `json:"total_carbs_60m"`
	TotalCarbs120m      float64 `json:"total_carbs_120m"`
	CarbsWeightedRecent float64 `json:"carbs_weighted_recent"`

	IsRising         bool    `json:"is_rising"`
	IsFalling        bool    `json:"is_falling"`
	IsStable         bool    `json:"is_stable"`
	AccelerationRate float64 `json:"acceleration_rate"`

	DistanceToSpike float64 `json:"distance_to_spike"`
	AboveNormal     bool    `json:"above_normal"`
}

type FeatureExtractor struct{}

func NewFeatureExtractor() *FeatureExtractor {
	return &FeatureExtractor{}
}

func (fe *FeatureExtractor) Extract(readings []data.CGMReading) Features {
	if len(readings) == 0 {
		return Features{}
	}

	sortedReadings := make([]data.CGMReading, len(readings))
	copy(sortedReadings, readings)
	sort.Slice(sortedReadings, func(i, j int) bool {
		return sortedReadings[i].Timestamp.Before(sortedReadings[j].Timestamp)
	})

	current := sortedReadings[len(sortedReadings)-1]
	currentTime := current.Timestamp

	features := Features{
		CurrentGlucose:  current.Glucose,
		TimeOfDay:       float64(currentTime.Hour()) + float64(currentTime.Minute())/60.0,
		DistanceToSpike: config.SpikeThreshold - current.Glucose,
		AboveNormal:     current.Glucose > config.NormalRangeHigh,
	}

	features.GlucoseVelocity15m = fe.calculateVelocity(sortedReadings, currentTime, 15)
	features.GlucoseVelocity30m = fe.calculateVelocity(sortedReadings, currentTime, 30)
	features.GlucoseVelocity60m = fe.calculateVelocity(sortedReadings, currentTime, 60)

	features.AccelerationRate = features.GlucoseVelocity15m - features.GlucoseVelocity30m

	features.IsRising = features.GlucoseVelocity15m > 0.5
	features.IsFalling = features.GlucoseVelocity15m < -0.5
	features.IsStable = !features.IsRising && !features.IsFalling

	readings30m := fe.getReadingsInWindow(sortedReadings, currentTime, 30)
	readings60m := fe.getReadingsInWindow(sortedReadings, currentTime, 60)

	if len(readings30m) > 0 {
		features.GlucoseMean30m = fe.calculateMean(readings30m)
		features.GlucoseStd30m = fe.calculateStd(readings30m)
	}

	if len(readings60m) > 0 {
		features.GlucoseMean60m = fe.calculateMean(readings60m)
		features.GlucoseMax60m = fe.calculateMax(readings60m)
		features.GlucoseMin60m = fe.calculateMin(readings60m)
		features.GlucoseRange60m = features.GlucoseMax60m - features.GlucoseMin60m
	}

	fe.extractMealFeatures(&features, sortedReadings, currentTime)

	return features
}

func (fe *FeatureExtractor) calculateVelocity(readings []data.CGMReading, currentTime time.Time, windowMinutes int) float64 {
	windowReadings := fe.getReadingsInWindow(readings, currentTime, windowMinutes)
	if len(windowReadings) < 2 {
		return 0
	}

	first := windowReadings[0]
	last := windowReadings[len(windowReadings)-1]

	timeDiff := last.Timestamp.Sub(first.Timestamp).Minutes()
	if timeDiff <= 0 {
		return 0
	}

	return (last.Glucose - first.Glucose) / timeDiff
}

func (fe *FeatureExtractor) getReadingsInWindow(readings []data.CGMReading, currentTime time.Time, windowMinutes int) []data.CGMReading {
	windowStart := currentTime.Add(-time.Duration(windowMinutes) * time.Minute)
	var result []data.CGMReading

	for _, r := range readings {
		if !r.Timestamp.Before(windowStart) && !r.Timestamp.After(currentTime) {
			result = append(result, r)
		}
	}

	return result
}

func (fe *FeatureExtractor) calculateMean(readings []data.CGMReading) float64 {
	if len(readings) == 0 {
		return 0
	}

	sum := 0.0
	for _, r := range readings {
		sum += r.Glucose
	}
	return sum / float64(len(readings))
}

func (fe *FeatureExtractor) calculateStd(readings []data.CGMReading) float64 {
	if len(readings) < 2 {
		return 0
	}

	mean := fe.calculateMean(readings)
	sumSquares := 0.0
	for _, r := range readings {
		diff := r.Glucose - mean
		sumSquares += diff * diff
	}
	return math.Sqrt(sumSquares / float64(len(readings)-1))
}

func (fe *FeatureExtractor) calculateMax(readings []data.CGMReading) float64 {
	if len(readings) == 0 {
		return 0
	}

	max := readings[0].Glucose
	for _, r := range readings[1:] {
		if r.Glucose > max {
			max = r.Glucose
		}
	}
	return max
}

func (fe *FeatureExtractor) calculateMin(readings []data.CGMReading) float64 {
	if len(readings) == 0 {
		return 0
	}

	min := readings[0].Glucose
	for _, r := range readings[1:] {
		if r.Glucose < min {
			min = r.Glucose
		}
	}
	return min
}

func (fe *FeatureExtractor) extractMealFeatures(features *Features, readings []data.CGMReading, currentTime time.Time) {
	var lastMealTime time.Time
	var lastMealCarbs float64
	totalCarbs60m := 0.0
	totalCarbs120m := 0.0
	carbsWeighted := 0.0

	for _, r := range readings {
		if r.Carbs > 0 && !r.Timestamp.After(currentTime) {
			timeSince := currentTime.Sub(r.Timestamp).Minutes()

			if lastMealTime.IsZero() || r.Timestamp.After(lastMealTime) {
				lastMealTime = r.Timestamp
				lastMealCarbs = r.Carbs
			}

			if timeSince <= 60 {
				totalCarbs60m += r.Carbs
			}
			if timeSince <= 120 {
				totalCarbs120m += r.Carbs
				weight := 1.0 - (timeSince / 120.0)
				carbsWeighted += r.Carbs * weight
			}
		}
	}

	if !lastMealTime.IsZero() {
		features.TimeSinceLastMeal = currentTime.Sub(lastMealTime).Minutes()
		features.LastMealCarbs = lastMealCarbs
	} else {
		features.TimeSinceLastMeal = 999
		features.LastMealCarbs = 0
	}

	features.TotalCarbs60m = totalCarbs60m
	features.TotalCarbs120m = totalCarbs120m
	features.CarbsWeightedRecent = carbsWeighted
}

func (f Features) ToVector() []float64 {
	return []float64{
		f.CurrentGlucose,
		f.TimeOfDay,
		f.GlucoseVelocity15m,
		f.GlucoseVelocity30m,
		f.GlucoseVelocity60m,
		f.GlucoseMean30m,
		f.GlucoseMean60m,
		f.GlucoseStd30m,
		f.GlucoseMax60m,
		f.GlucoseMin60m,
		f.GlucoseRange60m,
		f.TimeSinceLastMeal,
		f.LastMealCarbs,
		f.TotalCarbs60m,
		f.TotalCarbs120m,
		f.CarbsWeightedRecent,
		boolToFloat(f.IsRising),
		boolToFloat(f.IsFalling),
		boolToFloat(f.IsStable),
		f.AccelerationRate,
		f.DistanceToSpike,
		boolToFloat(f.AboveNormal),
	}
}

func FeatureNames() []string {
	return []string{
		"current_glucose",
		"time_of_day",
		"glucose_velocity_15m",
		"glucose_velocity_30m",
		"glucose_velocity_60m",
		"glucose_mean_30m",
		"glucose_mean_60m",
		"glucose_std_30m",
		"glucose_max_60m",
		"glucose_min_60m",
		"glucose_range_60m",
		"time_since_last_meal",
		"last_meal_carbs",
		"total_carbs_60m",
		"total_carbs_120m",
		"carbs_weighted_recent",
		"is_rising",
		"is_falling",
		"is_stable",
		"acceleration_rate",
		"distance_to_spike",
		"above_normal",
	}
}

func boolToFloat(b bool) float64 {
	if b {
		return 1.0
	}
	return 0.0
}
