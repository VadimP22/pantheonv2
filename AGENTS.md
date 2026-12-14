# AGENTS.md — pantheonv2

Guidelines for AI agents (and humans) working in this repository.

В этом файле зафиксированы конвенции проекта. Часть из них уже реализована в коде
(«существующие»), часть — целевые соглашения, которых нужно придерживаться при новой
работе (отмечены как «целевые»). Сообщения и документация на русском.

## Обзор проекта

`pantheonv2` — full-stack приложение «запасы/склады» (складские позиции/топология):

- `backend/` — Go-сервис (SQLite + HTTP API);
- `frontend/` — React SPA (Vite + TypeScript).

Репозиторий свежий: ветка `master`, коммитов и remote пока нет.

## Комментарии в коде

Комментарии в исходном коде запрещены: код документируется именами, типами и
структурой. Исключение — функциональные директивы компилятора и линтера
(`//go:embed`, `// eslint-disable-next-line`, `// @ts-expect-error`): они не
являются пояснениями и удаляются только вместе с конструкцией, которую
обслуживают.

## Стек проекта

**Backend:**

- Go 1.25.7 (module `backend`).
- SQLite через `modernc.org/sqlite` (чистый Go, без CGO).
- Миграции — `golang-migrate/migrate/v4`.

**Frontend:**

- React 19, Vite 8, TypeScript ~6, react-router-dom 7.
- Иконки — `@imumd/mcicons` (Minecraft-стиль).
- `tygo` — генерация TypeScript-типов из Go-DTO (именно поэтому пакет `dto` держится
  плоским). После изменений в `backend/dto/` обязательно выполнять
  `npm run generate`.
- TanStack Query (серверное/данные-состояние) и Zustand (клиентское/локальное
  состояние). **Целевые:** зависимости пока не установлены, но конвенции под них
  закреплены заранее (см. «Frontend конвенции»).

## Структура репозитория

```
backend/   — Go-сервис (SQLite + HTTP)
frontend/  — React SPA (Vite + TypeScript)
```

Корневой `.gitignore` покрывает артефакты инструментов и сборки: `.codesearch.db`,
`.serena`, `backend/*.db`, `backend/backend.exe` и сгенерированные типы
`frontend/src/shared/generated/`. Новые артефакты БД/сборки тоже стоит добавлять туда.

## Backend конвенции (Go)

### Архитектура и связывание

- Код разбит по фичам, слои внутри фичи: `repository/<feature>` →
  `services/<feature>` → `controller/<feature>`; рядом плоские `model/<feature>`
  и `dto`.
- Связывание вручную в `main.go`: `New(db)` → `New(repo)` → `New(svc)` →
  `Register(mux)`.
- Направление зависимостей: репозиторий импортирует модель; сервис — репозиторий и
  модель; контроллер — сервис, модель и `dto`.

### Миграции

- Файлы в `backend/migrations/` с именованием `NNNNNN_name.up.sql` / `.down.sql`.
- Миграции применяются автоматически при старте (`m.Up()`).
- Миграции встраиваются в бинарник при сборке (`//go:embed migrations` в package main, `backend/lib/migrations.NewSource` оборачивает source/iofs) и применяются из бинарника при старте; файлы остаются на диске для тестов (testdb использует file source).

### Конфигурация среды

- `DATABASE_PATH` — путь к БД (дефолт `backend.db`);
- `HTTP_ADDR` — адрес сервера (дефолт `:8080`).
- UI-статика встраивается пакетом `backend/internal/webui` под build-тегом `ui`
  (`//go:embed dist`): без тега весь тулчейн Go не требует собранного frontend,
  бинарь с UI собирается `go build -tags ui`. Раздача — верхний диспетчер по префиксу
  `/api` (внутри mux catch-all не вешать), SPA-fallback 200 на `index.html` для не-`/api`
  путей, `immutable` на `assets/*`, `no-cache` на `index.html`. Пакет `backend/lib`
  содержит `IsAPIPath` — единственный источник правды для префикса `/api`.

### Модель и DTO

- Структуры модели **без JSON-тегов**: конверсия Model↔DTO происходит только в
  контроллере.
- `dto` — единый плоский пакет, один файл на ресурс (ради `tygo`). Типы называются
  `<Name>DTO`; `json`-теги в `snake_case` (`icon_name`, `page_size`).

### HTTP

- Стандартный `net/http.ServeMux`; маршруты — паттерны с методом
  (`GET /stockpiles`, `POST /stockpiles`, `PUT /stockpiles/{id}` …).
- Все HTTP-маршруты начинаются со служебного префикса `/api`:
  `GET /api/stockpiles`, `POST /api/stockpiles`, `PUT /api/stockpiles/{id}` ….
- Паттерны маршрутов объявляются именованными константами в контроллере
  (`tasksGetPattern = "GET /api/tasks/{id}"`) и регистрируются в `Register(mux)`.
- Path-переменные — через `r.PathValue("id")`.
- Ошибки сервиса сопоставляются с HTTP-статусами в `writeServiceError`
  (`ErrNotFound` → 404, `ErrInvalidInput` → 400).
- Общие HTTP-хелперы — в пакете `backend/lib`: `WriteJSON`, `WriteError`,
  `DecodeJSON`, `ParseID`, `ParseListQuery` и константы пагинации. Контроллеры
  используют их вместо собственных реализаций. Сидирование справочных таблиц
  при старте — `backend/lib/langseed` (идемпотентно, данные встроены через
  `//go:embed`).

### Стиль кода и обработка ошибок

- Ошибки оборачиваются `fmt.Errorf("...: %w")` (lowercase-сообщение).
- Sentinel-ошибки: `var ErrX = errors.New("stockpiles: ...")` — на сервисном слое.
- Имена колонок выносятся в константы; SELECT собирается хелпером `buildSelect`.
- Частичное обновление — поля-указатели `*T` (nil = «не изменять»);
  `ErrNoUpdateFields`, когда нечего обновлять.
- Пагинация по умолчанию: `page=1`, `page_size=6`, `max_page_size=100`.
- Изменения в БД идут через raw SQL-запросы с параметрами (`?`).

## Frontend конвенции (React/TypeScript/FSD)

### Структура (Feature-Sliced Design)

Код под `src/` разбит по слоям FSD: `entities/`, `features/`, `pages/`, `shared/`,
`widgets/`. Слой/фича, содержащая UI-код, называется в PascalCase (`FeatureName`):
`features/Task`, `widgets/TasksList`; без UI-кода — в camelCase (`featureName`).
Внутри слоя/фичи — подпапки:

- **UI** → `<Name>/ui` (см. правило именования файлов);
- **Сторы (Zustand)** → `<Name>/store` *(целевое)*;
- **Хуки (обёртки над TanStack Query и пр.)** → `<Name>/hooks` *(целевое)*;
- **Прочее (утилиты и т.п.)** → `<Name>/lib` *(целевое)*.

### Именование файлов

- **UI-компоненты** (`*.tsx` и их CSS-модули) → **`ThisNaming.tsx`** (PascalCase):
  `AppCard.tsx`, `AppCard.module.css`.
- **Не-UI код** (утилиты, хуки, сторы, api-обёртки и т.п.) → **`thisNaming.ts`**
  (camelCase): `keys.ts`, `useStockpiles.ts`.

### Компоненты

- Компонент объявляется именованным `export function X()` и дополнительно
  экспортируется `export default X`.
- Интерфейс пропсов — `XProps` (без комментариев).
- Shared-примитивы идут с префиксом `App*`: `AppCard`, `AppLayout`, `AppText`,
  `AppTitle`, `AppProgressBar`.
- CSS-модули лежат рядом (`<Name>.module.css`), классы — camelCase
  (`root`, `topEdge`, `mainPane`).
- Глобальные токены — CSS-переменные в `src/index.css` (`--bg`, `--text`,
  `--border`, `--accent`). Тёмная тема — через атрибут `[data-theme='dark']`
  на `<html>`; выбранная тема хранится в localStorage (`pantheonv2.theme`) и
  применяется синхронно до первого рендера — см.
  `features/theme/store/themeStore.ts`.
- Типы импортируются через `import type` (`verbatimModuleSyntax`); импорты
  локальных `.tsx`-модулей с явным расширением.

### Работа с API

- Обёртки `fetch` для запросов к бэкенду — плоские файлы в **`src/shared/api/`**,
  один файл на фичу (`tasks.ts`, `stockpile.ts`, `itemCompletions.ts` …); рядом
  общий хелпер `request<T>` в `http.ts` и единственный экземпляр `QueryClient`
  в `queryClient.ts`.
- Ключи TanStack Query — централизованно в **`src/shared/api/keys.ts`** (фабрики
  вида `{ all, list(params), detail(id) }`).

## Тесты

- Тестовая БД — in-memory SQLite через хелпер `backend/internal/testdb`
  (`testdb.New(t)`): применяются реальные миграции `backend/migrations`, схема
  создаётся только миграциями. База живёт в одном соединении
  (`SetMaxOpenConns(1)`) — не оставляйте открытые `*sql.Rows` и `*sql.Tx` между
  запросами. Внешние ключи по умолчанию выключены (как в `main.go`); тесту,
  которому нужны FK/cascade, следует выполнить `PRAGMA foreign_keys = ON` первым
  действием. API пакета `backend/internal/testdb` (`testdb.go`) заморожен —
  используйте как есть и не редактируйте; собственные тесты пакета дополнять
  можно.
- Тесты — white-box: файл объявляется в том же пакете, что и код под тестом
  (например, `package tasks`).
- Стандартная библиотека плюс уже существующие зависимости проекта (например,
  `golang.org/x/crypto/bcrypt`); новые зависимости не добавляются.
- Табличные тесты — где это уместно; для sentinel-ошибок используется
  `errors.Is`.
- Имена тест-функций — английские (`TestTasksCreate`), имена подтестов —
  русские.

## Команды

**Backend** (`backend/`):

```sh
go run .          # миграции + HTTP-сервер
go build ./...
go vet ./...
go test ./...
go fmt ./...
npm run build     # корень, production: tygo → tsc/vite → backend/internal/webui/dist → go build -tags ui -o backend/backend.exe .
```

**Frontend** (`frontend/`):

```sh
npm run dev
npm run build     # tsc -b && vite build
npm run generate  # tygo generate — перегенерировать TS-типы из Go-DTO
npm run lint
```

Пакетный менеджер — **npm**. Команды пакета вызываются через `npm run <script>`;
для установки зависимостей используется `npm install`. Из корня зависимости
фронтенда ставятся командой `npm run install:ui` (обёртка над `npm install --prefix frontend`). Артефакты pnpm
(`pnpm-lock.yaml` и пр.) не используются и не создаются; единственный lock-файл —
`package-lock.json`.
