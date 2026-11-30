package cbr

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetch(t *testing.T) {
	for _, tc := range []struct {
		name     string
		body     string
		status   int
		currency string
		wantRate float64
		wantErr  bool
	}{
		{
			name:     "курс за сто единиц",
			body:     `<ValCurs Date="09.10.2026"><Valute><CharCode>JPY</CharCode><Nominal>100</Nominal><Value>54,1061</Value></Valute></ValCurs>`,
			currency: "jpy", wantRate: 0.541061,
		},
		{name: "нет валюты", body: `<ValCurs></ValCurs>`, currency: "USD", wantErr: true},
		{name: "ошибка сервера", status: http.StatusBadGateway, currency: "USD", wantErr: true},
		{name: "сломанный xml", body: `<ValCurs>`, currency: "USD", wantErr: true},
		{
			name:     "кодировка windows 1251",
			body:     `<?xml version="1.0" encoding="windows-1251"?><ValCurs><Valute><CharCode>USD</CharCode><Nominal>1</Nominal><Value>85,4173</Value></Valute></ValCurs>`,
			currency: "USD", wantRate: 85.4173,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.status != 0 {
					w.WriteHeader(tc.status)
				}
				_, _ = strings.NewReader(tc.body).WriteTo(w)
			}))
			defer server.Close()
			quote, err := Fetch(context.Background(), server.URL, tc.currency)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Fetch() error = %v, wantErr %v", err, tc.wantErr)
			}
			if !tc.wantErr && quote.Rate != tc.wantRate {
				t.Errorf("Fetch() rate = %v, want %v", quote.Rate, tc.wantRate)
			}
		})
	}
}
