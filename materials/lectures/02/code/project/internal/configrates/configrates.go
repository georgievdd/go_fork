package configrates

import (
	"fmt"
	"math"
	"strings"

	tomlv1 "github.com/pelletier/go-toml"
	tomlv2 "github.com/pelletier/go-toml/v2"
)

// Lookup читает курс валюты из TOML через выбранную версию библиотеки
func Lookup(data []byte, currency, version string) (float64, error) {
	code := strings.ToUpper(currency)
	var rate float64
	switch version {
	case "v1":
		tree, err := tomlv1.LoadBytes(data)
		if err != nil {
			return 0, fmt.Errorf("разобрать TOML через v1: %w", err)
		}
		value, ok := tree.Get("rates." + code).(float64)
		if !ok {
			return 0, fmt.Errorf("нет курса %s в TOML", code)
		}
		rate = value
	case "v2":
		var config struct {
			Rates map[string]float64 `toml:"rates"`
		}
		if err := tomlv2.Unmarshal(data, &config); err != nil {
			return 0, fmt.Errorf("разобрать TOML через v2: %w", err)
		}
		var ok bool
		rate, ok = config.Rates[code]
		if !ok {
			return 0, fmt.Errorf("нет курса %s в TOML", code)
		}
	default:
		return 0, fmt.Errorf("версия парсера %s не поддерживается", version)
	}
	if rate <= 0 || math.IsNaN(rate) || math.IsInf(rate, 0) {
		return 0, fmt.Errorf("некорректный курс %s в TOML", code)
	}
	return rate, nil
}
