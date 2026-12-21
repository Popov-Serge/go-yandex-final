# Планировщик задач (go-yandex-final)

Веб-приложение-планировщик задач с фронтендом из директории `web` и REST API на Go. Задачи хранятся в SQLite, поддерживаются правила повторения, поиск и опциональная аутентификация по паролю.

## Структура проекта

```
cmd/scheduler/          точка входа
internal/
  config/               переменные окружения
  handler/              HTTP API
  repository/           SQLite и работа с задачами
  server/               сборка и запуск сервера
web/                    статика фронтенда
tests/                  интеграционные тесты
```

## Выполненные задания со звёздочкой

- Путь к БД через переменную окружения `TODO_DBFILE`
- Полная поддержка правил повторения `w` и `m`
- Поиск задач по подстроке и по дате (`/api/tasks?search=...`)
- Аутентификация через JWT и переменную `TODO_PASSWORD`
- Docker-образ (см. `Dockerfile`)

## Запуск локально

```bash
go run ./cmd/scheduler
```

Сервер по умолчанию слушает порт **7540**: [http://localhost:7540](http://localhost:7540)

Документация API (ReDoc): [http://localhost:7540/api/docs](http://localhost:7540/api/docs). Спецификация OpenAPI: `/api/openapi.yaml`.

### Переменные окружения

| Переменная       | Описание                                      | По умолчанию    |
|------------------|-----------------------------------------------|-----------------|
| `TODO_PORT`      | Порт HTTP-сервера                             | `7540`          |
| `TODO_DBFILE`    | Путь к файлу SQLite                           | `scheduler.db`  |
| `TODO_PASSWORD`  | Пароль для входа (если пусто — без авторизации) | —            |

Пример `.env`:

```env
TODO_PORT=7540
TODO_DBFILE=scheduler.db
TODO_PASSWORD=12345
```

При заданном `TODO_PASSWORD` страница входа: [http://localhost:7540/login.html](http://localhost:7540/login.html)

Для интеграционных тестов с паролем запустите сервер с тем же `TODO_PASSWORD`: токен для тестов
генерируется автоматически при их запуске (пароль берётся из `TODO_PASSWORD`, по умолчанию `12345`).

## Тесты

Сервер должен быть запущен. В другом терминале:

```bash
go test ./tests
```

Настройки в `tests/settings.go`:

- `Port` — порт сервера (по умолчанию `7540`)
- `DBFile` — путь к БД относительно `tests/` (по умолчанию `../scheduler.db`)
- `FullNextDate` — тесты правил `w` и `m` (`true`)
- `Search` — тесты поиска (`true`)
- `Token` — JWT-токен для тестов с аутентификацией; генерируется автоматически при запуске тестов (пароль из `TODO_PASSWORD`, по умолчанию `12345`)

## Docker

Сборка образа:

```bash
docker build -t scheduler .
```

Запуск с монтированием БД на хост:

```bash
docker run --rm -p 7540:7540 \
  -v "%cd%/scheduler.db:/app/scheduler.db" \
  -e TODO_DBFILE=/app/scheduler.db \
  scheduler
```

На Linux/macOS замените `%cd%` на `$(pwd)`.