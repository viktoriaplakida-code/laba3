package analyzer

import (
	"errors"
	"sort"
	"strings"
)

type PageCount int

type BookDataset struct {
	category string
	pages    []PageCount
}

type CategoryCount struct {
	Name  string
	Range string
	Count int
}

type PageRepeat struct {
	Pages PageCount
	Count int
}

type BookResult struct {
	Count      int
	Sum        int
	Min        PageCount
	Max        PageCount
	Average    float64
	Categories []CategoryCount
	Repeats    []PageRepeat
}

func NewBookDataset(category string, pages []PageCount) (BookDataset, error) {
	category = strings.TrimSpace(category)
	if category == "" {
		return BookDataset{}, errors.New("категорія не може бути порожньою")
	}
	if len([]rune(category)) > 100 {
		return BookDataset{}, errors.New("категорія не може перевищувати 100 символів")
	}
	if len(pages) < 5 || len(pages) > 100 {
		return BookDataset{}, errors.New("кількість значень має бути від 5 до 100")
	}
	for _, pagesCount := range pages {
		if pagesCount < 20 || pagesCount > 2000 {
			return BookDataset{}, errors.New("сторінки мають бути в межах 20–2000")
		}
	}
	return BookDataset{category: category, pages: pages}, nil
}

func (d BookDataset) Category() string {
	return d.category
}

func (d BookDataset) Analyze() BookResult {
	result := BookResult{
		Count:      len(d.pages),
		Categories: d.CategoryCounts(),
		Repeats:    d.RepeatedPages(),
	}
	if len(d.pages) == 0 {
		return result
	}

	result.Min = d.pages[0]
	result.Max = d.pages[0]
	for _, pages := range d.pages {
		result.Sum += int(pages)
		if pages < result.Min {
			result.Min = pages
		}
		if pages > result.Max {
			result.Max = pages
		}
	}
	result.Average = float64(result.Sum) / float64(result.Count)
	return result
}

func (d BookDataset) CategoryCounts() []CategoryCount {
	categories := []CategoryCount{
		{Name: "Коротка", Range: "20–150"},
		{Name: "Середня", Range: "151–400"},
		{Name: "Велика", Range: "401–800"},
		{Name: "Дуже велика", Range: "801–2000"},
	}
	for _, pages := range d.pages {
		switch {
		case pages <= 150:
			categories[0].Count++
		case pages <= 400:
			categories[1].Count++
		case pages <= 800:
			categories[2].Count++
		default:
			categories[3].Count++
		}
	}
	return categories
}

func (d BookDataset) RepeatedPages() []PageRepeat {
	counts := make(map[PageCount]int)
	for _, pages := range d.pages {
		counts[pages]++
	}

	values := make([]PageCount, 0)
	for pages, count := range counts {
		if count > 1 {
			values = append(values, pages)
		}
	}
	sort.Slice(values, func(i, j int) bool {
		return values[i] < values[j]
	})

	result := make([]PageRepeat, 0, len(values))
	for _, pages := range values {
		result = append(result, PageRepeat{Pages: pages, Count: counts[pages]})
	}
	return result
}
