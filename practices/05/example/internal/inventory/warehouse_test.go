package inventory

import (
	"bytes"
	"maps"
	"math"
	"slices"
	"testing"
)

func TestJoinUsesIDsAndRejectsMissingPrices(t *testing.T) {
	byID := map[int]int{101: 1390, 205: 4990, 999: 10}
	prices, err := JoinPrices([]int{205, 101}, byID)
	if err != nil || !slices.Equal(prices, []int{4990, 1390}) {
		t.Fatalf("соединение по ID: %v %v", prices, err)
	}

	prices[0] = 1

	if byID[205] != 4990 {
		t.Fatal("результат изменил прайс")
	}

	if prices, err := JoinPrices([]int{101, 310}, byID); err == nil || prices != nil {
		t.Fatalf("частичный прайс: %v %v", prices, err)
	}
}

func TestWarehouseSelectionRoundTripPreservesQuotedNames(t *testing.T) {
	ids := []int{101, 205}
	names := []string{"Go\tBook", "Клавиатура \"Pro\"\nUSB"}
	categories := []string{"books", "accessories"}
	prices, quantities := []int{1390, 4990}, []int{3, 0}
	var out bytes.Buffer

	if err := WriteSelection(&out, []int{205, 101}, ids, names, categories, prices, quantities); err != nil {
		t.Fatal(err)
	}

	gotIDs, gotNames, gotCategories, gotPrices, gotQuantities, err := Read(&out)
	if err != nil || !slices.Equal(gotIDs, []int{205, 101}) || !slices.Equal(gotNames, []string{names[1], names[0]}) || !slices.Equal(gotCategories, []string{"accessories", "books"}) || !slices.Equal(gotPrices, []int{4990, 1390}) || !slices.Equal(gotQuantities, []int{0, 3}) {
		t.Fatalf("TSV потерял данные: %v %q %v %v %v %v", gotIDs, gotNames, gotCategories, gotPrices, gotQuantities, err)
	}

	for _, selected := range [][]int{nil, {101, 999}, {101, 101}} {
		out.Reset()

		if err := WriteSelection(&out, selected, ids, names, categories, prices, quantities); err == nil || out.Len() != 0 {
			t.Fatalf("неверная подборка дала частичный вывод: %v %q %v", selected, out.String(), err)
		}
	}
}

func TestReservationUsesRemainingStockWithoutChangingMaps(t *testing.T) {
	stock := map[int]int{101: 3, 415: 0, 999: math.MaxInt}
	cart := map[int]int{101: 2, 999: math.MaxInt}
	beforeStock, beforeCart := maps.Clone(stock), maps.Clone(cart)

	if err := CheckQuantity(stock, cart, 101, 1); err != nil {
		t.Fatal(err)
	}

	for _, request := range [][2]int{{101, 2}, {415, 1}, {205, 1}, {999, 1}, {101, 0}, {101, -1}} {
		if err := CheckQuantity(stock, cart, request[0], request[1]); err == nil {
			t.Fatalf("принято недоступное количество %v", request)
		}
	}

	if !maps.Equal(stock, beforeStock) || !maps.Equal(cart, beforeCart) {
		t.Fatal("проверка изменила склад или корзину")
	}
}
