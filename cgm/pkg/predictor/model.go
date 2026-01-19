package predictor

import (
	"encoding/json"
	"math"
	"os"
	"sort"
	"time"

	"github.com/sugarfit/cgm/pkg/config"
	"github.com/sugarfit/cgm/pkg/data"
	"github.com/sugarfit/cgm/pkg/features"
)

type SpikePredictor struct {
	featureExtractor *features.FeatureExtractor
	model            *LogisticRegression
}

type LogisticRegression struct {
	Weights   []float64 `json:"weights"`
	Bias      float64   `json:"bias"`
	IsTrained bool      `json:"is_trained"`
}

type Prediction struct {
	WillSpike   bool              `json:"will_spike"`
	RiskScore   float64           `json:"risk_score"`
	Features    features.Features `json:"features"`
	Explanation string            `json:"explanation"`
}

func NewSpikePredictor() *SpikePredictor {
	return &SpikePredictor{
		featureExtractor: features.NewFeatureExtractor(),
		model:            NewLogisticRegression(len(features.FeatureNames())),
	}
}

func NewLogisticRegression(numFeatures int) *LogisticRegression {
	weights := make([]float64, numFeatures)

	featureWeights := map[string]float64{
		"current_glucose":       0.02,
		"time_of_day":           0.01,
		"glucose_velocity_15m":  0.8,
		"glucose_velocity_30m":  0.5,
		"glucose_velocity_60m":  0.3,
		"glucose_mean_30m":      0.01,
		"glucose_mean_60m":      0.01,
		"glucose_std_30m":       0.2,
		"glucose_max_60m":       0.02,
		"glucose_min_60m":       -0.01,
		"glucose_range_60m":     0.1,
		"time_since_last_meal":  -0.01,
		"last_meal_carbs":       0.02,
		"total_carbs_60m":       0.015,
		"total_carbs_120m":      0.01,
		"carbs_weighted_recent": 0.025,
		"is_rising":             0.5,
		"is_falling":            -0.5,
		"is_stable":             0.0,
		"acceleration_rate":     0.3,
		"distance_to_spike":     -0.03,
		"above_normal":          0.3,
	}

	names := features.FeatureNames()
	for i, name := range names {
		if w, ok := featureWeights[name]; ok {
			weights[i] = w
		}
	}

	return &LogisticRegression{
		Weights:   weights,
		Bias:      -2.0,
		IsTrained: false,
	}
}

func (sp *SpikePredictor) Predict(readings []data.CGMReading) Prediction {
	feats := sp.featureExtractor.Extract(readings)

	probability := sp.model.PredictProbability(feats.ToVector())

	explainer := NewExplainer()
	explanation := explainer.Generate(feats, probability)

	return Prediction{
		WillSpike:   probability >= 0.5,
		RiskScore:   math.Round(probability*100) / 100,
		Features:    feats,
		Explanation: explanation,
	}
}

func (lr *LogisticRegression) PredictProbability(x []float64) float64 {
	if len(x) != len(lr.Weights) {
		return 0.5
	}

	logit := lr.Bias
	for i, xi := range x {
		logit += lr.Weights[i] * xi
	}

	return sigmoid(logit)
}

func sigmoid(x float64) float64 {
	return 1.0 / (1.0 + math.Exp(-x))
}

func (lr *LogisticRegression) Train(X [][]float64, y []float64, learningRate float64, epochs int) {
	if len(X) == 0 || len(X[0]) != len(lr.Weights) {
		return
	}

	for epoch := 0; epoch < epochs; epoch++ {
		gradW := make([]float64, len(lr.Weights))
		gradB := 0.0

		for i, xi := range X {
			pred := lr.PredictProbability(xi)
			error := pred - y[i]

			for j, xij := range xi {
				gradW[j] += error * xij
			}
			gradB += error
		}

		n := float64(len(X))
		for j := range lr.Weights {
			lr.Weights[j] -= learningRate * gradW[j] / n
		}
		lr.Bias -= learningRate * gradB / n
	}

	lr.IsTrained = true
}

func (sp *SpikePredictor) TrainOnSyntheticData(userData []data.UserData) {
	var X [][]float64
	var y []float64

	for _, user := range userData {
		readings := user.Readings

		for i := 8; i < len(readings); i++ {
			windowStart := i - 8
			if windowStart < 0 {
				windowStart = 0
			}
			historical := readings[windowStart : i+1]

			feats := sp.featureExtractor.Extract(historical)

			willSpike := 0.0
			futureEnd := i + 9
			if futureEnd > len(readings) {
				futureEnd = len(readings)
			}

			for j := i + 1; j < futureEnd; j++ {
				if readings[j].Glucose >= config.SpikeThreshold {
					willSpike = 1.0
					break
				}
			}

			X = append(X, feats.ToVector())
			y = append(y, willSpike)
		}
	}

	if len(X) > 0 {
		sp.model.Train(X, y, 0.01, 100)
	}
}

func (sp *SpikePredictor) SaveModel(filepath string) error {
	data, err := json.MarshalIndent(sp.model, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath, data, 0644)
}

func (sp *SpikePredictor) LoadModel(filepath string) error {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, sp.model)
}

func (sp *SpikePredictor) EvaluateModel(userData []data.UserData, trainRatio float64) ModelMetrics {
	type Sample struct {
		Features  []float64
		Label     float64
		Timestamp time.Time
	}

	var samples []Sample

	for _, user := range userData {
		readings := user.Readings
		for i := 8; i < len(readings); i++ {
			windowStart := i - 8
			if windowStart < 0 {
				windowStart = 0
			}
			historical := readings[windowStart : i+1]
			feats := sp.featureExtractor.Extract(historical)

			willSpike := 0.0
			futureEnd := i + 9
			if futureEnd > len(readings) {
				futureEnd = len(readings)
			}
			for j := i + 1; j < futureEnd; j++ {
				if readings[j].Glucose >= config.SpikeThreshold {
					willSpike = 1.0
					break
				}
			}

			samples = append(samples, Sample{
				Features:  feats.ToVector(),
				Label:     willSpike,
				Timestamp: readings[i].Timestamp,
			})
		}
	}

	sort.Slice(samples, func(i, j int) bool {
		return samples[i].Timestamp.Before(samples[j].Timestamp)
	})

	splitIdx := int(float64(len(samples)) * trainRatio)
	trainSamples := samples[:splitIdx]
	testSamples := samples[splitIdx:]

	var trainX [][]float64
	var trainY []float64
	for _, s := range trainSamples {
		trainX = append(trainX, s.Features)
		trainY = append(trainY, s.Label)
	}
	sp.model.Train(trainX, trainY, 0.01, 100)

	var tp, tn, fp, fn int
	for _, s := range testSamples {
		pred := sp.model.PredictProbability(s.Features)
		predicted := pred >= 0.5
		actual := s.Label >= 0.5

		if predicted && actual {
			tp++
		} else if !predicted && !actual {
			tn++
		} else if predicted && !actual {
			fp++
		} else {
			fn++
		}
	}

	accuracy := float64(tp+tn) / float64(tp+tn+fp+fn)
	precision := 0.0
	if tp+fp > 0 {
		precision = float64(tp) / float64(tp+fp)
	}
	recall := 0.0
	if tp+fn > 0 {
		recall = float64(tp) / float64(tp+fn)
	}
	f1 := 0.0
	if precision+recall > 0 {
		f1 = 2 * precision * recall / (precision + recall)
	}

	return ModelMetrics{
		Accuracy:  math.Round(accuracy*1000) / 1000,
		Precision: math.Round(precision*1000) / 1000,
		Recall:    math.Round(recall*1000) / 1000,
		F1Score:   math.Round(f1*1000) / 1000,
		TrainSize: len(trainSamples),
		TestSize:  len(testSamples),
		TruePos:   tp,
		TrueNeg:   tn,
		FalsePos:  fp,
		FalseNeg:  fn,
	}
}

type ModelMetrics struct {
	Accuracy  float64 `json:"accuracy"`
	Precision float64 `json:"precision"`
	Recall    float64 `json:"recall"`
	F1Score   float64 `json:"f1_score"`
	TrainSize int     `json:"train_size"`
	TestSize  int     `json:"test_size"`
	TruePos   int     `json:"true_positives"`
	TrueNeg   int     `json:"true_negatives"`
	FalsePos  int     `json:"false_positives"`
	FalseNeg  int     `json:"false_negatives"`
}
