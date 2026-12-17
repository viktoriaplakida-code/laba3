package analyzer

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io"
	"time"
)

//go:embed report.html
var reportFiles embed.FS

type ReportView struct {
	Title       string
	Variant     int
	Subject     string
	Mode        string
	Origin      string
	RetrievedAt string
	CreatedAt   string
	Units       string
	Count       int
	Sum         int
	Min         int
	Max         int
	Average     float64
	Pages       []int
	Categories  []CategoryCount
	Repeats     []RepeatCount
	HasRepeats  bool
}

func RenderReport(data *Dataset, report BookReport, mode string, createdAt time.Time) ([]byte, error) {
	if err := ValidateDataset(data); err != nil {
		return nil, err
	}
	view := ReportView{
		Title:       "Звіт про книжковий каталог",
		Variant:     data.Variant,
		Subject:     data.Subject,
		Mode:        mode,
		Origin:      data.Origin.Generator,
		RetrievedAt: data.Origin.RetrievedAt,
		CreatedAt:   createdAt.Format(time.RFC3339),
		Units:       data.Units,
		Count:       report.Count,
		Sum:         report.Sum,
		Min:         report.Min,
		Max:         report.Max,
		Average:     report.Average,
		Pages:       append([]int(nil), report.Pages...),
		Categories:  append([]CategoryCount(nil), report.Categories...),
		Repeats:     append([]RepeatCount(nil), report.Repeats...),
		HasRepeats:  len(report.Repeats) > 0,
	}
	raw, err := reportFiles.ReadFile("report.html")
	if err != nil {
		return nil, fmt.Errorf("не вдалося прочитати шаблон: %w", err)
	}
	funcs := template.FuncMap{
		"addOne":       func(index int) int { return index + 1 },
		"categoryName": CategoryName,
	}
	tmpl, err := template.New("report").Funcs(funcs).Option("missingkey=error").Parse(string(raw))
	if err != nil {
		return nil, fmt.Errorf("пошкоджений шаблон HTML: %w", err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, view); err != nil {
		return nil, fmt.Errorf("не вдалося сформувати HTML: %w", err)
	}
	return buf.Bytes(), nil
}

func RenderReportTo(w io.Writer, data *Dataset, report BookReport, mode string, createdAt time.Time) error {
	bytes, err := RenderReport(data, report, mode, createdAt)
	if err != nil {
		return err
	}
	_, err = w.Write(bytes)
	return err
}
