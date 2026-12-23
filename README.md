# pantheonv2

Full-stack приложение для управления запасами, складами, проектами и задачами клана:
React SPA (`frontend/`) + Go HTTP API с SQLite (`backend/`).

## Возможности

- **Аутентификация и пользователи**: вход по никнейму и паролю, сессионная
  HttpOnly-cookie `pantheon_session`, выход, проверка текущего пользователя,
  `authguard` на всех `/api`-маршрутах кроме логина/логаута/`me` и `OPTIONS`.
  При первом старте на пустой таблице `users` создаётся администратор
  (`admin`/`admin` по умолчанию, см. переменные окружения).
- **Обзор**: сводка количества проектов, задач, складов и участников.
- **Проекты**: список с поиском по названию и пагинацией, создание, обзор проекта
  с прогрессом и списком его задач.
- **Задачи**: список с вкладками «Все задачи» / «Мои задачи» и пагинацией,
  создание чек-листов и задач с прогрессом, мягкое удаление, обзор задачи,
  внесение ресурса в задачу (одновременно на целевой склад), участие в задаче
  (вступить/выйти, счётчик участников).
- **Склады**: список, создание, обзор, инвентарь, внесение и списание ресурсов
  (CRUD складов доступен в API), координаты и измерение.
- **Объявления**: список, создание и CRUD в API; содержимое хранится в
  markdown-файлах (`markdown_files` + файлы в `DATA_DIR`).
- **Реестр предметов**: локализация названий (`GET /api/loc/{lang}/{item}`,
  при старте сидируется `ru` из встроенного `ru.json`) и автодополнение
  (`POST /api/itemcompletions`) для выбора предметов в UI.
- **Глобальный поиск**: `POST /api/globalsearch` по проектам, задачам и складам;
  в UI — строка поиска в шапке, открытие по `Ctrl/Cmd+K`, дебаунс 300 мс,
  фильтры «Везде / Проекты / Задачи / Склады», навигация клавиатурой
  `↑`/`↓`/`Enter`/`Esc` и переход к найденной сущности.
- **Навигационные кнопки**: «Открыть» в карточках проектов и задач, «Перейти» в
  строках задач проекта и карточке проекта в обзоре задачи, «Подробнее» в
  карточке склада в обзоре задачи.
- **Тема**: светлая/тёмная, переключатель в сайдбаре и на странице входа,
  выбор хранится в `localStorage` (`pantheonv2.theme`).

## Стек

**Backend** (`backend/`)

- Go 1.25.7 (module `backend`)
- SQLite через `modernc.org/sqlite` (чистый Go, без CGO)
- Миграции — `golang-migrate/migrate/v4` (встроены в бинарник и применяются
  автоматически при старте)
- `golang.org/x/crypto/bcrypt` — хеширование паролей

**Frontend** (`frontend/`)

- React 19, Vite 8, TypeScript ~6, react-router-dom 7
- Feature-Sliced Design (`entities/`, `features/`, `pages/`, `shared/`, `widgets/`)
- TanStack Query (серверное состояние) + Zustand (клиентское)
- Иконки — `@imumd/mcicons`
- Тесты — Vitest (jsdom подключается директивой `// @vitest-environment jsdom`
  в отдельных файлах; по умолчанию окружение `node`)
- `tygo` — генерация TypeScript-типов из Go-DTO

## Структура

```
backend/     — Go-сервис (SQLite + HTTP API), миграции, встраиваемый UI
frontend/    — React SPA (Vite + TypeScript)
scripts/     — Node-скрипты сборки: check-tygo.mjs, copy-dist.mjs, clean.mjs
tygo.yaml    — конфигурация генерации TS-типов из Go-DTO
package.json — корневые скрипты сборки/проверки
docs/        — документация проекта (CODEBASE_REVIEW.md)
```

## Переменные окружения

| Переменная | По умолчанию | Назначение |
| --- | --- | --- |
| `DATABASE_PATH` | `backend.db` | Путь к файлу SQLite |
| `HTTP_ADDR` | `:8080` | Адрес HTTP-сервера |
| `DATA_DIR` | `.data` | Каталог для markdown-файлов (`<sha256>.md`); путь относительно рабочего каталога процесса (из `backend/` это `backend/.data`) |
| `ADMIN_NICKNAME` | `admin` | Никнейм администратора, создаваемого при первом старте на пустой таблице `users` |
| `ADMIN_PASSWORD` | `admin` | Пароль этого администратора (хешируется bcrypt) |
| `APP_ENV` | пусто | При значении `production` сессионная cookie выставляется с флагом `Secure` |

## Запуск

**Backend** (из `backend/`):

```sh
go run .          # миграции + сидирование ru/admin + HTTP-сервер
```

**Frontend** (из `frontend/`):

```sh
npm install
npm run dev       # dev-сервер Vite, /api проксируется на http://localhost:8080
```

После чистого клона перед dev/build нужны сгенерированные типы (каталог
`frontend/src/shared/generated/` в `.gitignore`), а `tygo` должен быть установлен
и доступен в `PATH`:

```sh
npm run install:ui   # из корня: зависимости frontend/
npm run generate     # проверка tygo + генерация frontend/src/shared/generated/dto.ts
```

Dev-цикл: два терминала — `go run .` в `backend/` и `npm run dev` во `frontend/`.
Vite проксирует `/api` на `http://localhost:8080`; Go-бинарник без тега `ui`
статику не раздаёт.

## API

Все маршруты имеют префикс `/api`. Все маршруты, кроме публичных
`POST /api/auth/login`, `POST /api/auth/logout`, `GET /api/auth/me` и `OPTIONS`,
требуют валидную сессионную cookie `pantheon_session` (иначе `401` с JSON
`{"error":"Не авторизован"}`). Пагинация: `page` (по умолчанию `1`),
`page_size` (по умолчанию `6`, максимум `100`).

### Аутентификация

| Метод | Путь | Описание |
| --- | --- | --- |
| `POST` | `/api/auth/login` | Вход: `{nickname, password, remember}`, устанавливает cookie; `remember=true` продлевает сессию до 30 дней вместо 12 часов |
| `POST` | `/api/auth/logout` | Выход: удаляет сессию и очищает cookie, `204` |
| `GET` | `/api/auth/me` | Текущий пользователь |

### Склады и ресурсы

| Метод | Путь | Описание |
| --- | --- | --- |
| `GET` | `/api/stockpiles` | Список складов (пагинация) |
| `POST` | `/api/stockpiles` | Создать склад |
| `GET` | `/api/stockpiles/{id}` | Получить склад |
| `PUT` | `/api/stockpiles/{id}` | Частично обновить склад |
| `DELETE` | `/api/stockpiles/{id}` | Удалить склад, `204` |
| `GET` | `/api/stockpiles/{id}/resources` | Ресурсы склада; опциональный `query` для фильтра |
| `POST` | `/api/stockpiles/{id}/resources/deposit` | Внести ресурс: `{item_id, count}` |
| `POST` | `/api/stockpiles/{id}/resources/withdraw` | Списать ресурс: `{item_id, count}`, `204`; при нехватке — `409` |

### Проекты

| Метод | Путь | Описание |
| --- | --- | --- |
| `GET` | `/api/projects` | Список проектов (пагинация, `query` — поиск по названию) |
| `POST` | `/api/projects` | Создать проект |
| `GET` | `/api/projects/{id}` | Получить проект |

### Задачи и участники

| Метод | Путь | Описание |
| --- | --- | --- |
| `GET` | `/api/tasks` | Список задач: пагинация, `mine=true|1|false|0`; ответ содержит `total_all`, `total_mine` и т. д. |
| `POST` | `/api/tasks` | Создать задачу |
| `GET` | `/api/tasks/{id}` | Получить задачу |
| `PUT` | `/api/tasks/{id}` | Частично обновить задачу |
| `POST` | `/api/tasks/{id}/deposit` | Внести ресурс в задачу: `{count}` (на целевой склад и в `item_count`) |
| `DELETE` | `/api/tasks/{id}` | Мягкое удаление задачи (`deleted = 1`), `204` |
| `GET` | `/api/tasks/{id}/participants/count` | Количество участников задачи |
| `GET` | `/api/tasks/{id}/participants/me` | Состоит ли текущий пользователь в участниках |
| `POST` | `/api/tasks/{id}/participants` | Вступить в участники, `204` |
| `DELETE` | `/api/tasks/{id}/participants` | Выйти из участников, `204` |

### Объявления и markdown-файлы

| Метод | Путь | Описание |
| --- | --- | --- |
| `POST` | `/api/markdownfiles` | Создать markdown-файл: `{content}`; файл пишется в `DATA_DIR` как `<sha256>.md` |
| `GET` | `/api/markdownfiles/{id}` | Получить markdown-файл: `{id, content}` |
| `PUT` | `/api/markdownfiles/{id}` | Обновить содержимое markdown-файла |
| `GET` | `/api/announcements` | Список объявлений |
| `POST` | `/api/announcements` | Создать объявление: `{title, description, markdown_file_id}` |
| `GET` | `/api/announcements/{id}` | Получить объявление |
| `PUT` | `/api/announcements/{id}` | Частично обновить объявление |
| `DELETE` | `/api/announcements/{id}` | Удалить объявление, `204` |

### Реестр предметов, поиск и пользователи

| Метод | Путь | Описание |
| --- | --- | --- |
| `GET` | `/api/loc/{lang}/{item}` | Локализованное название предмета (например, `/api/loc/ru/minecraft:stick`) |
| `POST` | `/api/itemcompletions` | Автодополнение: `{query, limit}` (`limit` 1..100), ответ `{items, count}` |
| `POST` | `/api/globalsearch` | Глобальный поиск: `{query, categories}`; `categories` — подмножество `projects`, `tasks`, `stockpiles` (пусто = все) |
| `GET` | `/api/users/count` | Количество пользователей |

## Сборка (production)

Из корня репозитория:

```sh
npm run install:ui   # один раз: зависимости frontend/
npm run build        # generate → tsc/vite → copy-dist → go build -tags ui
```

Пайплайн скриптов (`package.json`):

- `generate` — `scripts/check-tygo.mjs` (проверяет `tygo` в `PATH`) +
  `npm run generate --prefix frontend` (`tygo generate --config ../tygo.yaml` из
  `backend/`) → `frontend/src/shared/generated/dto.ts`.
- `build:ui` — `npm run generate --prefix frontend && npm run build --prefix frontend`
  (`tsc -b && vite build`) → `frontend/dist`.
- `copy-dist` — `scripts/copy-dist.mjs`: требует `frontend/dist/index.html` и
  копирует содержимое `frontend/dist` в `backend/internal/webui/dist`.
- `build` — `build:ui` → `copy-dist` → `go -C backend build -tags ui -o backend.exe .`;
  артефакт — `backend/backend.exe` (фиксированное имя на всех платформах).
- `build:api` — `go -C backend build ./...` без тега `ui` (frontend не нужен).
- `test` — `go -C backend test ./...` (без тега `ui`).
- `test:ui` — `copy-dist` + `go -C backend test -tags ui ./...`; требует заранее
  собранного `frontend/dist` (например, после `npm run build:ui`).
- `lint` — `go -C backend vet ./... && gofmt -l backend && npm run lint --prefix frontend`.
- `fmt` — `go -C backend fmt ./...`.
- `clean` — `scripts/clean.mjs`: удаляет `frontend/dist` и `backend/internal/webui/dist`.

Встраивание ресурсов:

- Миграции: `//go:embed migrations` в `backend/main.go`, источник
  `backend/lib/migrations.NewSource` (обёртка `source/iofs`); применяются из
  бинарника при старте (`m.Up()`). Файлы миграций остаются на диске для тестов:
  `backend/internal/testdb` использует `source/file`.
- UI: пакет `backend/internal/webui` под build-тегом `ui` (`//go:embed dist`).
  Без тега `main_notag.go` возвращает API-обработчик как есть, и `go build/vet/test ./...`
  не требуют собранного frontend. С тегом `ui` `main_ui.go` оборачивает API
  обработчиком `webui.NewUIHandler`: запросы с префиксом `/api` уходят в API,
  остальные отдают встроенную статику, а при отсутствии файла — SPA-fallback
  `200` на `index.html`; `assets/*` получают `immutable`, `index.html` — `no-cache`.
  Единственный источник правды для префикса `/api` — `lib.IsAPIPath` (используется
  и `authguard`, и `webui`).

## Команды

**Корень:**

```sh
npm run generate
npm run install:ui
npm run build:ui
npm run copy-dist
npm run build
npm run build:api
npm run test
npm run bench
npm run test:ui
npm run lint
npm run fmt
npm run clean
```

**Backend** (`backend/`):

```sh
go run .
go build ./...
go vet ./...
go test ./...
go fmt ./...
```

**Frontend** (`frontend/`):

```sh
npm run dev        # dev-сервер
npm run build      # tsc -b && vite build
npm run generate   # tygo generate — перегенерировать TS-типы из Go-DTO
npm run test       # vitest (watch)
npm run test:run   # vitest run (однократный прогон)
npm run lint       # eslint
npm run preview    # vite preview
```

## Тесты

**Backend** (из `backend/` или `npm test` из корня):

```sh
go test ./...
```

Тесты white-box лежат рядом с кодом (репозитории, сервисы, контроллеры, `lib`,
`middleware/authguard`, `internal/webui`, маршруты в `main_test.go`). Тестовая БД —
in-memory SQLite через `backend/internal/testdb` (`testdb.New(t)`): применяются
реальные миграции `backend/migrations`, БД живёт в одном соединении; внешние ключи
по умолчанию выключены. Для тестов встроенного UI:

```sh
npm run build:ui   # нужен frontend/dist
npm run test:ui    # copy-dist + go -C backend test -tags ui ./...
```

**Frontend** (из `frontend/`):

```sh
npm run test:run   # один прогон Vitest
npm run test       # watch-режим Vitest
```

Покрыты API-хелперы и ключи запросов, Zustand-сторы (тема, фильтры/страницы
задач и проектов), диалог глобального поиска (фокус, клавиатура, состояния) и
интеграция поиска с API/роутером.

## Бенчмарки и профилирование

Бенчмарки репозиториев и сервисов компилируются вместе с тестами, но при
обычном `npm test` / `go test ./...` не запускаются. Сиды используют
in-memory SQLite через `backend/internal/benchdb` (`:memory:`,
`SetMaxOpenConns(1)`, без `foreign_keys`), поэтому бенчмарки не измеряют
дисковый I/O, WAL и конкурентную нагрузку production-SQLite: абсолютные
значения не равны production-латентности, а сравнивать стоит относительные
изменения. Markdown-бенчмарки при этом выполняют реальные файловые операции в
`b.TempDir()`.

Запуск всех бенчмарков:

```sh
npm run bench
```

Эквивалент без npm:

```sh
go -C backend test -run "^$" -bench=".*" -benchmem ./...
```

Точечный запуск по пакету и фильтру:

```sh
go -C backend test -run "^$" -bench="BenchmarkTasks" -benchmem ./repository/tasks
```

Флаги: `-benchmem` печатает аллокации на операцию, `-benchtime` задаёт время
или число итераций (по умолчанию `1s`), `-count` повторяет прогон.

Профилирование возможно только для одного пакета за запуск: `go test`
отклоняет `-cpuprofile`/`-memprofile` при нескольких пакетах (ошибка вида
`cannot use -cpuprofile flag with multiple packages`). Пример:

```sh
go -C backend test -run "^$" -bench="BenchmarkTasksSearch" -benchmem -cpuprofile ../cpu.prof -memprofile ../mem.prof ./repository/tasks
```

Из-за `-C backend` профили `../cpu.prof` и `../mem.prof` попадают в корень
репозитория (родительский каталог для `backend/`); они покрыты шаблоном
`*.prof` в `.gitignore`.

При профилирующих флагах `go test` оставляет тестовый бинарник рядом с
пакетом в `backend/`: на Unix/Linux/macOS это `backend/<pkg>.test` (например,
`backend/tasks.test`), на Windows — `backend/<pkg>.test.exe` (например,
`backend/tasks.test.exe`). Оба варианта игнорируются `.gitignore`; удаляйте
бинарник после анализа (`rm backend/tasks.test` или
`rm backend/tasks.test.exe`), при необходимости его можно передать в
`go tool pprof`.

Анализ профилей:

```sh
go tool pprof -top cpu.prof
go tool pprof -top -alloc_space mem.prof
go tool pprof -http=:8080 cpu.prof
```
