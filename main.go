package main

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/books"
)

func getCategory(pages int) string {
	switch {
	case pages <= 150:
		return "Коротка"
	case pages <= 400:
		return "Середня"
	case pages <= 800:
		return "Велика"
	default:
		return "Дуже велика"
	}
}

func repeatsByLoops(values []int) map[int]int {
	result := make(map[int]int)

	for i := 0; i < len(values); i++ {
		count := 0

		for j := 0; j < len(values); j++ {
			if values[i] == values[j] {
				count++
			}
		}

		if count > 1 {
			result[values[i]] = count
		}
	}

	return result
}

func repeatsByMap(values []int) map[int]int {
	result := make(map[int]int)

	for _, value := range values {
		result[value]++
	}

	for value, count := range result {
		if count == 1 {
			delete(result, value)
		}
	}

	return result
}

func checkRange(values []int) bool {
	for _, value := range values {
		if value < 20 || value > 2000 {
			return false
		}
	}
	return true
}

func readPageBound(reader *bufio.Reader, prompt string) (int, error) {
	fmt.Print(prompt)
	input, err := reader.ReadString('\n')
	if err != nil && len(input) == 0 {
		return 0, err
	}

	value, err := strconv.Atoi(strings.TrimSpace(input))
	if err != nil {
		return 0, err
	}
	return value, nil
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	var count int

	fmt.Print("Введіть кількість книг (5–100): ")
	countInput, err := reader.ReadString('\n')
	if err != nil && len(countInput) == 0 {
		fmt.Println("Помилка читання кількості книг.")
		return
	}
	count, err = strconv.Atoi(strings.TrimSpace(countInput))
	if err != nil || count < 5 || count > 100 {
		fmt.Println("Помилка: кількість книг має бути від 5 до 100.")
		return
	}

	fmt.Print("Введіть категорію книг: ")
	category, err := reader.ReadString('\n')
	if err != nil && len(category) == 0 {
		fmt.Println("Помилка читання категорії.")
		return
	}
	category = strings.TrimSpace(category)

	if category == "" {
		fmt.Println("Помилка: категорія не може бути порожньою.")
		return
	}

	values, err := books.Generate(count, category)
	if err != nil {
		fmt.Println("Помилка генерації:", err)
		return
	}

	if len(values) != count {
		fmt.Println("Помилка: генератор повернув неправильну кількість значень.")
		return
	}

	if !checkRange(values) {
		fmt.Println("Помилка: сторінки мають бути в межах 20–2000.")
		return
	}

	fmt.Println("\nКнижкова категорія:", category)
	fmt.Println("Кількість книг:", len(values))
	fmt.Println("Кількість сторінок кожної книги:")

	for i, pages := range values {
		fmt.Printf("Книга №%d: %d сторінок (%s)\n",
			i+1, pages, getCategory(pages))
	}

	minPages, err := readPageBound(reader, "\nВведіть мінімальну кількість сторінок (20–2000): ")
	if err != nil {
		fmt.Println("Помилка: введіть ціле число для нижньої межі.")
		return
	}

	maxPages, err := readPageBound(reader, "Введіть максимальну кількість сторінок (20–2000): ")
	if err != nil {
		fmt.Println("Помилка: введіть ціле число для верхньої межі.")
		return
	}

	if minPages < 20 || maxPages > 2000 || maxPages < 20 || minPages > 2000 {
		fmt.Println("Помилка: межі мають бути в діапазоні 20–2000.")
		return
	}
	if minPages > maxPages {
		fmt.Println("Помилка: мінімальна межа не може бути більшою за максимальну.")
		return
	}

	matchingBooks := 0
	for _, pages := range values {
		if pages >= minPages && pages <= maxPages {
			matchingBooks++
		}
	}
	fmt.Printf("Кількість книг у діапазоні %d–%d сторінок: %d\n",
		minPages, maxPages, matchingBooks)

	minValue := values[0]
	maxValue := values[0]
	sum := 0

	categoryCounts := map[string]int{
		"Коротка":     0,
		"Середня":     0,
		"Велика":      0,
		"Дуже велика": 0,
	}

	for _, pages := range values {
		sum += pages

		if pages < minValue {
			minValue = pages
		}
		if pages > maxValue {
			maxValue = pages
		}

		categoryCounts[getCategory(pages)]++
	}

	average := float64(sum) / float64(len(values))

	fmt.Println("\n    РЕЗУЛЬТАТИ ")
	fmt.Printf("Сума сторінок: %d\n", sum)
	fmt.Printf("Мінімум: %d сторінок\n", minValue)
	fmt.Printf("Максимум: %d сторінок\n", maxValue)
	fmt.Printf("Середнє: %.2f сторінок\n", average)

	fmt.Println("\n    КАТЕГОРІЇ КНИГ ")
	fmt.Printf("Короткі (20–150): %d\n", categoryCounts["Коротка"])
	fmt.Printf("Середні (151–400): %d\n", categoryCounts["Середня"])
	fmt.Printf("Великі (401–800): %d\n", categoryCounts["Велика"])
	fmt.Printf("Дуже великі (801–2000): %d\n",
		categoryCounts["Дуже велика"])

	loopRepeats := repeatsByLoops(values)
	mapRepeats := repeatsByMap(values)

	fmt.Println("\n    ПОВТОРИ: ВКЛАДЕНІ ЦИКЛИ ")
	if len(loopRepeats) == 0 {
		fmt.Println("Повторів немає.")
	} else {
		for value, count := range loopRepeats {
			fmt.Printf("%d сторінок — %d раз(и)\n", value, count)
		}
	}

	fmt.Println("\n    ПОВТОРИ: MAP ")
	if len(mapRepeats) == 0 {
		fmt.Println("Повторів немає.")
	} else {
		for value, count := range mapRepeats {
			fmt.Printf("%d сторінок — %d раз(и)\n", value, count)
		}
	}
	fmt.Println("\n    ПЕРЕВІРКА МЕЖ КАТЕГОРІЙ ")
	boundaries := []int{150, 151, 400, 401, 800, 801}

	for _, pages := range boundaries {
		fmt.Printf("%d сторінок -> %s\n", pages, getCategory(pages))
	}

	_, emptyErr := books.Generate(5, "")
	if emptyErr != nil {
		fmt.Println("\nПеревірка порожньої категорії: успішно, отримано помилку.")
	} else {
		fmt.Println("\nПОМИЛКА ПЕРЕВІРКИ: порожня категорія не відхилена.")
	}

	first, err1 := books.GenerateWithSeed(count, category, 42)
	second, err2 := books.GenerateWithSeed(count, category, 42)
	third, err3 := books.GenerateWithSeed(count, category, 43)

	fmt.Println("\n    ПЕРЕВІРКА SEED   ")

	if err1 != nil || err2 != nil || err3 != nil {
		fmt.Println("Не вдалося виконати перевірку seed.")
	} else {
		fmt.Println("Однаковий seed дає однакові дані:",
			reflect.DeepEqual(first, second))
		fmt.Println("Зміна seed змінює дані:",
			!reflect.DeepEqual(first, third))
	}

}
