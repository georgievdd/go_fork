package main

import (
	"fmt"

	"example.com/lecture/library/pkg/money"
)

var retainedQuote *RateQuote

func quoteByValue(rate float64) RateQuote {
	return RateQuote{Currency: money.USD, Rubles: rate}
}

func storeQuoteForLater(rate float64) {
	quote := RateQuote{Currency: money.USD, Rubles: rate}
	retainedQuote = &quote
}

func demoMemory() {
	fmt.Println("\nStack heap и escape analysis")

	value := quoteByValue(90.50)
	fmt.Printf("Курс возвращён значением: %s %.2f\n", value.Currency, value.Rubles)

	storeQuoteForLater(91)
	fmt.Printf("Курс доступен после выхода из функции: %s %.2f\n", retainedQuote.Currency, retainedQuote.Rubles)
	fmt.Println("Компилятор покажет moved to heap для сохранённого указателя")
	fmt.Println("Размещение проверяют по отчёту компилятора когда важны аллокации")
}
