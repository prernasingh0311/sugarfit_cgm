package config

import "time"

const (
	SpikeThreshold    = 180
	NormalRangeLow    = 70
	NormalRangeHigh   = 140
	HighThreshold     = 140
	CGMInterval       = 15
	PredictionHorizon = 120
)

var LookbackWindows = []int{15, 30, 60, 120}

var RiskThresholds = struct {
	Low      float64
	Moderate float64
	High     float64
	VeryHigh float64
}{
	Low:      0.30,
	Moderate: 0.50,
	High:     0.70,
	VeryHigh: 0.85,
}

type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		Port:         ":8081",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
}
