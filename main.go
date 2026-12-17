package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/books"
	"github.com/viktoriaplakida-code/laba3/analyzer"
)

const (
	appName = "Книжковий каталог"
	version = "lab-04"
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
	case "compare":
		return runCompare(args[1:], stdout, stderr)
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
	fmt.Fprintf(w, "%s — Варіант 27: Книжковий каталог\n", appName)
	fmt.Fprintln(w, "Підкоманди:")
	fmt.Fprintln(w, "  analyze  проаналізувати кількість сторінок книг")
	fmt.Fprintln(w, "  compare  порівняти два JSON-набори")
	fmt.Fprintln(w, "  help     показати довідку")
	fmt.Fprintln(w, "  version  показати версію")
	fmt.Fprintln(w, "\nВикористання:")
	fmt.Fprintln(w, "  go run . -- analyze --count 20 --subject \"Фентезі\"")
	fmt.Fprintln(w, "  go run . -- analyze --mode online --count 20 --subject \"Фентезі\" --seed 42 --save dataset.json")
	fmt.Fprintln(w, "  go run . -- analyze --mode offline")
	fmt.Fprintln(w, "  go run . -- analyze --mode offline --input dataset.json --report report-offline.html")
	fmt.Fprintln(w, "  go run . -- compare --left before.json --right after.json --diff-output diff.json")
	fmt.Fprintln(w, "\nРежими:")
	fmt.Fprintln(w, "  online   викликає генератор (типово)")
	fmt.Fprintln(w, "  offline  читає лише JSON-файл; типовий шлях dataset.json")
	fmt.Fprintln(w, "\nУ режимі offline заборонено --count, --subject, --seed і --save.")
}

type datasetChange struct {
	Index  int  `json:"index"`
	Before *int `json:"before"`
	After  *int `json:"after"`
}

type datasetDiff struct {
	Equal       bool            `json:"equal"`
	SameSubject bool            `json:"same_subject"`
	Changes     []datasetChange `json:"changes"`
}

func runCompare(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("compare", flag.ContinueOnError)
	fs.SetOutput(stderr)
	leftPath := ""
	rightPath := ""
	diffOutput := ""
	fs.StringVar(&leftPath, "left", "", "лівий JSON-набір")
	fs.StringVar(&rightPath, "right", "", "правий JSON-набір")
	fs.StringVar(&diffOutput, "diff-output", "", "шлях нового JSON-файла з результатом")
	fs.Usage = func() {
		printHelp(stdout)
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
	for _, required := range []struct {
		name  string
		value string
	}{
		{name: "left", value: leftPath},
		{name: "right", value: rightPath},
		{name: "diff-output", value: diffOutput},
	} {
		if strings.TrimSpace(required.value) == "" {
			fmt.Fprintf(stderr, "Помилка: обов'язковий прапорець --%s не передано або він порожній.\n", required.name)
			return 2
		}
	}

	left, err := analyzer.ReadDatasetFile(leftPath)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка читання набору %q: %v\n", leftPath, err)
		return 1
	}
	right, err := analyzer.ReadDatasetFile(rightPath)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка читання набору %q: %v\n", rightPath, err)
		return 1
	}

	result := compareDatasets(left, right)
	raw, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Fprintf(stderr, "Помилка підготовки JSON: %v\n", err)
		return 1
	}
	raw = append(raw, '\n')
	if err := analyzer.WriteNewFile(diffOutput, raw); err != nil {
		fmt.Fprintf(stderr, "Помилка запису JSON %q: %v\n", diffOutput, err)
		return 1
	}
	fmt.Fprintf(stdout, "Результат порівняння збережено: %s\n", diffOutput)
	return 0
}

func compareDatasets(left, right *analyzer.Dataset) datasetDiff {
	changes := make([]datasetChange, 0)
	count := len(left.Values)
	if len(right.Values) > count {
		count = len(right.Values)
	}
	for i := 0; i < count; i++ {
		change := datasetChange{Index: i + 1}
		if i < len(left.Values) {
			value := left.Values[i]
			change.Before = &value
		}
		if i < len(right.Values) {
			value := right.Values[i]
			change.After = &value
		}
		if change.Before == nil || change.After == nil || *change.Before != *change.After {
			changes = append(changes, change)
		}
	}
	sameSubject := left.Subject == right.Subject
	return datasetDiff{
		Equal:       sameSubject && len(changes) == 0,
		SameSubject: sameSubject,
		Changes:     changes,
	}
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)
	mode := "online"
	count := 0
	subject := ""
	seed := int64(0)
	hasSeed := false
	savePath := ""
	inputPath := "dataset.json"
	reportPath := ""

	fs.StringVar(&mode, "mode", "online", "режим: online або offline")
	fs.IntVar(&count, "count", 0, "кількість книг від 5 до 100")
	fs.StringVar(&subject, "subject", "", "жанр книг")
	fs.StringVar(&savePath, "save", "", "шлях нового JSON-файла")
	fs.StringVar(&inputPath, "input", "dataset.json", "вхідний JSON-файл")
	fs.StringVar(&reportPath, "report", "", "шлях нового HTML-звіту")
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
		printHelp(stdout)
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

	explicit := make(map[string]bool)
	countSet := false
	subjectSet := false
	fs.Visit(func(f *flag.Flag) {
		explicit[f.Name] = true
		if f.Name == "count" {
			countSet = true
		}
		if f.Name == "subject" {
			subjectSet = true
		}
	})
	if explicit["seed"] {
		hasSeed = true
	}
	mode = strings.TrimSpace(mode)
	if mode != "online" && mode != "offline" {
		fmt.Fprintf(stderr, "Помилка: невідомий режим %q; очікується online або offline.\n", mode)
		return 2
	}
	if explicit["save"] && strings.TrimSpace(savePath) == "" {
		fmt.Fprintln(stderr, "Помилка: --save не може бути порожнім.")
		return 2
	}
	if explicit["input"] && strings.TrimSpace(inputPath) == "" {
		fmt.Fprintln(stderr, "Помилка: --input не може бути порожнім.")
		return 2
	}
	if explicit["report"] && strings.TrimSpace(reportPath) == "" {
		fmt.Fprintln(stderr, "Помилка: --report не може бути порожнім.")
		return 2
	}
	if mode == "offline" {
		for _, name := range []string{"count", "subject", "seed", "save"} {
			if explicit[name] {
				fmt.Fprintf(stderr, "Помилка: прапорець --%s заборонено в режимі offline.\n", name)
				return 2
			}
		}
	} else {
		if !countSet {
			fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --count не передано.")
			return 2
		}
		if !subjectSet {
			fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --subject не передано.")
			return 2
		}
	}

	if explicit["save"] && explicit["report"] {
		same, err := pathsEqual(savePath, reportPath)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка перевірки шляхів: %v\n", err)
			return 2
		}
		if same {
			fmt.Fprintln(stderr, "Помилка: --save і --report повинні вказувати різні файли.")
			return 2
		}
	}
	if mode == "offline" && explicit["report"] {
		same, err := pathsEqual(inputPath, reportPath)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка перевірки шляхів: %v\n", err)
			return 2
		}
		if same {
			fmt.Fprintln(stderr, "Помилка: --input і --report повинні вказувати різні файли.")
			return 2
		}
	}

	var dataset *analyzer.BookDataset
	var data *analyzer.Dataset
	if mode == "offline" {
		path := inputPath
		var err error
		data, err = analyzer.ReadDatasetFile(path)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка читання даних: %v\n", err)
			return 1
		}
		dataset, err = analyzer.NewBookDataset(data.Subject, data.Values)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка даних: %v\n", err)
			return 1
		}
	} else {
		if count < 5 || count > 100 {
			fmt.Fprintln(stderr, "Помилка: --count має бути від 5 до 100.")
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

		var values []int
		var err error
		if hasSeed {
			values, err = books.GenerateWithSeed(count, subject, seed)
		} else {
			values, err = books.Generate(count, subject)
		}
		if err != nil {
			fmt.Fprintf(stderr, "Помилка генерації: %v\n", err)
			return 1
		}
		dataset, err = analyzer.NewBookDataset(subject, values)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка даних: %v\n", err)
			return 1
		}
		retrievedAt := time.Now().Format(time.RFC3339)
		data = analyzer.NewDataset(subject, values, retrievedAt, "навчальний генератор books", seedPtr(hasSeed, seed))
	}

	report, err := dataset.Analyze()
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу: %v\n", err)
		return 1
	}

	var jsonBytes []byte
	if explicit["save"] {
		jsonBytes, err = analyzer.EncodeDataset(data)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка підготовки JSON: %v\n", err)
			return 1
		}
	}

	var htmlBytes []byte
	if explicit["report"] {
		htmlBytes, err = analyzer.RenderReport(data, report, mode, time.Now())
		if err != nil {
			fmt.Fprintf(stderr, "Помилка підготовки HTML: %v\n", err)
			return 1
		}
	}

	if explicit["save"] {
		err = analyzer.WriteNewFile(savePath, jsonBytes)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка запису JSON %q: %v\n", savePath, err)
			return 1
		}
		fmt.Fprintf(stdout, "JSON-набір збережено: %s\n", savePath)
	}

	if explicit["report"] {
		err = analyzer.WriteNewFile(reportPath, htmlBytes)
		if err != nil {
			if explicit["save"] {
				fmt.Fprintf(stderr, "JSON-файл уже створено: %s\n", savePath)
			}
			fmt.Fprintf(stderr, "Помилка запису HTML %q: %v\n", reportPath, err)
			return 1
		}
		fmt.Fprintf(stdout, "HTML-звіт збережено: %s\n", reportPath)
	}

	printReport(stdout, data.Subject, report)
	return 0
}

func pathsEqual(a, b string) (bool, error) {
	aa, err := filepath.Abs(filepath.Clean(a))
	if err != nil {
		return false, err
	}
	bb, err := filepath.Abs(filepath.Clean(b))
	if err != nil {
		return false, err
	}
	return strings.EqualFold(aa, bb), nil
}

func seedPtr(hasSeed bool, seed int64) *int64 {
	if !hasSeed {
		return nil
	}
	value := seed
	return &value
}

func parseSeed(value string) (int64, error) {
	seed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("значення seed має бути цілим числом")
	}
	return seed, nil
}

func printReport(w io.Writer, subject string, report analyzer.BookReport) {
	fmt.Fprintf(w, "Жанр книг: %s\n", subject)
	fmt.Fprintf(w, "Кількість книг: %d\n", report.Count)
	fmt.Fprintln(w, "Кількість сторінок кожної книги:")
	for i, pages := range report.Pages {
		fmt.Fprintf(w, "Книга №%d: %d сторінок (%s)\n", i+1, pages, analyzer.CategoryName(pages))
	}
	fmt.Fprintf(w, "\nСума сторінок: %d\n", report.Sum)
	fmt.Fprintf(w, "Мінімум: %d сторінок\n", report.Min)
	fmt.Fprintf(w, "Максимум: %d сторінок\n", report.Max)
	fmt.Fprintf(w, "Середнє: %.2f сторінок\n", report.Average)
	fmt.Fprintln(w, "\nКАТЕГОРІЇ КНИГ")
	for _, category := range report.Categories {
		fmt.Fprintf(w, "%s (%s): %d\n", category.Name, category.Range, category.Count)
	}
	fmt.Fprintln(w, "\nПОВТОРИ")
	if len(report.Repeats) == 0 {
		fmt.Fprintln(w, "Повторів немає.")
	} else {
		for _, repeat := range report.Repeats {
			fmt.Fprintf(w, "%d сторінок — %d раз(и)\n", repeat.Pages, repeat.Count)
		}
	}
	fmt.Fprintln(w, "\nПЕРЕВІРКА МЕЖ КАТЕГОРІЙ")
	for _, pages := range []int{150, 151, 400, 401, 800, 801} {
		fmt.Fprintf(w, "%d сторінок -> %s\n", pages, analyzer.CategoryName(pages))
	}
}
