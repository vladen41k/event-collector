# event-collector

Сервис принимает HTTP-события кликов и отправляет их в Kafka.

## Что делает сервис

- принимает события через `POST /v1/events`
- отдает статус сервиса через `GET /health`
- публикует полученные события в Kafka

## Требования

- Go 1.25+
- Kafka, доступная по адресу из `.env`

## Конфигурация

Локальная конфигурация хранится в `.env`:

```env
ENV=local
APP_NAME=event-collector
HTTP_ADDRESS=:8081
HTTP_TIMEOUT=5s
HTTP_IDLE_TIMEOUT=60s
KAFKA_ADDRESS=localhost:9092
KAFKA_TOPIC=clickstream.events
GRPC_ADDRESS=localhost:9090
GRPC_TIMEOUT=3s
```

## Запуск

```bash
make run
```

По умолчанию сервис поднимается на `http://localhost:8081`.

## Генерация OpenAPI-кода

Спецификация лежит в:

- `docs/api/openapi_v3.yaml`
- `docs/api/cfg.yaml`

Сгенерировать серверный код заново:

```bash
make oapi-generate
```

## HTTP API

### GET /health

Возвращает имя приложения:

```json
{"name":"event-collector"}
```

### POST /v1/events

Принимает событие.

Обязательные поля:

- `event_type`
- `session_id`
- `page_url`
- `timestamp`

Необязательные поля:

- `element_id`
- `metadata`

Пример запроса:

```bash
curl -i -X POST http://localhost:8081/v1/events \
  -H 'Content-Type: application/json' \
  -d '{
    "event_type": "button_click",
    "session_id": "sess-123",
    "page_url": "https://example.com/pricing",
    "element_id": "buy-button",
    "timestamp": "2026-05-16T12:30:00+03:00",
    "metadata": {
      "browser": "chrome",
      "source": "landing"
    }
  }'
```

Успешный ответ:

```http
HTTP/1.1 204 No Content
```

Ошибка валидации:

```json
{"error_message":"..."}
```

## Тесты

```bash
make test
```
