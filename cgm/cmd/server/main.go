package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/sugarfit/cgm/pkg/api"
	"github.com/sugarfit/cgm/pkg/config"
	"github.com/sugarfit/cgm/pkg/data"
	"github.com/sugarfit/cgm/pkg/predictor"
)

func main() {

	log.Println("Initializing spike predictor model...")
	initializeModel()

	cfg := config.DefaultServerConfig()

	if port := os.Getenv("PORT"); port != "" {
		cfg.Port = ":" + port
	}

	router := api.SetupRouter()

	log.Printf("🚀 CGM Spike Predictor API starting on http://localhost%s", cfg.Port)
	log.Printf("📖 API Documentation: http://localhost%s/api/v1/health", cfg.Port)
	log.Printf("🔮 Prediction Endpoint: POST http://localhost%s/predict", cfg.Port)

	if err := router.Run(cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func initializeModel() {
	pred := predictor.NewSpikePredictor()
	gen := data.NewSyntheticGenerator(42)
	log.Println("Generating synthetic training data...")
	startDate := time.Now().AddDate(0, 0, -30)

	var allUserData []data.UserData
	for i := 0; i < 10; i++ {
		userID := fmt.Sprintf("USR_%03d", i+1)
		userData := gen.GenerateUserData(userID, 14, startDate)
		allUserData = append(allUserData, userData)
	}

	log.Println("Training model with time-aware split...")
	metrics := pred.EvaluateModel(allUserData, 0.8)

	log.Printf(" Model trained successfully!")
	log.Printf("   Accuracy:  %.1f%%", metrics.Accuracy*100)
	log.Printf("   Precision: %.1f%%", metrics.Precision*100)
	log.Printf("   Recall:    %.1f%%", metrics.Recall*100)
	log.Printf("   F1 Score:  %.1f%%", metrics.F1Score*100)
}
