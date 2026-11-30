package gen

import (
	"testing"

	"google.golang.org/protobuf/proto"
)

func TestConversionRoundTrip(t *testing.T) {
	want := &Conversion{Amount: 1000, Currency: "JPY", Rubles: 541.061, Source: "cbr", Date: "09.10.2026"}
	data, err := proto.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got Conversion
	if err := proto.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(want, &got) {
		t.Fatalf("after round trip got %v want %v", &got, want)
	}
}
