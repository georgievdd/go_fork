package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"example.com/lecture/library/pkg/money"
	"example.com/lecture/project/api/gen"
	"example.com/lecture/project/internal/cbr"
	"example.com/lecture/project/internal/configrates"
	"example.com/lecture/project/internal/conversion"
	"example.com/lecture/project/internal/platform"
	"github.com/fatih/color"
	"google.golang.org/protobuf/encoding/protojson"
)

func main() {
	amount := flag.Float64("amount", 100, "сумма в валюте")
	currency := flag.String("currency", "USD", "код валюты USD EUR CNY JPY")
	system := flag.Bool("system", false, "показать выбранную реализацию для системы")
	source := flag.String("source", "local", "курсы local или cbr")
	jsonOutput := flag.Bool("json", false, "вывести результат в json")
	ratesFile := flag.String("rates", "", "путь к TOML с локальными курсами")
	tomlVersion := flag.String("toml", "v1", "версия библиотеки TOML v1 или v2")
	flag.Parse()

	code := strings.ToUpper(*currency)
	var (
		rubles float64
		err    error
		date   string
	)
	switch *source {
	case "local":
		if *ratesFile == "" {
			rubles, err = conversion.ToRubles(*amount, code)
		} else {
			var data []byte
			data, err = os.ReadFile(*ratesFile)
			if err == nil {
				var rate float64
				rate, err = configrates.Lookup(data, code, *tomlVersion)
				if err == nil {
					rubles, err = conversion.WithRate(*amount, rate)
				}
			}
		}
	case "cbr":
		if _, err = conversion.WithRate(*amount, 1); err == nil {
			var quote cbr.Quote
			quote, err = cbr.Fetch(context.Background(), cbr.URL, code)
			if err == nil {
				rubles, err = conversion.WithRate(*amount, quote.Rate)
				date = quote.Date
			}
		}
	default:
		err = fmt.Errorf("неизвестный источник %s", *source)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *jsonOutput {
		fmt.Println(protojson.Format(&gen.Conversion{
			Amount: *amount, Currency: code, Rubles: rubles, Source: *source, Date: date,
		}))
		return
	}
	if date != "" {
		fmt.Printf("курс ЦБ на %s\n", date)
	}
	fmt.Printf("%.2f %s = %s\n", *amount, code, color.CyanString(money.Format(rubles)))
	if *system {
		fmt.Println(platform.Host())
	}
}
