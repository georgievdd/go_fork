package main

import (
	"fmt"

	"example.com/lecture/library/pkg/money"
)

type RateQuote struct {
	Currency money.Currency
	Rubles   float64
}

func changeCopy(quote RateQuote) {
	quote.Rubles = 91
}

func changeOriginal(quote *RateQuote) {
	if quote == nil {
		return
	}
	quote.Rubles = 91
}

func makeQuote(currency money.Currency, rubles float64) *RateQuote {
	return &RateQuote{Currency: currency, Rubles: rubles}
}

func demoPointers() {
	fmt.Println("\nЗначения и указатели")

	quote := RateQuote{Currency: money.USD, Rubles: 90.50}
	changeCopy(quote)
	fmt.Printf("После передачи значения курс USD %.2f\n", quote.Rubles)
	changeOriginal(&quote)
	fmt.Printf("После передачи указателя курс USD %.2f\n", quote.Rubles)

	var absent *RateQuote
	fmt.Printf("Указатель на отсутствующий курс равен nil: %t\n", absent == nil)
	changeOriginal(absent)
	fmt.Println("Разыменование nil вызвало бы панику")

	created := makeQuote(money.EUR, 98.25)
	fmt.Printf("Адрес локальной переменной остаётся доступен: %s %.2f\n", created.Currency, created.Rubles)

	rates := map[money.Currency]float64{money.USD: quote.Rubles}
	ratesPointer := &rates
	(*ratesPointer)[money.USD] = 92
	fmt.Printf("Указатель на переменную map: USD %.2f\n", rates[money.USD])
	fmt.Println("Адрес элемента map получить нельзя")

	history := []float64{90.50, 91}
	historyPointer := &history
	firstRate := &history[0]
	*firstRate = 92
	fmt.Printf("Указатель на переменную slice и её элемент: %.2f\n", (*historyPointer)[0])

	convert := func(amount float64) float64 { return amount * quote.Rubles }
	convertPointer := &convert
	fmt.Printf("Указатель на переменную func: %s\n", money.Format((*convertPointer)(10)))
}
