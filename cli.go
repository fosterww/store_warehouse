package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var in = bufio.NewReader(os.Stdin)
var reDigits = regexp.MustCompile(`[0-9]`)

const dataFile = "store.json"

func main() {
	store := NewStore()
	// попытаться загрузить сохранённые данные
	if err := LoadFromFile(store, dataFile); err != nil {
		fmt.Println("⚠️ Не удалось загрузить данные:", err)
	}
	// если пусто — положим демо
	if len(store.byID) == 0 {
		store.Add("Яблоки", 19.99, 50)
		store.Add("Молоко", 34.50, 20)
		store.Add("Хлеб", 24.00, 35)
		_ = SaveToFile(store, dataFile)
	}

	for {
		fmt.Println("\n=== Склад магазина (Go) ===")
		fmt.Println("1) Показать товары")
		fmt.Println("2) Добавить товар")
		fmt.Println("3) Купить (списать со склада)")
		fmt.Println("4) Поиск по названию")
		fmt.Println("5) Редактировать товар")
		fmt.Println("6) Удалить товар")
		fmt.Println("0) Выход")
		choice := readInt("Выберите пункт: ")

		switch choice {
		case 1:
			listProducts(store)
		case 2:
			addProductCLI(store)
			persist(store)
		case 3:
			buyProductCLI(store)
			persist(store)
		case 4:
			searchCLI(store)
		case 5:
			updateProductCLI(store)
			persist(store)
		case 6:
			deleteProductCLI(store)
			persist(store)
		case 0:
			persist(store)
			fmt.Println("Пока! 👋")
			return
		default:
			fmt.Println("Неизвестный пункт меню")
		}
	}
}

func persist(s *Store) {
	if err := SaveToFile(s, dataFile); err != nil {
		fmt.Println("⚠️ Не удалось сохранить:", err)
	}
}

func listProducts(s *Store) {
	items := s.List()
	if len(items) == 0 {
		fmt.Println("Пусто")
		return
	}
	fmt.Println("ID | Название                 | Цена   | Остаток")
	fmt.Println("---+--------------------------+--------+--------")
	for _, p := range items {
		fmt.Printf("%2d | %-24s | %6.2f | %6d\n", p.ID, p.Name, p.Price, p.Stock)
	}
}

func addProductCLI(s *Store) {
	name := readNameNoDigits("Название: ")
	price := readFloat("Цена: ")
	stock := readInt("Остаток: ")
	s.Add(name, price, stock)
	fmt.Println("Товар добавлен ✅")
}

func buyProductCLI(s *Store) {
	id := readInt("ID товара: ")
	qty := readInt("Количество: ")
	if err := s.Buy(id, qty); err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	fmt.Println("Покупка оформлена ✅")
}

func searchCLI(s *Store) {
	q := readString("Поиск: ")
	res := s.Search(q)
	if len(res) == 0 {
		fmt.Println("Ничего не найдено")
		return
	}
	for _, p := range res {
		fmt.Printf("#%d %s — %.2f (%d шт.)\n", p.ID, p.Name, p.Price, p.Stock)
	}
}

func updateProductCLI(s *Store) {
	id := readInt("ID товара: ")
	p, ok := s.Get(id)
	if !ok {
		fmt.Println("Товар не найден")
		return
	}
	fmt.Printf("Текущие: %s %.2f %d", p.Name, p.Price, p.Stock)
	name := readStringDefaultNoDigits("Новое имя (Enter — без изменений): ", p.Name)
	price := readFloatDefault("Новая цена (Enter — без изменений): ", p.Price)
	stock := readIntDefault("Новый остаток (Enter — без изменений): ", p.Stock)
	if err := s.Update(id, name, price, stock); err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	fmt.Println("Обновлено ✅")
}

func deleteProductCLI(s *Store) {
	id := readInt("ID для удаления: ")
	if s.Delete(id) {
		fmt.Println("Удалено ✅")
	} else {
		fmt.Println("Товар не найден")
	}
}

// ===== helpers =====
func readString(prompt string) string {
	for {
		fmt.Print(prompt)
		line, _ := in.ReadString('\n')
		line = strings.TrimSpace(line)
		if line != "" {
			return line
		}
		fmt.Println("Поле не может быть пустым")
	}
}

func readNameNoDigits(prompt string) string {
	for {
		name := readString(prompt)
		if reDigits.MatchString(name) {
			fmt.Println("Название не должно содержать цифр. Например: 'Молоко', 'Хлеб'.")
			continue
		}
		return name
	}
}

func readStringDefaultNoDigits(prompt, def string) string {
	for {
		fmt.Print(prompt)
		line, _ := in.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "" {
			return def
		}
		if reDigits.MatchString(line) {
			fmt.Println("Название не должно содержать цифр. Оставьте пусто, чтобы сохранить старое, или введите без цифр.")
			continue
		}
		return line
	}
}

func readInt(prompt string) int {
	for {
		fmt.Print(prompt)
		line, _ := in.ReadString('\n')
		line = strings.TrimSpace(line)
		if n, err := strconv.Atoi(line); err == nil {
			return n
		}
		fmt.Println("Введите целое число")
	}
}

func readIntDefault(prompt string, def int) int {
	fmt.Print(prompt)
	line, _ := in.ReadString('\n')
	line = strings.TrimSpace(line)
	if line == "" {
		return def
	}
	n, err := strconv.Atoi(line)
	if err != nil {
		fmt.Println("Неверное число, оставляю старое")
		return def
	}
	return n
}

func readFloat(prompt string) float64 {
	for {
		fmt.Print(prompt)
		line, _ := in.ReadString('\n')
		line = strings.TrimSpace(line)
		if f, err := strconv.ParseFloat(line, 64); err == nil {
			return f
		}
		fmt.Println("Введите число (можно с точкой)")
	}
}

func readFloatDefault(prompt string, def float64) float64 {
	fmt.Print(prompt)
	line, _ := in.ReadString('\n')
	line = strings.TrimSpace(line)
	if line == "" {
		return def
	}
	f, err := strconv.ParseFloat(line, 64)
	if err != nil {
		fmt.Println("Неверное число, оставляю старое")
		return def
	}
	return f
}
