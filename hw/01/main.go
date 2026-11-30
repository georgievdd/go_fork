package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Ответы об ошибках используются в нескольких командах, собраны в константы
const (
	errInvalidCommand = "Ошибка: неверная команда"
	errUnknownCommand = "Ошибка: неизвестная команда"
	errUnknownProduct = "Ошибка: неизвестный товар"
	errInvalidCount   = "Ошибка: некорректное количество"
	errNonPositive    = "Ошибка: количество должно быть положительным"
	errNoStock        = "Ошибка: недостаточно товара на складе"
	errNotInCart      = "Ошибка: недостаточно товара в корзине"
	errUnknownPromo   = "Ошибка: неизвестный промокод"
	errEmptyCart      = "Ошибка: корзина пуста"
)

const (
	promoCode     = "SALE10" // единственный действующий промокод
	promoPercent  = 10       // размер скидки в процентах
	promoMinTotal = 1000     // скидка действует от этой суммы товаров
	deliveryCost  = 200      // стоимость доставки
	freeDelivery  = 1500     // бесплатная доставка от этой суммы после скидки
)

// Товар магазина: код, цена за штуку и остаток на складе
type product struct {
	code  string
	price int
	stock int
}

// Магазин хранит состояние одной сессии: товары, корзину, промокод и номер
// последнего заказа. Каждый вызов runCommands начинает с чистого состояния
type shop struct {
	products []product
	cart     map[string]int
	promo    bool
	order    int
}

// newShop создаёт магазин с начальными остатками и пустой корзиной
func newShop() *shop {
	return &shop{
		products: []product{
			{code: "tea", price: 200, stock: 10},
			{code: "coffee", price: 500, stock: 5},
			{code: "mug", price: 700, stock: 3},
		},
		cart: make(map[string]int),
	}
}

// find ищет товар по коду, nil - товара нет
func (s *shop) find(code string) *product {
	for i := range s.products {
		if s.products[i].code == code {
			return &s.products[i]
		}
	}
	return nil
}

// main читает команды из файла, путь передаётся аргументом командной строки,
// и печатает ответы как есть
func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "использование: go run . <файл с командами>")
		os.Exit(2)
	}
	input, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "cart:", err)
		os.Exit(1)
	}
	fmt.Print(runCommands(string(input)))
}

// runCommands принимает команды, разделённые '\n', и возвращает ответы в том
// же порядке. Каждый ответ, включая последний, заканчивается '\n'.
// Состояние действует внутри одного вызова; следующий вызов начинается заново.
func runCommands(input string) string {
	s := newShop()
	var answers []string
	for _, line := range strings.Split(input, "\n") {
		if answer, answered := s.execute(line); answered {
			answers = append(answers, answer)
		}
	}
	if len(answers) == 0 {
		return ""
	}
	return strings.Join(answers, "\n") + "\n"
}

// execute разбирает одну строку и возвращает ответ без завершающего '\n'.
// Второе значение false - строка пустая или комментарий, ответа не требует
func (s *shop) execute(line string) (string, bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return "", false
	}
	fields := strings.Fields(trimmed)
	command, args := fields[0], fields[1:]

	switch command {
	case "catalog":
		if len(args) != 0 {
			return errInvalidCommand, true
		}
		return s.catalog(), true
	case "stock":
		if len(args) != 1 {
			return errInvalidCommand, true
		}
		return s.stock(args[0]), true
	case "add":
		if len(args) != 2 {
			return errInvalidCommand, true
		}
		return s.add(args[0], args[1]), true
	case "remove":
		if len(args) != 2 {
			return errInvalidCommand, true
		}
		return s.remove(args[0], args[1]), true
	case "cart":
		if len(args) != 0 {
			return errInvalidCommand, true
		}
		return s.cartCommand(), true
	case "promo":
		if len(args) != 1 {
			return errInvalidCommand, true
		}
		return s.promoCommand(args[0]), true
	case "checkout":
		if len(args) != 0 {
			return errInvalidCommand, true
		}
		return s.checkout(), true
	}
	return errUnknownCommand, true
}

// catalog печатает товары в фиксированном порядке с текущими остатками
func (s *shop) catalog() string {
	lines := make([]string, 0, len(s.products)+1)
	lines = append(lines, "Каталог:")
	for _, p := range s.products {
		lines = append(lines, fmt.Sprintf("%s - %d ₽ (%d шт.)", p.code, p.price, p.stock))
	}
	return strings.Join(lines, "\n")
}

// stock отвечает остатком товара на складе
func (s *shop) stock(code string) string {
	p := s.find(code)
	if p == nil {
		return errUnknownProduct
	}
	return fmt.Sprintf("На складе: %s - %d шт.", code, p.stock)
}

// parseCount превращает аргумент в положительное количество
func parseCount(arg string) (int, string) {
	count, err := strconv.Atoi(arg)
	if err != nil {
		return 0, errInvalidCount
	}
	if count <= 0 {
		return 0, errNonPositive
	}
	return count, ""
}

// add кладёт товар в корзину, если остатка хватает
func (s *shop) add(code, countArg string) string {
	p := s.find(code)
	if p == nil {
		return errUnknownProduct
	}
	count, answer := parseCount(countArg)
	if answer != "" {
		return answer
	}
	if s.cart[code]+count > p.stock {
		return errNoStock
	}
	s.cart[code] += count
	return fmt.Sprintf("Добавлено: %s x%d", code, count)
}

// remove забирает товар из корзины, при нуле позиция исчезает
func (s *shop) remove(code, countArg string) string {
	if s.find(code) == nil {
		return errUnknownProduct
	}
	count, answer := parseCount(countArg)
	if answer != "" {
		return answer
	}
	if count > s.cart[code] {
		return errNotInCart
	}
	s.cart[code] -= count
	if s.cart[code] == 0 {
		delete(s.cart, code)
	}
	return fmt.Sprintf("Удалено: %s x%d", code, count)
}

// promoCommand включает или выключает промокод
func (s *shop) promoCommand(arg string) string {
	switch arg {
	case promoCode:
		s.promo = true
		return fmt.Sprintf("Промокод %s применён", promoCode)
	case "off":
		s.promo = false
		return "Промокод отключён"
	}
	return errUnknownPromo
}

// cartCommand печатает корзину и полный расчёт
func (s *shop) cartCommand() string {
	if len(s.cart) == 0 {
		return "Корзина пуста"
	}
	lines := make([]string, 0, len(s.cart)+4)
	for _, p := range s.products { // позиции в порядке каталога
		if count := s.cart[p.code]; count > 0 {
			lines = append(lines, fmt.Sprintf("%s x%d - %d ₽", p.code, count, p.price*count))
		}
	}
	goods, discount, delivery := s.totals()
	lines = append(lines,
		fmt.Sprintf("Товары: %d ₽", goods),
		fmt.Sprintf("Скидка: %d ₽", discount),
		fmt.Sprintf("Доставка: %d ₽", delivery),
		fmt.Sprintf("Итого: %d ₽", goods-discount+delivery),
	)
	return strings.Join(lines, "\n")
}

// totals считает стоимость товаров, скидку и доставку для текущей корзины
func (s *shop) totals() (goods, discount, delivery int) {
	for code, count := range s.cart {
		goods += s.find(code).price * count
	}
	if s.promo && goods >= promoMinTotal {
		discount = goods * promoPercent / 100 // дробная часть округляется вниз
	}
	if goods-discount < freeDelivery {
		delivery = deliveryCost
	}
	return goods, discount, delivery
}

// checkout оформляет заказ: списывает остатки, очищает корзину и выключает промокод
func (s *shop) checkout() string {
	if len(s.cart) == 0 {
		return errEmptyCart
	}
	goods, discount, delivery := s.totals()
	for code, count := range s.cart {
		s.find(code).stock -= count
	}
	s.cart = make(map[string]int)
	s.promo = false
	s.order++
	return fmt.Sprintf("Заказ №%d оформлен. К оплате: %d ₽", s.order, goods-discount+delivery)
}
