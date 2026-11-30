package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShopUsesImportedCatalogAndReservesStock(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "warehouse.tsv")
	data := "id\tname\tcategory\tprice_rub\tquantity\n101\tImported Book\tbooks\t2000\t3\n415\tImported Gopher\tsouvenirs\t750\t0\n"

	if err := os.WriteFile(filename, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}

	input := "205\n101\n2\n101\n2\n415\n1\ndel 101\n101\n3\n0\n10\npickup\n"
	var out bytes.Buffer

	if err := runCLI([]string{"-warehouse", filename}, strings.NewReader(input), &out, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"Товар не найден", "доступно ещё 1 шт.", "доступно ещё 0 шт.", "Imported Book × 3 = 6000 руб.", "К оплате: 5400 руб."} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("нет %q в выводе %s", want, out.String())
		}
	}

	if strings.Contains(out.String(), "Mechanical Keyboard") {
		t.Fatal("магазин подмешал демонстрационный каталог")
	}
}

func TestInvalidWarehouseDoesNotStartShop(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "warehouse.tsv")

	for _, data := range []string{"", "id\tname\tcategory\tprice_rub\tquantity\n", "id\tname\tcategory\tprice_rub\tquantity\n101\tBook\tbooks\t1000\t-1\n"} {
		if err := os.WriteFile(filename, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}

		var out bytes.Buffer

		if err := runCLI([]string{"-warehouse", filename}, strings.NewReader("0\n"), &out, &bytes.Buffer{}); err == nil || out.Len() != 0 {
			t.Fatalf("магазин запустился с неверным складом: %q %v", out.String(), err)
		}
	}
}
