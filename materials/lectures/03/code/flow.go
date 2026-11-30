package main

import (
	"fmt"

	"example.com/lecture/library/pkg/money"
)

func demoFlow() {
	fmt.Println("\nУсловия и циклы")

	inputs := []string{" usd ", "EUR", "CNY", "BTC"}
	for index, raw := range inputs {
		currency, ok := money.ParseCurrency(raw)
		if !ok {
			fmt.Printf("%d: %q пропускаем\n", index, raw)
			continue
		}

		if rate, found := money.RateToRUB(currency); found {
			fmt.Printf("%d: 10 %s = %s\n", index, currency, money.Format(10*rate))
		}
	}

	for index := 0; index < 2; index++ {
		fmt.Printf("Запрос курса номер %d\n", index+1)
	}

	requests := []string{"BTC", "USD"}
	index := 0
	for {
		if index == len(requests) {
			break
		}
		currency, ok := money.ParseCurrency(requests[index])
		index++
		if !ok {
			fmt.Println("Валюта не найдена пробуем следующий запрос")
			continue
		}
		fmt.Printf("Нашли курс %s после %d запросов\n", currency, index)
		break
	}
}
