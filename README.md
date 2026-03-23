# Room Booking Service

Backend сервис бронирования переговорок

## Quick Start

### 1. Запуск всего проекта

```bash
docker-compose up --build
```

API будет доступен на `http://localhost:8080`.

Проверка:

```bash
curl -i http://localhost:8080/_info
```

Ожидается `200 OK`.

### 2. Swagger

- UI: `http://localhost:8080/swagger`
- OpenAPI: `http://localhost:8080/api.yaml`

Генерация OpenAPI из аннотаций:

```bash
make swagger-gen
```

`/api.yaml` сначала отдает `docs/swagger/swagger.yaml`, при отсутствии использует fallback `api.yaml` в корне.

## API Summary

Источник: [`api.yaml`](./api.yaml).

### Public endpoints

- `POST /dummyLogin`
- `POST /register` (bonus)
- `POST /login` (bonus)
- `GET /_info`
- `GET /swagger`
- `GET /api.yaml`

### Protected endpoints

#### Admin
- `POST /rooms/create`
- `POST /rooms/{roomId}/schedule/create`
- `GET /bookings/list`

#### User
- `POST /bookings/create`
- `GET /bookings/my`
- `POST /bookings/{bookingId}/cancel`

#### Admin + User
- `GET /rooms/list`
- `GET /rooms/{roomId}/slots/list?date=YYYY-MM-DD`

## Auth

JWT обязателен для защищенных эндпоинтов.

`/dummyLogin` выдает токен с фиксированным `user_id` по роли:

- admin: `00000000-0000-0000-0000-000000000001`
- user: `00000000-0000-0000-0000-000000000002`

Заголовок:

```http
Authorization: Bearer <token>
```

## Business Rules

- Один слот может иметь только одну активную бронь
- Админ не может создавать бронь
- Отмена брони идемпотентна
- Нельзя бронировать слот в прошлом
- `/bookings/my` возвращает только будущие слоты
- Если у переговорки нет расписания, доступных слотов нет
- Все даты/время в UTC
- `/bookings/list` строго валидирует пагинацию: `page >= 1`, `1 <= pageSize <= 100`

## Slot Generation Strategy

Выбран подход `on-demand` (ленивая генерация слотов при запросе `GET /rooms/{roomId}/slots/list?date=...`).
Аргументировал выбор следующими выводами:
- Основной hot-path по требованиям — чтение доступных слотов по комнате и дате.
- Пользовательский профиль нагрузки сконцентрирован на ближайших датах; нет смысла заранее генерировать большой объем “холодных” слотов.
- Снижается фоновая нагрузка на БД и объем лишних записей.
- UUID слотов стабильны, потому что сгенерированные слоты сохраняются в БД и переиспользуются при следующих запросах.
- Если расписания нет, слоты не генерируются и endpoint возвращает пустой список, что соответствует бизнес-правилу.

Технически это реализовано в `ensureSlotsExist` и `generateSlotsForDate` в [slot.go].

## Architecture

- `cmd/api` - composition root, HTTP server, migrations bootstrap
- `cmd/conference-mock` - mock внешнего conference сервиса
- `internal/delivery/http` - handlers, dto, middleware
- `internal/usecase` - бизнес-логика
- `internal/repository/postgres` - SQL доступ
- `internal/entity` - доменные сущности
- `pkg` - инфраструктурные пакеты (`config`, `jwt`, `errors`)
- `migrations` - SQL миграции
- `tests` - unit/integration/e2e/load

## Environment Variables

Основные переменные (есть дефолты в `docker-compose.yaml`):

- `POSTGRES_USER`
- `POSTGRES_PASSWORD`
- `POSTGRES_DB`
- `POSTGRES_PORT`
- `JWT_SECRET`
- `SERVER_PORT`

Тестовый контур (`docker-compose.test.yaml`):

- `TEST_POSTGRES_USER`
- `TEST_POSTGRES_PASSWORD`
- `TEST_POSTGRES_DB`
- `TEST_POSTGRES_PORT`
- `TEST_APP_PORT`
- `E2E_BASE_URL`

Примеры: [`.env.example`]

## Make Targets

```bash
make up
make down
make test-up
make test-down
make test-unit
make test-integration
make test-e2e
make test-load
make test-load-rps100
make test-all
make swagger-gen
make lint
```

## Testing Guide

### Unit

```bash
go test ./tests/unit/... -v
```

Покрытие unit-тестами:

- `internal/usecase`: `82.7%` statements  
`go test ./tests/unit/... -coverpkg=room-booking-service/internal/usecase -coverprofile=coverage_usecase`

### Integration

```bash
make test-up
make test-integration
make test-down
```

### E2E

```bash
make test-up
make test-e2e
make test-down
```

### Load (k6)

```bash
make test-up
make test-load
make test-down
```

Или напрямую:

```bash
BASE_URL=http://localhost:8081 k6 run tests/load/load_test.js
```

## Load Testing Notes

`tests/load/load_test.js`:

- прогревает окружение и проверяет готовность слотов в `setup()`;
- использует расписание на все дни недели;
- отделяет бизнес-конфликты бронирования от неожиданных ошибок;
- считает `booking_unexpected_error_rate`;
- печатает диагностику `4xx/5xx`.


### Full Load Result (rps100 profile)

Команда:

```powershell
make test-load-rps100
```

Результат:

- `Requests`: 52205
- `Failed rate (raw http_req_failed)`: 0.0000
- `RPS`: 143.82
- `Slots 4xx/5xx`: 0 / 0
- `Bookings successful/failed`: 18 / 0
- `Booking 4xx/5xx`: 0 / 0
- `Unexpected booking error rate (not 201/409)`: 0.0000
- `GET /rooms/{roomId}/slots/list p95`: 5.00ms (target <200ms)
- `GET /rooms/{roomId}/slots/list p99`: 0.00ms (target <500ms)

Итог: по этому прогону ошибки отсутствуют, latency в норме, и требование по нагрузке (`RPS >= 100`) подтверждается.
