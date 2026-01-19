package data

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/sugarfit/cgm/pkg/config"
)

type SyntheticGenerator struct {
	rng *rand.Rand
}

func NewSyntheticGenerator(seed int64) *SyntheticGenerator {
	return &SyntheticGenerator{
		rng: rand.New(rand.NewSource(seed)),
	}
}

func (g *SyntheticGenerator) GenerateUserData(userID string, days int, startDate time.Time) UserData {
	var readings []CGMReading

	for day := 0; day < days; day++ {
		dayStart := startDate.AddDate(0, 0, day)
		dayReadings := g.generateDayData(userID, dayStart)
		readings = append(readings, dayReadings...)
	}

	return UserData{
		UserID:   userID,
		Readings: readings,
	}
}

func (g *SyntheticGenerator) generateDayData(userID string, dayStart time.Time) []CGMReading {
	readings := make([]CGMReading, 0, 96)

	meals := g.generateMeals(dayStart)

	currentGlucose := 85.0 + g.rng.Float64()*15.0

	for minute := 0; minute < 24*60; minute += config.CGMInterval {
		timestamp := dayStart.Add(time.Duration(minute) * time.Minute)

		var carbs float64
		var mealType string = MealTypeNA

		for _, meal := range meals {
			if g.isWithinWindow(timestamp, meal.Timestamp, 15*time.Minute) {
				carbs = meal.Carbs
				mealType = meal.MealType
				break
			}
		}

		currentGlucose = g.calculateGlucoseResponse(currentGlucose, meals, timestamp)

		noise := (g.rng.Float64() - 0.5) * 6.0
		glucoseWithNoise := math.Max(40, math.Min(400, currentGlucose+noise))

		readings = append(readings, CGMReading{
			UserID:    userID,
			Timestamp: timestamp,
			Glucose:   math.Round(glucoseWithNoise*10) / 10,
			Carbs:     carbs,
			MealType:  mealType,
		})
	}

	return readings
}

func (g *SyntheticGenerator) generateMeals(dayStart time.Time) []MealInfo {
	meals := make([]MealInfo, 0, 4)

	breakfastHour := 7 + g.rng.Intn(2)
	breakfastMin := g.rng.Intn(4) * 15
	meals = append(meals, MealInfo{
		Timestamp: dayStart.Add(time.Duration(breakfastHour)*time.Hour + time.Duration(breakfastMin)*time.Minute),
		Carbs:     30.0 + g.rng.Float64()*40.0,
		MealType:  MealTypeBreakfast + " (" + BreakfastTypes[g.rng.Intn(len(BreakfastTypes))] + ")",
	})

	lunchHour := 12 + g.rng.Intn(2)
	lunchMin := g.rng.Intn(4) * 15
	meals = append(meals, MealInfo{
		Timestamp: dayStart.Add(time.Duration(lunchHour)*time.Hour + time.Duration(lunchMin)*time.Minute),
		Carbs:     40.0 + g.rng.Float64()*50.0,
		MealType:  MealTypeLunch + " (" + LunchTypes[g.rng.Intn(len(LunchTypes))] + ")",
	})

	if g.rng.Float64() < 0.5 {
		snackHour := 15 + g.rng.Intn(2)
		snackMin := g.rng.Intn(4) * 15
		meals = append(meals, MealInfo{
			Timestamp: dayStart.Add(time.Duration(snackHour)*time.Hour + time.Duration(snackMin)*time.Minute),
			Carbs:     10.0 + g.rng.Float64()*20.0,
			MealType:  MealTypeSnack + " (" + SnackTypes[g.rng.Intn(len(SnackTypes))] + ")",
		})
	}

	dinnerHour := 18 + g.rng.Intn(2)
	dinnerMin := g.rng.Intn(4) * 15
	meals = append(meals, MealInfo{
		Timestamp: dayStart.Add(time.Duration(dinnerHour)*time.Hour + time.Duration(dinnerMin)*time.Minute),
		Carbs:     50.0 + g.rng.Float64()*60.0,
		MealType:  MealTypeDinner + " (" + DinnerTypes[g.rng.Intn(len(DinnerTypes))] + ")",
	})

	return meals
}

func (g *SyntheticGenerator) calculateGlucoseResponse(currentGlucose float64, meals []MealInfo, currentTime time.Time) float64 {
	baseFasting := 90.0

	returnRate := 0.02
	glucose := currentGlucose + (baseFasting-currentGlucose)*returnRate

	for _, meal := range meals {
		timeSinceMeal := currentTime.Sub(meal.Timestamp).Minutes()

		if timeSinceMeal >= 0 && timeSinceMeal <= 240 {
			peakRise := meal.Carbs * (0.8 + g.rng.Float64()*0.4)
			peakTime := 45.0 + g.rng.Float64()*15.0

			effect := peakRise * math.Exp(-math.Pow(timeSinceMeal-peakTime, 2)/(2*math.Pow(60, 2)))

			if timeSinceMeal < peakTime {
				risingBoost := (peakTime - timeSinceMeal) / peakTime * 0.3
				effect *= (1 + risingBoost)
			}

			glucose += effect
		}
	}

	hour := float64(currentTime.Hour())
	if hour >= 4 && hour <= 8 {
		dawnEffect := 10.0 * math.Sin((hour-4)*math.Pi/4)
		glucose += dawnEffect
	}

	return math.Max(50, math.Min(350, glucose))
}

func (g *SyntheticGenerator) isWithinWindow(t, target time.Time, window time.Duration) bool {
	diff := t.Sub(target)
	return diff >= 0 && diff < window
}

func (g *SyntheticGenerator) GenerateMultiUserDataset(numUsers int, daysPerUser int, startDate time.Time) []UserData {
	users := make([]UserData, numUsers)

	for i := 0; i < numUsers; i++ {
		userID := fmt.Sprintf("USR_%03d", i+1)
		users[i] = g.GenerateUserData(userID, daysPerUser, startDate)
	}

	return users
}
