package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"example.com/lecture/library/pkg/money"
)

func loadRates(path string) (map[money.Currency]float64, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("открыть курсы: %w", err)
	}
	defer func() {
		_ = file.Close()
		fmt.Println("Файл курсов закрыт через defer")
	}()

	rates := make(map[money.Currency]float64)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		parts := strings.SplitN(scanner.Text(), ",", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("строка курса %q без запятой", scanner.Text())
		}
		currency, ok := money.ParseCurrency(parts[0])
		if !ok {
			return nil, fmt.Errorf("неизвестная валюта %q", parts[0])
		}
		rate, err := strconv.ParseFloat(parts[1], 64)
		if err != nil {
			return nil, fmt.Errorf("курс %s: %w", currency, err)
		}
		rates[currency] = rate
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("прочитать курсы: %w", err)
	}
	return rates, nil
}

func showNilPointerPanic() {
	defer func() {
		if problem := recover(); problem != nil {
			fmt.Printf("recover перехватил panic: %v\n", problem)
		}
	}()

	var price *int
	fmt.Println(*price)
}

func demoDeferPanic() {
	fmt.Println("\nФайл курсов defer и panic")
	rates, err := loadRates("rates.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Курс USD из файла: %.2f\n", rates[money.USD])
	showNilPointerPanic()
	fmt.Println("Программа продолжила работу")
}
