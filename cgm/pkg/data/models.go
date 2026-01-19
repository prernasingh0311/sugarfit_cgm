package data

import "time"

type CGMReading struct {
	UserID    string    `json:"user_id"`
	Timestamp time.Time `json:"timestamp"`
	Glucose   float64   `json:"glucose"`
	Carbs     float64   `json:"carbs"`
	MealType  string    `json:"meal_type"`
}

type UserData struct {
	UserID   string       `json:"user_id"`
	Readings []CGMReading `json:"readings"`
}

type MealInfo struct {
	Timestamp time.Time
	Carbs     float64
	MealType  string
}

const (
	MealTypeNA        = "N/A"
	MealTypeBreakfast = "Breakfast"
	MealTypeLunch     = "Lunch"
	MealTypeDinner    = "Dinner"
	MealTypeSnack     = "Snack"
)

var BreakfastTypes = []string{
	"Oatmeal with berries",
	"Eggs and toast",
	"Pancakes with syrup",
	"Cereal with milk",
	"Smoothie bowl",
	"Avocado toast",
}

var LunchTypes = []string{
	"Grilled chicken salad",
	"Sandwich with chips",
	"Rice and curry",
	"Pasta primavera",
	"Burrito bowl",
	"Soup and bread",
}

var DinnerTypes = []string{
	"Grilled salmon with vegetables",
	"Steak with mashed potatoes",
	"Pizza",
	"Stir-fry with rice",
	"Chicken tikka masala",
	"Pasta bolognese",
}

var SnackTypes = []string{
	"Apple with peanut butter",
	"Protein bar",
	"Crackers and cheese",
	"Mixed nuts",
	"Yogurt",
	"Banana",
}
