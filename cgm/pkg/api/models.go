package api

import "time"

type PredictRequest struct {
	UserID     string       `json:"user_id" binding:"required"`
	RecentData []CGMReading `json:"recent_data" binding:"required,min=1"`
}

type CGMReading struct {
	Timestamp string  `json:"timestamp"`
	Glucose   float64 `json:"glucose"`
	Carbs     float64 `json:"carbs"`
	MealType  string  `json:"meal_type"`
}

type PredictResponse struct {
	WillSpike   bool    `json:"will_spike"`
	RiskScore   float64 `json:"risk_score"`
	Explanation string  `json:"explanation"`
}

type PredictDetailedResponse struct {
	WillSpike   bool            `json:"will_spike"`
	RiskScore   float64         `json:"risk_score"`
	Explanation string          `json:"explanation"`
	Features    *FeatureSummary `json:"features,omitempty"`
}

type FeatureSummary struct {
	CurrentGlucose    float64 `json:"current_glucose"`
	GlucoseTrend      string  `json:"glucose_trend"`
	VelocityPerMin    float64 `json:"velocity_per_min"`
	TimeSinceLastMeal float64 `json:"time_since_last_meal"`
	LastMealCarbs     float64 `json:"last_meal_carbs"`
	TotalRecentCarbs  float64 `json:"total_recent_carbs"`
}

type HealthResponse struct {
	Status    string    `json:"status"`
	Version   string    `json:"version"`
	Timestamp time.Time `json:"timestamp"`
}

type TrainRequest struct {
	NumUsers    int    `json:"num_users"`
	DaysPerUser int    `json:"days_per_user"`
	StartDate   string `json:"start_date"`
}

type TrainResponse struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Metrics *MetricsSummary `json:"metrics,omitempty"`
}

type MetricsSummary struct {
	Accuracy  float64 `json:"accuracy"`
	Precision float64 `json:"precision"`
	Recall    float64 `json:"recall"`
	F1Score   float64 `json:"f1_score"`
	TrainSize int     `json:"train_samples"`
	TestSize  int     `json:"test_samples"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	Details string `json:"details,omitempty"`
}

type SyntheticDataRequest struct {
	NumUsers    int    `json:"num_users"`
	DaysPerUser int    `json:"days_per_user"`
	StartDate   string `json:"start_date"`
	Seed        int64  `json:"seed"`
}

type SyntheticDataResponse struct {
	UsersGenerated int    `json:"users_generated"`
	TotalReadings  int    `json:"total_readings"`
	Message        string `json:"message"`
}
