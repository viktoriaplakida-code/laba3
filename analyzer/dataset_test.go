package analyzer

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDatasetRoundTrip(t *testing.T) {
	seed := int64(0)
	data := NewDataset("Фентезі", []int{20, 150, 151, 400, 401}, "2026-12-16T21:23:36+02:00", "навчальний генератор books", &seed)
	encoded, err := EncodeDataset(data)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "dataset.json")
	if err := os.WriteFile(path, encoded, 0644); err != nil {
		t.Fatal(err)
	}
	loaded, err := ReadDatasetFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Seed == nil || *loaded.Seed != 0 {
		t.Fatalf("seed 0 не збережено явно: %#v", loaded.Seed)
	}
	if !equalInts(loaded.Values, data.Values) {
		t.Fatalf("значення змінено: %v", loaded.Values)
	}
}

func TestReadDatasetRejectsExtraDocumentAndUnknownField(t *testing.T) {
	dir := t.TempDir()
	tests := []string{
		`{"schema_version":1} {"schema_version":1}`,
		`{"schema_version":1,"unknown":true}`,
		``,
	}
	for i, text := range tests {
		path := filepath.Join(dir, "bad-"+string(rune('a'+i))+".json")
		if err := os.WriteFile(path, []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadDatasetFile(path); err == nil {
			t.Fatalf("очікувалась помилка для %q", text)
		}
	}
}

func TestWriteNewFileAndSizeLimit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "new.json")
	if err := WriteNewFile(path, []byte("{}")); err != nil {
		t.Fatal(err)
	}
	if err := WriteNewFile(path, []byte("changed")); err == nil {
		t.Fatal("наявний файл не повинен перезаписуватись")
	}
	if got, _ := os.ReadFile(path); string(got) != "{}" {
		t.Fatalf("наявний файл змінено: %s", got)
	}

	large := filepath.Join(dir, "large.json")
	if err := os.WriteFile(large, bytes.Repeat([]byte(" "), MaxDatasetBytes+1), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadDatasetFile(large); err == nil || !strings.Contains(err.Error(), "1 MiB") {
		t.Fatalf("очікуване відхилення розміру, отримано: %v", err)
	}
}

func TestRenderReportEscapesSubjectAndHasNoScriptElement(t *testing.T) {
	data := NewDataset("<script>document.title='НЕБЕЗПЕЧНО'</script> & <b>Тест</b>", []int{20, 20, 150, 151, 400}, "2026-12-16T21:23:36+02:00", "навчальний генератор", nil)
	dataset, err := NewBookDataset(data.Subject, data.Values)
	if err != nil {
		t.Fatal(err)
	}
	report, err := dataset.Analyze()
	if err != nil {
		t.Fatal(err)
	}
	rendered, err := RenderReport(data, report, "online", time.Date(2026, 12, 16, 22, 0, 0, 0, time.FixedZone("UTC+2", 7200)))
	if err != nil {
		t.Fatal(err)
	}
	html := string(rendered)
	if strings.Contains(html, "<script") {
		t.Fatal("звіт містить небезпечний script-елемент")
	}
	if !strings.Contains(html, "&lt;script&gt;document.title=&#39;НЕБЕЗПЕЧНО&#39;&lt;/script&gt;") {
		t.Fatalf("предметний текст не екрановано: %s", html)
	}
	if strings.Contains(html, "<b>Тест</b>") {
		t.Fatal("екранований текст перетворено на розмітку")
	}
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
