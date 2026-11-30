package main

import (
	"errors"
	"fmt"
	"strconv"

	"example.com/lecture/library/pkg/money"
)

func demoErrors() {
	fmt.Println("\nОшибки конвертации")

	if rubles, err := money.Convert("10", "USD"); err == nil {
		fmt.Printf("Успех: %s\n", money.Format(rubles))
	}

	_, err := money.Convert("10", "BTC")
	fmt.Printf("Ошибка: %v\n", err)
	fmt.Printf("errors.Is нашёл неизвестную валюту: %t\n", errors.Is(err, money.ErrUnknownCurrency))

	_, err = money.Convert("12x", "USD")
	fmt.Printf("Ошибка: %v\n", err)
	var amountErr *money.AmountError
	if errors.As(err, &amountErr) {
		fmt.Printf("errors.As нашёл исходный ввод: %q\n", amountErr.Input)
	}
	if typedErr, ok := errors.AsType[*money.AmountError](err); ok {
		fmt.Printf("errors.AsType нашёл исходный ввод: %q\n", typedErr.Input)
	}
	if numberErr, ok := errors.AsType[*strconv.NumError](err); ok {
		fmt.Printf("errors.AsType прошёл через Unwrap до strconv: %q\n", numberErr.Num)
	}

	_, err = money.Convert("-5", "EUR")
	fmt.Printf("Отрицательная сумма: %v\n", err)
	fmt.Printf("errors.Is нашёл причину: %t\n", errors.Is(err, money.ErrNegativeAmount))
}
