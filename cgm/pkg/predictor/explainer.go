package predictor

import (
	"fmt"
	"strings"

	"github.com/sugarfit/cgm/pkg/config"
	"github.com/sugarfit/cgm/pkg/features"
)

type Explainer struct{}

func NewExplainer() *Explainer {
	return &Explainer{}
}

func (e *Explainer) Generate(feats features.Features, riskScore float64) string {
	var parts []string

	riskLevel := e.getRiskLevel(riskScore)
	parts = append(parts, e.generateRiskSummary(riskLevel, riskScore))

	factors := e.analyzeFactors(feats)

	if len(factors) > 0 {
		parts = append(parts, "Key factors contributing to this assessment:")
		for _, factor := range factors {
			parts = append(parts, fmt.Sprintf("• %s", factor))
		}
	}

	recommendation := e.generateRecommendation(feats, riskLevel)
	if recommendation != "" {
		parts = append(parts, recommendation)
	}

	return strings.Join(parts, "\n\n")
}

func (e *Explainer) getRiskLevel(riskScore float64) string {
	switch {
	case riskScore >= config.RiskThresholds.VeryHigh:
		return "very_high"
	case riskScore >= config.RiskThresholds.High:
		return "high"
	case riskScore >= config.RiskThresholds.Moderate:
		return "moderate"
	case riskScore >= config.RiskThresholds.Low:
		return "low"
	default:
		return "minimal"
	}
}

func (e *Explainer) generateRiskSummary(riskLevel string, riskScore float64) string {
	percentage := int(riskScore * 100)

	switch riskLevel {
	case "very_high":
		return fmt.Sprintf("⚠️ VERY HIGH RISK (%d%%): Your glucose is very likely to spike above %d mg/dL in the next 2 hours.", percentage, config.SpikeThreshold)
	case "high":
		return fmt.Sprintf("🔴 HIGH RISK (%d%%): There is a significant likelihood of a glucose spike above %d mg/dL in the next 2 hours.", percentage, config.SpikeThreshold)
	case "moderate":
		return fmt.Sprintf("🟠 MODERATE RISK (%d%%): There is a notable chance your glucose may spike above %d mg/dL in the next 2 hours.", percentage, config.SpikeThreshold)
	case "low":
		return fmt.Sprintf("🟡 LOW RISK (%d%%): Your glucose is unlikely to spike significantly in the next 2 hours, but some factors warrant attention.", percentage)
	default:
		return fmt.Sprintf("🟢 MINIMAL RISK (%d%%): Your glucose levels appear stable with low likelihood of spiking in the next 2 hours.", percentage)
	}
}

func (e *Explainer) analyzeFactors(feats features.Features) []string {
	var factors []string

	if feats.CurrentGlucose >= config.HighThreshold {
		factors = append(factors, fmt.Sprintf("Your current glucose is already elevated at %.0f mg/dL, which is above the normal range of %d-%d mg/dL.",
			feats.CurrentGlucose, config.NormalRangeLow, config.NormalRangeHigh))
	} else if feats.CurrentGlucose >= 120 {
		factors = append(factors, fmt.Sprintf("Your current glucose of %.0f mg/dL is approaching the elevated range.",
			feats.CurrentGlucose))
	}

	if feats.GlucoseVelocity15m > 1.0 {
		factors = append(factors, fmt.Sprintf("Your glucose is rising rapidly at %.1f mg/dL per minute over the last 15 minutes, indicating a sharp upward trend.",
			feats.GlucoseVelocity15m))
	} else if feats.GlucoseVelocity15m > 0.5 {
		factors = append(factors, fmt.Sprintf("Your glucose is rising at %.1f mg/dL per minute, showing a moderate upward trend.",
			feats.GlucoseVelocity15m))
	} else if feats.GlucoseVelocity15m < -0.5 {
		factors = append(factors, fmt.Sprintf("Your glucose is declining at %.1f mg/dL per minute, which is a positive trend.",
			-feats.GlucoseVelocity15m))
	}

	if feats.AccelerationRate > 0.3 {
		factors = append(factors, "The rate of glucose rise is accelerating, suggesting the trend may intensify.")
	}

	if feats.TimeSinceLastMeal < 30 && feats.LastMealCarbs > 0 {
		factors = append(factors, fmt.Sprintf("A meal with %.0fg of carbohydrates was consumed %.0f minutes ago. Peak glucose impact is expected in the next 30-60 minutes.",
			feats.LastMealCarbs, feats.TimeSinceLastMeal))
	} else if feats.TimeSinceLastMeal < 60 && feats.LastMealCarbs > 40 {
		factors = append(factors, fmt.Sprintf("A significant carb intake of %.0fg was recorded %.0f minutes ago. You may still be in the peak glucose response window.",
			feats.LastMealCarbs, feats.TimeSinceLastMeal))
	} else if feats.TimeSinceLastMeal < 120 && feats.LastMealCarbs > 60 {
		factors = append(factors, fmt.Sprintf("A high-carb meal (%.0fg) consumed %.0f minutes ago is likely still affecting your glucose levels.",
			feats.LastMealCarbs, feats.TimeSinceLastMeal))
	}

	if feats.TotalCarbs60m > 80 {
		factors = append(factors, fmt.Sprintf("High carbohydrate load in the past hour: %.0fg total, which significantly increases spike risk.",
			feats.TotalCarbs60m))
	} else if feats.TotalCarbs60m > 50 {
		factors = append(factors, fmt.Sprintf("Moderate carbohydrate intake of %.0fg in the past hour contributes to elevated risk.",
			feats.TotalCarbs60m))
	}

	if feats.GlucoseStd30m > 15 {
		factors = append(factors, fmt.Sprintf("Your glucose has been highly variable (±%.0f mg/dL) over the last 30 minutes, indicating metabolic instability.",
			feats.GlucoseStd30m))
	}

	if feats.GlucoseRange60m > 40 {
		factors = append(factors, fmt.Sprintf("Wide glucose swing of %.0f mg/dL observed in the past hour (from %.0f to %.0f mg/dL).",
			feats.GlucoseRange60m, feats.GlucoseMin60m, feats.GlucoseMax60m))
	}

	if feats.DistanceToSpike < 30 && feats.DistanceToSpike > 0 {
		factors = append(factors, fmt.Sprintf("Current glucose is only %.0f mg/dL below the spike threshold of %d mg/dL.",
			feats.DistanceToSpike, config.SpikeThreshold))
	}

	hour := int(feats.TimeOfDay)
	if hour >= 7 && hour <= 9 {
		factors = append(factors, "Morning hours often show elevated glucose due to the dawn phenomenon (natural cortisol rise).")
	} else if hour >= 18 && hour <= 21 {
		factors = append(factors, "Evening meals typically have the largest carb content, increasing spike potential.")
	}

	return factors
}

func (e *Explainer) generateRecommendation(feats features.Features, riskLevel string) string {
	switch riskLevel {
	case "very_high", "high":
		if feats.TimeSinceLastMeal < 60 && feats.LastMealCarbs > 40 {
			return "💡 Recommendation: Consider a 10-15 minute walk to help manage the post-meal glucose rise. Stay hydrated and avoid additional carbohydrates for the next 1-2 hours."
		}
		if feats.IsRising {
			return "💡 Recommendation: Light physical activity like walking can help moderate the glucose rise. Monitor closely over the next hour."
		}
		return "💡 Recommendation: Monitor your glucose closely over the next 1-2 hours. If a meal is upcoming, consider reducing carbohydrate portions."

	case "moderate":
		if feats.LastMealCarbs > 50 {
			return "💡 Recommendation: The recent carb intake is being metabolized. A short walk can help improve glucose utilization."
		}
		return "💡 Recommendation: Continue monitoring. If you're planning a meal, consider balanced macros with protein and fiber to moderate glucose response."

	case "low":
		return "💡 Recommendation: Your levels look stable. Continue with your current routine and maintain regular monitoring."

	default:
		return "💡 Recommendation: Glucose levels are well-controlled. Keep up the good work with balanced nutrition and regular activity."
	}
}

func (e *Explainer) GenerateShortExplanation(feats features.Features, riskScore float64) string {
	riskLevel := e.getRiskLevel(riskScore)

	var primaryFactor string

	if feats.TimeSinceLastMeal < 45 && feats.LastMealCarbs > 40 {
		primaryFactor = fmt.Sprintf("recent %.0fg carb meal", feats.LastMealCarbs)
	} else if feats.GlucoseVelocity15m > 0.8 {
		primaryFactor = "rapidly rising glucose trend"
	} else if feats.CurrentGlucose > config.HighThreshold {
		primaryFactor = "already elevated glucose"
	} else if feats.TotalCarbs60m > 60 {
		primaryFactor = fmt.Sprintf("%.0fg carbs consumed recently", feats.TotalCarbs60m)
	} else if feats.IsRising {
		primaryFactor = "upward glucose trend"
	} else {
		primaryFactor = "stable glucose patterns"
	}

	switch riskLevel {
	case "very_high", "high":
		return fmt.Sprintf("High spike risk primarily due to %s combined with current glucose of %.0f mg/dL.", primaryFactor, feats.CurrentGlucose)
	case "moderate":
		return fmt.Sprintf("Moderate risk due to %s. Monitor over the next hour.", primaryFactor)
	default:
		return fmt.Sprintf("Low risk with %s. Levels appear stable.", primaryFactor)
	}
}
