# pantheonv2

Full-stack приложение «запасы/склады»: складские позиции и их топология. Реализовано
как React SPA (frontend) + Go-сервис с SQLite (backend).

## Стек

**Backend** (`backend/`)

- Go 1.25.7
- SQLite через `modernc.org/sqlite` (чистый Go, без CGO)
- Миграции — `golang-migrate/migrate/v4` (применяются автоматически при старте)

**Frontend** (`frontend/`)

- React 19, Vite, TypeScript
- Feature-Sliced Design (`entities/`, `pages/`, `shared/`, `widgets/`)
- TanStack Query (серверное состояние) + Zustand (клиентское)
- Иконки — `@imumd/mcicons`
- `tygo` — генерация TypeScript-типов из Go-DTO

## Структура

```
backend/   — Go-сервис (SQLite + HTTP API)
frontend/  — React SPA (Vite + TypeScript)
tygo.yaml  — конфигурация генерации TS-типов из Go-DTO
```

## Запуск

**Backend** (из `backend/`):

```sh
go run .
```

Переменные окружения: `DATABASE_PATH` (дефолт `backend.db`), `HTTP_ADDR` (дефолт `:8080`).
Миграции встраиваются в бинарник при сборке (`//go:embed migrations` в package main, `backend/lib/migrations` оборачивает `source/iofs`) и применяются из бинарника при старте; файлы остаются на диске для тестов (`testdb` использует file source).

**Frontend** (из `frontend/`):

```sh
npm install
npm run dev
```

Из корня репозитория то же самое: `npm run install:ui`.

После изменений в `backend/dto/` перегенерировать TS-типы:

```sh
npm run generate
```

## Сборка (production, одна команда из корня)

```sh
npm run install:ui  # один раз: зависимости frontend/ (см. «Frontend» ниже)
npm run build       # tygo → tsc/vite → backend/internal/webui/dist → go build -tags ui -o backend/backend.exe .
```

Артефакт — `backend/backend.exe` на всех платформах (Windows/macOS/Linux; имя фиксированное,
без `go env GOEXE` и без shell-форм в скриптах). Dev-цикл не меняется: два терминала вручную
(`cd frontend && npm run dev` + `cd backend && go run .`), vite отдаёт UI, бинарник статику
не раздаёт. Установка tygo: `<команда установки tygo от пользователя>`.
Статику пакует `backend/internal/webui` под build-тегом `ui`: без тега `go build/vet/test ./...`
не требуют frontend; бинарь собирается `-tags ui`.

## API

Все маршруты имеют префикс `/api`.

| Метод | Путь | Описание |
| --- | --- | --- |
| `GET` | `/api/stockpiles` | Список складов (пагинация) |
| `POST` | `/api/stockpiles` | Создать склад |
| `GET` | `/api/stockpiles/{id}` | Получить склад |
| `PUT` | `/api/stockpiles/{id}` | Обновить склад |
| `DELETE` | `/api/stockpiles/{id}` | Удалить склад |
| `GET` | `/api/stockpiles/{id}/resources` | Список ресурсов склада |
| `POST` | `/api/stockpiles/{id}/resources/deposit` | Внести ресурс |
| `POST` | `/api/stockpiles/{id}/resources/withdraw` | Списать ресурс |

## Команды

**Backend:**

```sh
go build ./...
go vet ./...
go test ./...
go fmt ./...
```

**Frontend:**

```sh
npm run dev       # dev-сервер
npm run build     # tsc -b && vite build
npm run lint      # eslint
npm run generate  # tygo generate — перегенерировать TS-типы из Go-DTO
```

## Тесты

**Backend** (из `backend/`):

```sh
go test ./...
```

Тесты работают на in-memory SQLite через хелпер `backend/internal/testdb`
(`testdb.New(t)`): применяются реальные миграции `backend/migrations`, БД живёт в одном
соединении. Запускать отдельный сервер или готовить файл БД не требуется.
