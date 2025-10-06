package main

import (
	"fmt"
	"math"
)

func main() {
	const inflationRate = 2.5
	var investmentAmount float64 = 1000
	expectedReturnRate := 5.5
	var years float64 = 10
	var futureValue = investmentAmount * math.Pow(1+expectedReturnRate/100, float64(years))

	futureRealValue := futureValue / math.Pow(1+inflationRate/100, years)

	fmt.Print("Hello World: ", futureValue, " ", futureRealValue)
}
