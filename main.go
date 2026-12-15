package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/books"
	"github.com/viktoriaplakida-code/laba3/analyzer"
)

const programName = "bookcatalog"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		printHelp(stdout)
		return 0
	}

	switch args[0] {
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "Помилка: підкоманда help не приймає параметрів")
			return 2
		}
		printHelp(stdout)
		return 0
	case "version":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "Помилка: підкоманда version не приймає параметрів")
			return 2
		}
		fmt.Fprintln(stdout, "bookcatalog 1.0")
		return 0
	default:
		fmt.Fprintf(stderr, "Помилка: невідома підкоманда %q\n", args[0])
		return 2
	}
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		printAnalyzeHelp(stdout)
		return 0
	}

	flags := flag.NewFlagSet("analyze", flag.ContinueOnError)
	flags.SetOutput(stderr)

	count := 0
	subject := ""
	seed := int64(0)
	flags.IntVar(&count, "count", 0, "кількість книг (5-100)")
	flags.StringVar(&subject, "subject", "", "категорія книг")
	flags.Int64Var(&seed, "seed", 0, "seed для відтворюваної генерації")

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		fmt.Fprintln(stderr, "Помилка аргументів")
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(stderr, "Помилка: зайві аргументи")
		return 2
	}

	countPassed := false
	subjectPassed := false
	seedPassed := false
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "count":
			countPassed = true
		case "subject":
			subjectPassed = true
		case "seed":
			seedPassed = true
		}
	})
	if !countPassed {
		fmt.Fprintln(stderr, "Помилка: прапорець --count є обов'язковим")
		return 2
	}
	if count < 5 || count > 100 {
		fmt.Fprintln(stderr, "Помилка: --count має бути цілим числом від 5 до 100")
		return 2
	}

	subject = strings.TrimSpace(subject)
	if !subjectPassed {
		fmt.Fprintln(stderr, "Помилка: прапорець --subject є обов'язковим")
		return 2
	}
	if subject == "" {
		fmt.Fprintln(stderr, "Помилка: --subject не може бути порожнім")
		return 2
	}
	if len([]rune(subject)) > 100 {
		fmt.Fprintln(stderr, "Помилка: --subject не може перевищувати 100 символів")
		return 2
	}

	var values []int
	var err error
	if seedPassed {
		values, err = books.GenerateWithSeed(count, subject, seed)
	} else {
		values, err = books.Generate(count, subject)
	}
	if err != nil {
		fmt.Fprintf(stderr, "Помилка генерації: %v\n", err)
		return 3
	}
	if len(values) != count {
		fmt.Fprintln(stderr, "Помилка отримання даних: генератор повернув неправильну кількість значень")
		return 3
	}

	pages := make([]analyzer.PageCount, len(values))
	for i, value := range values {
		pages[i] = analyzer.PageCount(value)
	}
	dataset, err := analyzer.NewBookDataset(subject, pages)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка даних: %v\n", err)
		return 3
	}

	result := dataset.Analyze()
	printResult(stdout, dataset, result)
	return 0
}

func printHelp(w io.Writer) {
	fmt.Fprintf(w, "%s — Книжковий каталог\n", programName)
	fmt.Fprintln(w, "Лабораторна №3. Варіант №27 — Книжковий каталог")
	fmt.Fprintln(w, "Наскрізний предмет: Аналіз кількості сторінок книг")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Запуск через go run:")
	fmt.Fprintln(w, "  go run . -- help")
	fmt.Fprintln(w, "  go run . -- analyze --count 20 --subject \"Коротка\"")
	fmt.Fprintln(w, "  go run . -- version")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Команди:")
	fmt.Fprintln(w, "  analyze --count 20 --subject \"Коротка\" [--seed 42]")
	fmt.Fprintln(w, "  help")
	fmt.Fprintln(w, "  version")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Параметри analyze:")
	fmt.Fprintln(w, "  --count  кількість книг від 5 до 100")
	fmt.Fprintln(w, "  --subject непорожня назва категорії до 100 символів")
	fmt.Fprintln(w, "  --seed необов'язкове цілочислове seed")
}

func printAnalyzeHelp(w io.Writer) {
	fmt.Fprintln(w, "Команда: analyze")
	fmt.Fprintln(w, "Призначення: аналіз кількості сторінок книг")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Обов'язкові параметри:")
	fmt.Fprintln(w, "  --count  кількість книг від 5 до 100")
	fmt.Fprintln(w, "  --subject непорожня назва категорії до 100 символів")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Необов'язковий параметр:")
	fmt.Fprintln(w, "  --seed цілочислове seed")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Приклад:")
	fmt.Fprintln(w, "  go run . -- analyze --count 20 --subject \"Вінниця\"")
}

func printResult(w io.Writer, dataset analyzer.BookDataset, result analyzer.BookResult) {
	fmt.Fprintf(w, "Книжкова категорія: %s\n", dataset.Category())
	fmt.Fprintf(w, "Кількість книг: %d\n", result.Count)
	fmt.Fprintf(w, "Сума сторінок: %d\n", result.Sum)
	fmt.Fprintf(w, "Мінімум: %d сторінок\n", result.Min)
	fmt.Fprintf(w, "Максимум: %d сторінок\n", result.Max)
	fmt.Fprintf(w, "Середнє: %.2f сторінок\n", result.Average)

	fmt.Fprintln(w, "\nКАТЕГОРІЇ КНИГ")
	for _, category := range result.Categories {
		fmt.Fprintf(w, "%s (%s): %d\n", category.Name, category.Range, category.Count)
	}

	fmt.Fprintln(w, "\nПОВТОРЮВАНІ ЗНАЧЕННЯ")
	if len(result.Repeats) == 0 {
		fmt.Fprintln(w, "Повторів немає.")
	} else {
		for _, repeat := range result.Repeats {
			fmt.Fprintf(w, "%d сторінок — %d раз(и)\n", repeat.Pages, repeat.Count)
		}
	}
}
