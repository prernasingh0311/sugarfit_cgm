package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sugarfit/cgm/pkg/data"
	"github.com/sugarfit/cgm/pkg/predictor"
)

type Handler struct {
	predictor *predictor.SpikePredictor
	generator *data.SyntheticGenerator
	version   string
}

func NewHandler() *Handler {
	return &Handler{
		predictor: predictor.NewSpikePredictor(),
		generator: data.NewSyntheticGenerator(time.Now().UnixNano()),
		version:   "1.0.0",
	}
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{
		Status:    "healthy",
		Version:   h.version,
		Timestamp: time.Now().UTC(),
	})
}

func (h *Handler) Predict(c *gin.Context) {
	var req PredictRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid request body",
			Code:    "INVALID_REQUEST",
			Details: err.Error(),
		})
		return
	}

	if len(req.RecentData) < 2 {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Insufficient data",
			Code:    "INSUFFICIENT_DATA",
			Details: "At least 2 CGM readings are required for prediction. For best results, provide 30-120 minutes of data.",
		})
		return
	}

	readings, err := h.convertReadings(req.RecentData)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "Invalid data format",
			Code:    "INVALID_DATA",
			Details: err.Error(),
		})
		return
	}

	prediction := h.predictor.Predict(readings)

	trend := "stable"
	if prediction.Features.IsRising {
		trend = "rising"
	} else if prediction.Features.IsFalling {
		trend = "falling"
	}

	detailed := c.Query("detailed") == "true"

	if detailed {
		c.JSON(http.StatusOK, PredictDetailedResponse{
			WillSpike:   prediction.WillSpike,
			RiskScore:   prediction.RiskScore,
			Explanation: prediction.Explanation,
			Features: &FeatureSummary{
				CurrentGlucose:    prediction.Features.CurrentGlucose,
				GlucoseTrend:      trend,
				VelocityPerMin:    prediction.Features.GlucoseVelocity15m,
				TimeSinceLastMeal: prediction.Features.TimeSinceLastMeal,
				LastMealCarbs:     prediction.Features.LastMealCarbs,
				TotalRecentCarbs:  prediction.Features.TotalCarbs120m,
			},
		})
	} else {
		c.JSON(http.StatusOK, PredictResponse{
			WillSpike:   prediction.WillSpike,
			RiskScore:   prediction.RiskScore,
			Explanation: prediction.Explanation,
		})
	}
}

func (h *Handler) Train(c *gin.Context) {
	var req TrainRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req = TrainRequest{
			NumUsers:    10,
			DaysPerUser: 7,
		}
	}

	if req.NumUsers < 1 {
		req.NumUsers = 10
	}
	if req.DaysPerUser < 1 {
		req.DaysPerUser = 7
	}

	startDate := time.Now().AddDate(0, 0, -30)
	if req.StartDate != "" {
		if parsed, err := time.Parse("2006-01-02", req.StartDate); err == nil {
			startDate = parsed
		}
	}

	var allUserData []data.UserData
	for i := 0; i < req.NumUsers; i++ {
		userID := generateUserID(i + 1)
		userData := h.generator.GenerateUserData(userID, req.DaysPerUser, startDate)
		allUserData = append(allUserData, userData)
	}

	metrics := h.predictor.EvaluateModel(allUserData, 0.8)

	c.JSON(http.StatusOK, TrainResponse{
		Success: true,
		Message: "Model trained successfully with synthetic data",
		Metrics: &MetricsSummary{
			Accuracy:  metrics.Accuracy,
			Precision: metrics.Precision,
			Recall:    metrics.Recall,
			F1Score:   metrics.F1Score,
			TrainSize: metrics.TrainSize,
			TestSize:  metrics.TestSize,
		},
	})
}

func (h *Handler) GenerateSyntheticData(c *gin.Context) {
	var req SyntheticDataRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req = SyntheticDataRequest{
			NumUsers:    1,
			DaysPerUser: 3,
			Seed:        time.Now().UnixNano(),
		}
	}

	if req.NumUsers < 1 {
		req.NumUsers = 1
	}
	if req.DaysPerUser < 1 {
		req.DaysPerUser = 3
	}

	startDate := time.Now().AddDate(0, 0, -req.DaysPerUser)
	if req.StartDate != "" {
		if parsed, err := time.Parse("2006-01-02", req.StartDate); err == nil {
			startDate = parsed
		}
	}

	gen := data.NewSyntheticGenerator(req.Seed)

	totalReadings := 0
	var allUsers []data.UserData

	for i := 0; i < req.NumUsers; i++ {
		userID := generateUserID(i + 1)
		userData := gen.GenerateUserData(userID, req.DaysPerUser, startDate)
		allUsers = append(allUsers, userData)
		totalReadings += len(userData.Readings)
	}

	c.JSON(http.StatusOK, gin.H{
		"users_generated": req.NumUsers,
		"total_readings":  totalReadings,
		"data":            allUsers,
	})
}

func (h *Handler) convertReadings(apiReadings []CGMReading) ([]data.CGMReading, error) {
	readings := make([]data.CGMReading, len(apiReadings))

	for i, ar := range apiReadings {
		ts, err := parseTimestamp(ar.Timestamp)
		if err != nil {
			return nil, err
		}

		readings[i] = data.CGMReading{
			Timestamp: ts,
			Glucose:   ar.Glucose,
			Carbs:     ar.Carbs,
			MealType:  ar.MealType,
		}
	}

	return readings, nil
}

func parseTimestamp(ts string) (time.Time, error) {
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04",
		"2006-01-02 15:04",
	}

	for _, format := range formats {
		if parsed, err := time.Parse(format, ts); err == nil {
			return parsed, nil
		}
	}

	return time.Time{}, &TimeParseError{Input: ts}
}

type TimeParseError struct {
	Input string
}

func (e *TimeParseError) Error() string {
	return "unable to parse timestamp: " + e.Input + ". Expected format: YYYY-MM-DDTHH:MM:SS or YYYY-MM-DD HH:MM:SS"
}

func generateUserID(n int) string {
	return "USR_" + padLeft(n, 3)
}

func padLeft(n, width int) string {
	s := ""
	for i := 0; i < width; i++ {
		s += "0"
	}
	ns := s + itoa(n)
	return ns[len(ns)-width:]
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
