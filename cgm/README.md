#  Sugarfit CGM Spike Predictor & Coaching Assistant

A Go-based MVP that predicts glucose spikes and provides clear, actionable explanations for diabetes management coaches and users.

##  Overview

This service analyzes Continuous Glucose Monitor (CGM) data to predict whether a user's glucose will exceed 180 mg/dL (spike threshold) within the next 2 hours. It provides:

- **Spike Probability**: A risk score (0-1) indicating likelihood of a spike
- **Detailed Explanations**: Human-readable narratives explaining contributing factors
- **Actionable Recommendations**: Coaching-style guidance based on the prediction

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│                         CGM Spike Predictor                             │
├─────────────────────────────────────────────────────────────────────────┤
│  ┌─────────────┐     ┌─────────────┐     ┌─────────────┐               │
│  │   API       │────▶│   Feature   │────▶│  Logistic   │               │
│  │   Layer     │     │   Engineer  │     │  Regression │               │
│  │  (Gin)      │     │             │     │   Model     │               │
│  └─────────────┘     └─────────────┘     └──────┬──────┘               │
│                                                  │                      │
│                                           ┌──────▼──────┐               │
│                                           │  Explainer  │               │
│                                           │  (Coaching  │               │
│                                           │   Narratives)│              │
│                                           └─────────────┘               │
└─────────────────────────────────────────────────────────────────────────┘
```

### Package Structure

```
cgm/
├── cmd/
│   └── server/
│       └── main.go           # Application entry point
├── pkg/
│   ├── api/
│   │   ├── handlers.go       # HTTP request handlers
│   │   ├── models.go         # Request/Response DTOs
│   │   └── routes.go         # Route configuration
│   ├── config/
│   │   └── config.go         # Configuration constants
│   ├── data/
│   │   ├── models.go         # Data structures
│   │   └── synthetic.go      # Synthetic data generator
│   ├── features/
│   │   └── engineering.go    # Feature extraction
│   └── predictor/
│       ├── model.go          # Logistic regression model
│       └── explainer.go      # Explanation generation
├── go.mod
├── Makefile
└── README.md
```

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or later
- Make (optional, for convenience commands)

### Installation

```bash
# Clone the repository
cd /path/to/sugarfit/cgm

# Install dependencies
go mod download
go mod tidy

# Build the application
go build -o bin/cgm-spike-predictor ./cmd/server

# Or use Make
make build
```

### Running the Server

```bash
# Direct run
go run ./cmd/server

# Or use the built binary
./bin/cgm-spike-predictor

# Or use Make
make run
```

The server starts on `http://localhost:8080` by default. Set the `PORT` environment variable to change this.

## 📡 API Endpoints

### Health Check

```bash
GET /api/v1/health
```

**Response:**
```json
{
  "status": "healthy",
  "version": "1.0.0",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

### Predict Spike (Main Endpoint)

```bash
POST /predict
# or
POST /api/v1/predict
```

**Request Body:**
```json
{
  "user_id": "USR_001",
  "recent_data": [
    {"timestamp": "2024-01-15T08:00:00", "glucose": 95, "carbs": 0},
    {"timestamp": "2024-01-15T08:15:00", "glucose": 98, "carbs": 45, "meal_type": "Breakfast (Oatmeal)"},
    {"timestamp": "2024-01-15T08:30:00", "glucose": 115, "carbs": 0},
    {"timestamp": "2024-01-15T08:45:00", "glucose": 140, "carbs": 0},
    {"timestamp": "2024-01-15T09:00:00", "glucose": 158, "carbs": 0}
  ]
}
```

**Response:**
```json
{
  "will_spike": true,
  "risk_score": 0.78,
  "explanation": "🔴 HIGH RISK (78%): There is a significant likelihood of a glucose spike above 180 mg/dL in the next 2 hours.\n\nKey factors contributing to this assessment:\n\n• Your glucose is rising at 1.2 mg/dL per minute, showing a moderate upward trend.\n\n• A meal with 45g of carbohydrates was consumed 15 minutes ago. Peak glucose impact is expected in the next 30-60 minutes.\n\n• Current glucose is only 22 mg/dL below the spike threshold of 180 mg/dL.\n\n💡 Recommendation: Consider a 10-15 minute walk to help manage the post-meal glucose rise. Stay hydrated and avoid additional carbohydrates for the next 1-2 hours."
}
```

**With Detailed Features:**
```bash
POST /predict?detailed=true
```

Adds feature breakdown to the response:
```json
{
  "will_spike": true,
  "risk_score": 0.78,
  "explanation": "...",
  "features": {
    "current_glucose": 158,
    "glucose_trend": "rising",
    "velocity_per_min": 1.2,
    "time_since_last_meal": 45,
    "last_meal_carbs": 45,
    "total_recent_carbs": 45
  }
}
```

### Train Model (Demo)

```bash
POST /api/v1/train
```

**Request Body (optional):**
```json
{
  "num_users": 10,
  "days_per_user": 7
}
```

**Response:**
```json
{
  "success": true,
  "message": "Model trained successfully with synthetic data",
  "metrics": {
    "accuracy": 0.82,
    "precision": 0.75,
    "recall": 0.68,
    "f1_score": 0.71,
    "train_samples": 5600,
    "test_samples": 1400
  }
}
```

### Generate Synthetic Data

```bash
POST /api/v1/generate
```

**Request Body:**
```json
{
  "num_users": 1,
  "days_per_user": 3,
  "seed": 42
}
```

## 🧪 Testing with cURL

### Basic Prediction (Low Risk)

```bash
curl -X POST http://localhost:8080/predict \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "USR_001",
    "recent_data": [
      {"timestamp": "2024-01-15T10:00:00", "glucose": 95},
      {"timestamp": "2024-01-15T10:15:00", "glucose": 97},
      {"timestamp": "2024-01-15T10:30:00", "glucose": 96},
      {"timestamp": "2024-01-15T10:45:00", "glucose": 98}
    ]
  }'
```

### Post-Meal Prediction (High Risk)

```bash
curl -X POST http://localhost:8080/predict \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "USR_001",
    "recent_data": [
      {"timestamp": "2024-01-15T12:00:00", "glucose": 105, "carbs": 0},
      {"timestamp": "2024-01-15T12:15:00", "glucose": 110, "carbs": 65, "meal_type": "Lunch (Pasta)"},
      {"timestamp": "2024-01-15T12:30:00", "glucose": 135, "carbs": 0},
      {"timestamp": "2024-01-15T12:45:00", "glucose": 155, "carbs": 0},
      {"timestamp": "2024-01-15T13:00:00", "glucose": 168, "carbs": 0}
    ]
  }'
```

### Use Make for Demo

```bash
make demo
```

##  Model Details

### Feature Engineering

The model extracts 22 features from CGM readings:

| Feature | Description |
|---------|-------------|
| `current_glucose` | Latest glucose reading (mg/dL) |
| `glucose_velocity_15m` | Rate of change over last 15 min (mg/dL/min) |
| `glucose_velocity_30m` | Rate of change over last 30 min |
| `glucose_velocity_60m` | Rate of change over last 60 min |
| `glucose_mean_30m` | Average glucose over last 30 min |
| `glucose_std_30m` | Glucose variability (std dev) |
| `glucose_range_60m` | Max - Min over last 60 min |
| `time_since_last_meal` | Minutes since last recorded meal |
| `last_meal_carbs` | Carbohydrates from most recent meal |
| `total_carbs_60m` | Total carbs consumed in last hour |
| `total_carbs_120m` | Total carbs consumed in last 2 hours |
| `carbs_weighted_recent` | Time-weighted carb score (recent = higher) |
| `is_rising` | Boolean: glucose trending up |
| `is_falling` | Boolean: glucose trending down |
| `acceleration_rate` | Change in velocity (second derivative) |
| `distance_to_spike` | mg/dL below spike threshold |
| `time_of_day` | Hour as decimal (for circadian patterns) |

### Logistic Regression Model

The model uses logistic regression with domain-informed weight initialization:

- **High positive weights**: glucose velocity, recent carbs, rising trends
- **Negative weights**: time since meal, distance to threshold
- **Training**: Gradient descent with learning rate 0.01, 100 epochs
- **Evaluation**: Time-aware train/test split (80/20) to prevent data leakage

### Synthetic Data Generation

The synthetic data generator creates realistic CGM patterns including:

- **Meal responses**: Gaussian-like glucose curves peaking 45-60 min post-meal
- **Dawn phenomenon**: Natural morning glucose rise (4-8 AM)
- **Carb sensitivity**: ~0.8-1.2 mg/dL rise per gram of carbs
- **Noise**: Random fluctuations (±3 mg/dL) for realism
- **Meal timing**: Breakfast (7-9 AM), Lunch (12-2 PM), Dinner (6-8 PM), optional snacks

##  Explanation System

The explainer generates coaching-style narratives by analyzing:

1. **Risk Level**: Categorizes into minimal/low/moderate/high/very high
2. **Contributing Factors**: Identifies and explains key risk drivers
3. **Recommendations**: Provides actionable guidance based on context

### Example Explanations

**High Risk Scenario:**
```
 HIGH RISK (78%): There is a significant likelihood of a glucose spike 
above 180 mg/dL in the next 2 hours.

Key factors contributing to this assessment:

• Your glucose is rising rapidly at 1.5 mg/dL per minute over the last 
  15 minutes, indicating a sharp upward trend.

• A meal with 60g of carbohydrates was consumed 20 minutes ago. Peak 
  glucose impact is expected in the next 30-60 minutes.

• Current glucose is only 25 mg/dL below the spike threshold of 180 mg/dL.

 Recommendation: Consider a 10-15 minute walk to help manage the 
post-meal glucose rise. Stay hydrated and avoid additional carbohydrates 
for the next 1-2 hours.
```

**Low Risk Scenario:**
```
 MINIMAL RISK (15%): Your glucose levels appear stable with low 
likelihood of spiking in the next 2 hours.

Key factors contributing to this assessment:

• Your glucose is declining at 0.3 mg/dL per minute, which is a 
  positive trend.

 Recommendation: Glucose levels are well-controlled. Keep up the 
good work with balanced nutrition and regular activity.
```

## Trade-offs & MVP Decisions

### What's Included 

- **Binary spike classification** with probability scores
- **Logistic regression** as baseline model (interpretable, fast)
- **Time-aware evaluation** preventing data leakage
- **Rich feature engineering** covering trends, meals, and patterns
- **Detailed explanations** with actionable recommendations
- **RESTful API** with proper error handling

### What's Skipped (MVP Scope) 

| Feature | Reason for Skipping |
|---------|---------------------|
| Database persistence | In-memory model sufficient for MVP demo |
| Authentication | Would add complexity without demonstrating core value |
| Real CGM integration | Synthetic data demonstrates capabilities |
| User-specific model tuning | Would require persistent storage |
| Multi-threshold predictions | Single threshold (180 mg/dL) for simplicity |

### Future Improvements 

1. **Gradient Boosting**: Replace logistic regression with XGBoost for better accuracy
2. **LSTM/Transformer**: Capture temporal patterns in glucose sequences
3. **Personal Models**: Fine-tune on individual user data
4. **Insulin Tracking**: Incorporate insulin doses as features
5. **Activity Data**: Include exercise and sleep patterns
6. **A/B Testing**: Compare explanation styles for user engagement

## Dependencies

| Package | Purpose |
|---------|---------|
| `github.com/gin-gonic/gin` | HTTP framework |
| Standard library | All ML/data operations |

The project intentionally minimizes dependencies, implementing logistic regression from scratch to demonstrate understanding of the algorithms.
