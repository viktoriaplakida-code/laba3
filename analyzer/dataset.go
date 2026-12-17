package analyzer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	SchemaVersion   = 1
	VariantID       = 27
	MaxDatasetBytes = 1048576
)

type DatasetOrigin struct {
	Generator   string `json:"generator"`
	RetrievedAt string `json:"retrieved_at"`
}

type Dataset struct {
	SchemaVersion int           `json:"schema_version"`
	Variant       int           `json:"variant"`
	Subject       string        `json:"subject"`
	Count         int           `json:"count"`
	Values        []int         `json:"values"`
	Units         string        `json:"units"`
	Origin        DatasetOrigin `json:"origin"`
	Seed          *int64        `json:"seed,omitempty"`
}

func NewDataset(subject string, values []int, retrievedAt, generator string, seed *int64) *Dataset {
	copyValues := append([]int(nil), values...)
	return &Dataset{
		SchemaVersion: SchemaVersion,
		Variant:       VariantID,
		Subject:       subject,
		Count:         len(values),
		Values:        copyValues,
		Units:         "сторінок",
		Origin: DatasetOrigin{
			Generator:   generator,
			RetrievedAt: retrievedAt,
		},
		Seed: seed,
	}
}

func ValidateDataset(data *Dataset) error {
	if data == nil {
		return errors.New("дані відсутні")
	}
	if data.SchemaVersion != SchemaVersion {
		return fmt.Errorf("непідтримувана версія схеми: %d", data.SchemaVersion)
	}
	if data.Variant != VariantID {
		return fmt.Errorf("чужий ідентифікатор варіанта: %d", data.Variant)
	}
	data.Subject = strings.TrimSpace(data.Subject)
	if data.Subject == "" {
		return errors.New("subject не може бути порожнім")
	}
	if utf8.RuneCountInString(data.Subject) > 100 {
		return errors.New("subject не може бути довшим за 100 символів")
	}
	if data.Units != "сторінок" {
		return errors.New("units має дорівнювати \"сторінок\"")
	}
	if len(data.Values) < 5 || len(data.Values) > 100 {
		return errors.New("кількість значень має бути від 5 до 100")
	}
	if data.Count != len(data.Values) {
		return errors.New("count не відповідає кількості values")
	}
	if data.Origin.Generator == "" {
		return errors.New("origin.generator не може бути порожнім")
	}
	if _, err := time.Parse(time.RFC3339, data.Origin.RetrievedAt); err != nil {
		return fmt.Errorf("некоректний origin.retrieved_at: %w", err)
	}
	for _, value := range data.Values {
		if value < MinPages || value > MaxPages {
			return errors.New("кількість сторінок має бути в межах 20–2000")
		}
	}
	return nil
}

func EncodeDataset(data *Dataset) ([]byte, error) {
	if err := ValidateDataset(data); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func ReadDatasetFile(path string) (*Dataset, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	limited := io.LimitReader(file, MaxDatasetBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if len(raw) > MaxDatasetBytes {
		return nil, errors.New("розмір JSON перевищує 1 MiB")
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, errors.New("JSON-файл порожній")
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var data Dataset
	if err := decoder.Decode(&data); err != nil {
		return nil, fmt.Errorf("не вдалося декодувати JSON: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, errors.New("JSON містить другий документ")
		}
		return nil, fmt.Errorf("після JSON знайдено сторонній текст: %w", err)
	}
	if err := ValidateDataset(&data); err != nil {
		return nil, err
	}
	return &data, nil
}

func WriteNewFile(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		closeErr := file.Close()
		removeErr := os.Remove(path)
		if removeErr != nil {
			return fmt.Errorf("%w; не вдалося прибрати неповний файл: %v", err, removeErr)
		}
		if closeErr != nil {
			return fmt.Errorf("%w; помилка закриття: %v", err, closeErr)
		}
		return err
	}
	if err := file.Close(); err != nil {
		removeErr := os.Remove(path)
		if removeErr != nil {
			return fmt.Errorf("помилка закриття: %w; не вдалося прибрати неповний файл: %v", err, removeErr)
		}
		return err
	}
	return nil
}
