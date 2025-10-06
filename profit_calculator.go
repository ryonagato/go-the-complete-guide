package main

import "fmt"

func profit_calculator() {
	var revenue float64
	var expenses float64
	var taxRate float64

	revenue = getUserInput("Revenue: ")
	expenses = getUserInput("Expenses: ")
	taxRate = getUserInput("Tax Rate: ")

	// outputText("Expenses: ")
	// fmt.Scan(&expenses)

	// outputText("Tax Rate: ")
	// fmt.Scan(&taxRate)

	ebt, profit, ratio := calculate(revenue, expenses, taxRate)

	fmt.Printf("Ebt: %.1f\n", ebt)
	fmt.Printf("Profit: %.1f\n", profit)
	fmt.Printf("Ratio: %.3f\n", ratio)
}

func outputText(text string) {
	fmt.Print(text)
}

// func getEbt(revenue, expenses float64) float64 {
// 	return revenue - expenses
// }

// func getProfit(ebt, taxRate float64) float64 {
// 	return ebt * (1 - taxRate/100)
// }

// func getRatio(ebt, profit float64) float64 {
// 	return ebt / profit
// }

func getUserInput(infoText string) float64 {
	var userInput float64
	fmt.Print(infoText)
	fmt.Scan(&userInput)
	return userInput

}

func calculate(revenue, expenses, taxRate float64) (ebt, profit, ratio float64) {
	ebt = revenue - expenses
	profit = ebt * (1 - taxRate/100)
	ratio = ebt / profit
	return ebt, profit, ratio
}
