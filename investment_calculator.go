package main

import (
	"math"
)

const inflationRate = 2.5

func main() {

	// var investmentAmount float64
	// var years float64
	// expectedReturnRate := 5.5

	// fmt.Print("Amount to be invested: ")
	// fmt.Scan(&investmentAmount)

	// fmt.Print("Expected Return Rate: ")
	// fmt.Scan(&expectedReturnRate)

	// fmt.Print("Years: ")
	// fmt.Scan(&years)

	// futureValue, realFutureValue := calculate_future_value(investmentAmount, years, expectedReturnRate)
	// formattedFV := fmt.Sprintf("Future value: %.1f\n", futureValue)
	// formattedRFV := fmt.Sprintf("Future value (adjusted for inflation): %.1f\n", realFutureValue)

	// fmt.Print(formattedFV, formattedRFV)
	profit_calculator()
}

func calculate_future_value(investmentAmount, years, expectedReturnRate float64) (fv float64, rfv float64) {
	fv = investmentAmount * math.Pow(1+expectedReturnRate/100, years)
	rfv = fv / math.Pow(1+inflationRate/100, years)
	return fv, rfv
	// return
}
