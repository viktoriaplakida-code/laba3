package analyzer

import (
	"reflect"
	"testing"
)

func TestBookDatasetTable(t *testing.T) {
	tests := []struct {
		name           string
		category       string
		pages          []PageCount
		wantCount      int
		wantSum        int
		wantMin        PageCount
		wantMax        PageCount
		wantAvg        float64
		wantCategories []CategoryCount
		wantRepeats    []PageRepeat
		wantError      bool
	}{
		{
			name:      "correct static data",
			category:  "Навчальна",
			pages:     []PageCount{150, 151, 400, 401, 800, 801, 2000, 150},
			wantCount: 8,
			wantSum:   4853,
			wantMin:   150,
			wantMax:   2000,
			wantAvg:   606.625,
			wantCategories: []CategoryCount{
				{Name: "Коротка", Range: "20–150", Count: 2},
				{Name: "Середня", Range: "151–400", Count: 2},
				{Name: "Велика", Range: "401–800", Count: 2},
				{Name: "Дуже велика", Range: "801–2000", Count: 2},
			},
			wantRepeats: []PageRepeat{{Pages: 150, Count: 2}},
		},
		{
			name:      "no repeats",
			category:  "Різна",
			pages:     []PageCount{20, 151, 401, 801, 2000},
			wantCount: 5,
			wantSum:   3373,
			wantMin:   20,
			wantMax:   2000,
			wantAvg:   674.6,
			wantCategories: []CategoryCount{
				{Name: "Коротка", Range: "20–150", Count: 1},
				{Name: "Середня", Range: "151–400", Count: 1},
				{Name: "Велика", Range: "401–800", Count: 1},
				{Name: "Дуже велика", Range: "801–2000", Count: 2},
			},
			wantRepeats: []PageRepeat{},
		},
		{
			name:      "too short",
			category:  "Тест",
			pages:     []PageCount{20, 30, 40, 50},
			wantError: true,
		},
		{
			name:      "out of range",
			category:  "Тест",
			pages:     []PageCount{20, 30, 40, 50, 2001},
			wantError: true,
		},
		{
			name:      "empty category",
			category:  "   ",
			pages:     []PageCount{20, 30, 40, 50, 60},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dataset, err := NewBookDataset(tt.category, tt.pages)
			if tt.wantError {
				if err == nil {
					t.Fatalf("очікувана помилка, отримано dataset=%v", dataset)
				}
				return
			}
			if err != nil {
				t.Fatalf("неочікувана помилка: %v", err)
			}

			result := dataset.Analyze()
			if result.Count != tt.wantCount || result.Sum != tt.wantSum ||
				result.Min != tt.wantMin || result.Max != tt.wantMax ||
				result.Average != tt.wantAvg {
				t.Errorf("результат=%+v, очікувано count=%d sum=%d min=%d max=%d avg=%v",
					result, tt.wantCount, tt.wantSum, tt.wantMin, tt.wantMax, tt.wantAvg)
			}
			if !reflect.DeepEqual(result.Categories, tt.wantCategories) {
				t.Errorf("категорії=%v, очікувано=%v", result.Categories, tt.wantCategories)
			}
			if !reflect.DeepEqual(result.Repeats, tt.wantRepeats) {
				t.Errorf("повтори=%v, очікувано=%v", result.Repeats, tt.wantRepeats)
			}
		})
	}
}
