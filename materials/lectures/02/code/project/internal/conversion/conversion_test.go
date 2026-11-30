package conversion

import (
	"math"
	"testing"
)

func TestToRubles(t *testing.T) {
	for _, tc := range []struct {
		name     string
		amount   float64
		currency string
		want     float64
		wantErr  bool
	}{
		{name: "доллары", amount: 2, currency: "USD", want: 170.8},
		{name: "нижний регистр", amount: 10, currency: "cny", want: 127},
		{name: "неизвестная валюта", amount: 10, currency: "XXX", wantErr: true},
		{name: "нулевая сумма", amount: 0, currency: "USD", wantErr: true},
		{name: "не число", amount: math.NaN(), currency: "USD", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ToRubles(tc.amount, tc.currency)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ToRubles() error = %v, wantErr %v", err, tc.wantErr)
			}
			if !tc.wantErr && math.Abs(got-tc.want) > 0.0001 {
				t.Errorf("ToRubles() = %v, want %v", got, tc.want)
			}
		})
	}
}

var benchmarkResult float64

func BenchmarkToRubles(b *testing.B) {
	for _, currency := range []string{"USD", "JPY"} {
		b.Run(currency, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				benchmarkResult, _ = ToRubles(100, currency)
			}
		})
	}
}
