package cbr

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/encoding/charmap"
)

const URL = "https://www.cbr.ru/scripts/XML_daily.asp"

type Quote struct {
	Rate float64
	Date string
}

func Fetch(ctx context.Context, endpoint, currency string) (Quote, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Quote{}, fmt.Errorf("запрос курса: %w", err)
	}
	req.Header.Set("User-Agent", "lecture-converter/1.0")
	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return Quote{}, fmt.Errorf("цб недоступен: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Quote{}, fmt.Errorf("цб ответил кодом %d", resp.StatusCode)
	}

	var feed struct {
		Date       string `xml:"Date,attr"`
		Currencies []struct {
			Code    string `xml:"CharCode"`
			Nominal int    `xml:"Nominal"`
			Value   string `xml:"Value"`
		} `xml:"Valute"`
	}
	decoder := xml.NewDecoder(io.LimitReader(resp.Body, 1<<20))
	decoder.CharsetReader = func(label string, input io.Reader) (io.Reader, error) {
		if !strings.EqualFold(label, "windows-1251") {
			return nil, fmt.Errorf("неизвестная кодировка %s", label)
		}
		return charmap.Windows1251.NewDecoder().Reader(input), nil
	}
	if err := decoder.Decode(&feed); err != nil {
		return Quote{}, fmt.Errorf("разобрать ответ цб: %w", err)
	}
	for _, item := range feed.Currencies {
		if item.Code != strings.ToUpper(currency) {
			continue
		}
		value, err := strconv.ParseFloat(strings.ReplaceAll(item.Value, ",", "."), 64)
		if err != nil || item.Nominal <= 0 || value <= 0 {
			return Quote{}, fmt.Errorf("некорректный курс %s в ответе цб", currency)
		}
		return Quote{Rate: value / float64(item.Nominal), Date: feed.Date}, nil
	}
	return Quote{}, fmt.Errorf("валюта %s отсутствует в ответе цб", currency)
}
