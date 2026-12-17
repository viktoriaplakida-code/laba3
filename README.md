# Лабораторна робота №4 — Варіант 27: Книжковий каталог

Програма генерує або завантажує набори кількості сторінок книг, повторно
аналізує їх та зберігає JSON-набір або самодостатній HTML-звіт.

## Запуск

Потрібен Go 1.25 або новіший.

```powershell
go run . -- analyze --count 20 --subject "Фентезі"
go run . -- analyze --count 20 --subject "Фентезі" --seed 42
go run . -- analyze --mode online --count 20 --subject "Фентезі" --seed 42 --save dataset.json
go run . -- analyze --mode offline
go run . -- analyze --mode offline --input dataset.json --report report-offline.html
go run . -- compare --left before.json --right after.json --diff-output diff.json
go run . -- analyze --mode online --count 20 --subject "Фентезі" --report report-online.html
go run . -- help
go run . -- analyze -h
go run . -- version
```

`dataset.json` типово відноситься до поточного робочого каталогу. Типовий режим
online зберігається для сумісності з лабораторною №3.

## Режими і параметри

`online` викликає навчальний генератор. Прапорці `--count` і `--subject`
обов'язкові, допустима кількість — 5–100. `--seed` необов'язковий і
зберігається разом із набором; значення 0 відрізняється від відсутнього seed.
`--save` і `--report` можуть передаватися одночасно.

`offline` не викликає генератор і читає `dataset.json` або явний `--input`.
Прапорці `--count`, `--subject`, `--seed` і `--save` заборонені. Читання
обмежено 1 MiB, допускається лише один JSON-документ.

`compare` читає набори з `--left` і `--right`, порівнює жанр і значення
`values` за позиціями та створює JSON-результат у `--diff-output`. Позиції
нумеруються з 1; значення відсутньої позиції у diff записується як `null`.
Поле `equal` враховує і збіг жанру, і збіг усіх значень. Час отримання
набору не порівнюється.

Наявні вихідні файли не перезаписуються: використовується створення з
`O_EXCL`. Неповний файл невдалого запису видаляється.

## Формат JSON

Приклад полів:

```json
{
  "schema_version": 1,
  "variant": 27,
  "subject": "Фентезі",
  "count": 5,
  "values": [20, 150, 151, 400, 401],
  "units": "сторінок",
  "origin": {
    "generator": "навчальний генератор books",
    "retrieved_at": "2026-12-16T21:23:36+02:00"
  },
  "seed": 42
}
```

- `schema_version` перевіряється завантажувачем.
- `variant` має дорівнювати 27.
- `values` зберігаються у вихідному порядку разом із повторами.
- `count` дублює довжину масиву й перевіряється на збіг.
- `units` описує одиницю значень.
- `origin.retrieved_at` є обов'язковим RFC 3339 часом отримання набору.
- `origin.generator` фіксує походження даних; `seed` необов'язковий.

У офлайн-запуску час отримання не змінюється. Час створення HTML є окремою
метаданою поточного звіту.

## Структура коду

- `analyzer/analyzer.go` — предметна модель, категорії, повтори й аналіз.
- `analyzer/dataset.go` — строгий JSON-контракт, читання, обмеження і запис.
- `analyzer/report.go` — подання даних для шаблону.
- `analyzer/report.html` — локальний HTML-шаблон із вбудованим CSS.
- `main.go` — CLI, режими й коди завершення.

## Перевірка

```powershell
gofmt -l .
go test ./...
go vet ./...
go build -o analyzer.exe .
.\analyzer.exe analyze --mode offline --input dataset.json
echo $LASTEXITCODE
```
