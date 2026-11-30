package main

import (
	"fmt"

	"example.com/lecture/library/pkg/money"
)

func main() {
	fmt.Println("Конвертер валют")

	amountUSD := 100.0
	rateUSD := 90.50
	rubles := amountUSD * rateUSD
	fmt.Printf("%.2f USD по курсу %.2f = %s\n", amountUSD, rateUSD, money.Format(rubles))
	demoFlow()
	demoPointers()
	demoErrors()
	demoDeferPanic()
	demoMemory()
}
