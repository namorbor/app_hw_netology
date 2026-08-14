# URL Shortener

Сервис сокращения URL на Go. Домашнее задание по теме «Unit-тестирование в Go».

Принимает длинный URL, возвращает короткий идентификатор (8 символов), и выполняет
обратное преобразование — редирект на оригинальный адрес. Данные хранятся в памяти (map).

## Требования

- Go >= 1.18

## Запуск

```bash
go run .
```

Сервер поднимается на `http://localhost:8080`.

## Эндпоинты

### POST /shorten — сократить URL

```bash
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/very/long/path"}'
```

Ответ:

```json
{"short_url":"dO9AZRkb","original_url":"https://example.com/very/long/path"}
```

Ошибки:
- `400` — некорректный JSON или невалидный URL (принимаются только http/https).

### GET /{short_url} — переход по короткой ссылке

```bash
curl -i http://localhost:8080/dO9AZRkb
```

- `302` — редирект на оригинальный URL;
- `404` — короткий идентификатор не найден.

## Тесты

```bash
go test -v ./...
```

Unit-тесты бизнес-логики написаны в table-driven стиле (`shortener_test.go`),
HTTP-обработчики покрыты тестами через `httptest` (`handlers_test.go`).

Проверка покрытия:

```bash
go test -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

Результат:

```
coverage: 85.7% of statements
```

## Структура проекта

```
urlshortener/
├── main.go            // HTTP-сервер и маршруты
├── shortener.go       // Бизнес-логика сокращения URL
├── shortener_test.go  // Unit-тесты бизнес-логики
└── handlers_test.go   // Тесты HTTP-обработчиков
```
