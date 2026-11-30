package configrates

import "testing"

func TestLookup(t *testing.T) {
	for _, tc := range []struct {
		name     string
		data     string
		currency string
		version  string
		want     float64
		wantErr  bool
	}{
		{name: "v1", data: "[rates]\nUSD = 90.25\n", currency: "usd", version: "v1", want: 90.25},
		{name: "v2", data: "[rates]\nUSD = 90.25\n", currency: "USD", version: "v2", want: 90.25},
		{name: "нет курса v1", data: "[rates]\nUSD = 90.25\n", currency: "JPY", version: "v1", wantErr: true},
		{name: "нет курса v2", data: "[rates]\nUSD = 90.25\n", currency: "JPY", version: "v2", wantErr: true},
		{name: "неверный курс v1", data: "[rates]\nUSD = -1.0\n", currency: "USD", version: "v1", wantErr: true},
		{name: "неверный курс v2", data: "[rates]\nUSD = -1.0\n", currency: "USD", version: "v2", wantErr: true},
		{name: "сломанный TOML v1", data: "[rates\n", currency: "USD", version: "v1", wantErr: true},
		{name: "сломанный TOML v2", data: "[rates\n", currency: "USD", version: "v2", wantErr: true},
		{name: "неизвестный парсер", version: "v3", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Lookup([]byte(tc.data), tc.currency, tc.version)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Lookup() error = %v wantErr %v", err, tc.wantErr)
			}
			if !tc.wantErr && got != tc.want {
				t.Errorf("Lookup() = %v want %v", got, tc.want)
			}
		})
	}
}
