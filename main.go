package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/goldprice"
	"github.com/viktoriaplakida-code/laba3/analyzer"
)

const (
	appName = "gold-price-analyzer"
	version = "1.0.0"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		printHelp(stdout)
		return 2
	}

	switch args[0] {
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr)
	case "help":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "Помилка: підкоманда help не приймає параметри.")
			return 2
		}
		printHelp(stdout)
		return 0
	case "version":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "Помилка: підкоманда version не приймає параметри.")
			return 2
		}
		fmt.Fprintln(stdout, appName+" "+version)
		return 0
	default:
		fmt.Fprintf(stderr, "Помилка: невідома підкоманда %q.\n", args[0])
		return 2
	}
}

func printHelp(w io.Writer) {
	fmt.Fprintf(w, "%s — Варіант 14: Ціна грама золота\n", appName)
	fmt.Fprintln(w, "Підкоманди:")
	fmt.Fprintln(w, "  analyze  проаналізувати ціну золота")
	fmt.Fprintln(w, "  help     показати довідку")
	fmt.Fprintln(w, "  version  показати версію")
	fmt.Fprintln(w, "\nВикористання:")
	fmt.Fprintln(w, "  go run . -- analyze --count 20 --subject \"2025\"")
	fmt.Fprintln(w, "  go run . -- analyze --count 20 --subject \"2025\" --seed 42")
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)
	count := 0
	subject := ""
	seed := int64(0)
	hasSeed := false

	fs.IntVar(&count, "count", 0, "кількість значень від 5 до 100")
	fs.StringVar(&subject, "subject", "", "рік аналізу")
	fs.Func("seed", "seed для відтворюваної генерації", func(value string) error {
		var err error
		seed, err = parseSeed(value)
		if err != nil {
			return err
		}
		hasSeed = true
		return nil
	})
	fs.Usage = func() {
		fmt.Fprintln(stdout, "Використання:")
		fmt.Fprintln(stdout, "  analyze --count <5-100> --subject <рік> [--seed <число>]")
		fmt.Fprintln(stdout, "\nПараметри:")
		fmt.Fprintln(stdout, "  --count   кількість значень від 5 до 100")
		fmt.Fprintln(stdout, "  --subject рік аналізу")
		fmt.Fprintln(stdout, "  --seed    необов'язковий seed")
	}

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		fmt.Fprintln(stderr, "Помилка: неправильні аргументи або прапорець.")
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "Помилка: зайві аргументи: %q.\n", strings.Join(fs.Args(), " "))
		return 2
	}

	countSet := false
	subjectSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "count" {
			countSet = true
		}
		if f.Name == "subject" {
			subjectSet = true
		}
	})
	if !countSet {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --count не передано.")
		return 2
	}
	if count < 5 || count > 100 {
		fmt.Fprintln(stderr, "Помилка: --count має бути від 5 до 100.")
		return 2
	}
	if !subjectSet {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --subject не передано.")
		return 2
	}
	subject = strings.TrimSpace(subject)
	if subject == "" {
		fmt.Fprintln(stderr, "Помилка: --subject не може бути порожнім.")
		return 2
	}
	if utf8.RuneCountInString(subject) > 100 {
		fmt.Fprintln(stderr, "Помилка: --subject не може бути довшим за 100 символів.")
		return 2
	}

	var values []float64
	var err error
	if hasSeed {
		values, err = goldprice.GenerateWithSeed(count, subject, seed)
	} else {
		values, err = goldprice.Generate(count, subject)
	}
	if err != nil {
		fmt.Fprintf(stderr, "Помилка генерації: %v\n", err)
		return 2
	}

	dataset, err := analyzer.NewGoldPriceSeries(subject, values)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка даних: %v\n", err)
		return 3
	}
	report, err := dataset.CalculateStatistics()
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу: %v\n", err)
		return 3
	}
	categories, err := dataset.CalculateCategories()
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу: %v\n", err)
		return 3
	}
	printReport(stdout, subject, dataset, report, categories)
	return 0
}

func parseSeed(value string) (int64, error) {
	seed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("значення seed має бути цілим числом")
	}
	return seed, nil
}

func printReport(w io.Writer, subject string, dataset analyzer.GoldPriceSeries, report analyzer.Statistics, categories []analyzer.Category) {
	fmt.Fprintf(w, "\nЦіна грама золота за рік %q: [", subject)
	for i, price := range dataset.Prices {
		if i > 0 {
			fmt.Fprint(w, ", ")
		}
		fmt.Fprintf(w, "%.2f", price)
	}
	fmt.Fprintln(w, "] PLN")
	fmt.Fprintf(w, "Кількість спостережень: %d\n", report.Count)
	fmt.Fprintf(w, "Сума: %.2f PLN\n", report.Sum)
	fmt.Fprintf(w, "Мінімальна ціна: %.2f PLN\n", report.Min)
	fmt.Fprintf(w, "Максимальна ціна: %.2f PLN\n", report.Max)
	fmt.Fprintf(w, "Середня ціна: %.2f PLN\n", report.Average)
	fmt.Fprintln(w, "Кількість значень за категоріями:")
	for _, category := range categories {
		fmt.Fprintf(w, "  %s: %d\n", category.Name, category.Count)
	}
	fmt.Fprintln(w, "\nПовтори:")
	repeats := dataset.CalculateRepeats()
	if len(repeats) == 0 {
		fmt.Fprintln(w, "  повторів немає")
	} else {
		for _, repeat := range repeats {
			fmt.Fprintf(w, "  %.2f PLN — %d появ(и)\n", repeat.Price, repeat.Frequency)
		}
	}
}
