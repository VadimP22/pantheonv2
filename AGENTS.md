# AGENTS.md — pantheonv2

Guidelines for AI agents (and humans) working in this repository.

В этом файле зафиксированы конвенции проекта. Часть из них уже реализована в коде
(«существующие»), часть — целевые соглашения, которых нужно придерживаться при новой
работе (отмечены как «целевые»). Сообщения и документация на русском.

## Обзор проекта

`pantheonv2` — full-stack приложение для управления запасами, складами, проектами и
задачами клана:

- `backend/` — Go-сервис (SQLite + HTTP API);
- `frontend/` — React SPA (Vite + TypeScript).

Настроен remote `origin` (`github.com/VadimP22/pantheonv2`); актуальные ветка и
HEAD определяются через `git status`/`git log` в текущем checkout. В репозитории
есть `docs/CODEBASE_REVIEW.md`.

## Комментарии в коде

Комментарии в исходном коде запрещены: код документируется именами, типами и
структурой. Исключение — функциональные директивы компилятора, линтера и
тестового окружения (`//go:embed`, `// eslint-disable-next-line`,
`// @ts-expect-error`, `// @vitest-environment jsdom`): они не
являются пояснениями и удаляются только вместе с конструкцией, которую
обслуживают.

## Стек проекта

**Backend:**

- Go 1.25.7 (module `backend`).
- SQLite через `modernc.org/sqlite` (чистый Go, без CGO).
- Миграции — `golang-migrate/migrate/v4`.
- `golang.org/x/crypto/bcrypt` — хеширование паролей.

**Frontend:**

- React 19, Vite 8, TypeScript ~6, react-router-dom 7.
- Иконки — `@imumd/mcicons` (Minecraft-стиль).
- `tygo` — генерация TypeScript-типов из Go-DTO (именно поэтому пакет `dto` держится
  плоским). После изменений в `backend/dto/` обязательно выполнять
  `pnpm run generate`. `tygo` должен быть установлен и доступен в `PATH`; корневой
  скрипт `generate` проверяет это через `scripts/check-tygo.mjs`.
- TanStack Query (серверное/данные-состояние) и Zustand (клиентское/локальное
  состояние) — зависимости установлены и используются: хуки запросов/мутаций
  (`useQuery`/`useMutation`) и сторы `features/*/store` (`tasksViewStore`,
  `projectsViewStore`, `themeStore`).
- Vitest — тесты; по умолчанию окружение `node` (`vite.config.ts`), jsdom
  подключается в конкретном тестовом файле директивой
  `// @vitest-environment jsdom`.

## Структура репозитория

```
backend/     — Go-сервис (SQLite + HTTP API), миграции, встраиваемый UI
frontend/    — React SPA (Vite + TypeScript)
scripts/     — Node-скрипты сборки: check-tygo.mjs, copy-dist.mjs, clean.mjs
tygo.yaml    — конфигурация генерации TS-типов из Go-DTO
package.json — корневые скрипты сборки/проверки
pnpm-workspace.yaml — pnpm workspace (пакет `frontend`)
pnpm-lock.yaml — единственный lock-файл (в корне)
docs/        — документация проекта (CODEBASE_REVIEW.md)
```

Корневой `.gitignore` покрывает артефакты инструментов и сборки: `.codesearch.db`,
`.serena`, `.dsh-acl-report`, `.dsh-bundles`, `.npm-cache`, `.pnpm-store`,
`node_modules/`, `frontend/src/shared/generated/`, `frontend/dist/`,
`backend/backend*`, `backend/internal/webui/dist/`, `backend/*.db`,
`backend/.data/`, `*.db`. Новые артефакты БД/сборки тоже стоит добавлять туда.

## Backend конвенции (Go)

### Архитектура и связывание

- Код разбит по фичам, слои внутри фичи: `repository/<feature>` →
  `services/<feature>` → `controller/<feature>`; рядом плоские `model/<feature>`
  и `dto`.
- Есть общие пакеты: `backend/lib` (HTTP-хелперы, `IsAPIPath`, cookie-хелперы),
  `backend/internal/webui` (встраиваемый UI), `backend/internal/testdb`
  (тестовая БД), `backend/middleware/authguard`, `backend/middleware/security`,
  а также сиды `backend/lib/langseed` и `backend/lib/adminseed`.
- Часть фич переиспользует чужие слои: `item_completions` использует репозиторий
  `item_registry`, `global_search` — сервисы `projects`, `tasks`, `stockpiles`,
  `announcements` — репозиторий `markdown_files`.
- Связывание вручную в `main.go`: `New(db)` → `New(repo)` → `New(svc)` →
  `Register(mux)`.
- `security` подключается ровно один раз через `wrapHandler`: в `main_notag.go`
  (`!ui`) — `security.New(h)`, в `main_ui.go` (`ui`) —
  `security.New(webui.NewUIHandler(h, webui.Dist))`; security снаружи
  `authguard`.
- Направление зависимостей: репозиторий импортирует модель; сервис — репозиторий и
  модель; контроллер — сервис, модель и `dto`.

### Миграции

- Файлы в `backend/migrations/` с именованием `NNNNNN_name.up.sql` / `.down.sql`
  (сейчас 15 пар миграций).
- Миграция `000015` ограничивает `stockpile_resources.item_count` диапазоном
  `[0, 1_000_000_000]` (`CHECK`) через пересборку таблицы с сохранением id,
  FK и уникального индекса; down-миграция снимает `CHECK`, не восстанавливая
  обрезанные значения.
- Миграции применяются автоматически при старте (`m.Up()`).
- Миграции встраиваются в бинарник при сборке (`//go:embed migrations` в package main, `backend/lib/migrations.NewSource` оборачивает source/iofs) и применяются из бинарника при старте; файлы остаются на диске для тестов (testdb использует file source).
- После миграций при старте выполняются идемпотентные сиды: `langseed.Run(db)`
  (русская локализация предметов из встроенного `ru.json`) и `adminseed.Run(db)`
  (администратор, только если таблица `users` пуста).

### Конфигурация среды

- `DATABASE_PATH` — путь к БД (дефолт `backend.db`);
- `HTTP_ADDR` — адрес сервера (дефолт `:8080`);
- `DATA_DIR` — каталог для markdown-файлов (`<sha256>.md`), дефолт `.data`
  (относительно рабочего каталога процесса; при запуске из `backend/` это
  `backend/.data`, каталог в `.gitignore`). Метаданные файлов — в таблице
  `markdown_files`;
- `ADMIN_NICKNAME` (дефолт `admin`) и `ADMIN_PASSWORD` (дефолт `admin`) —
  учётные данные администратора, создаваемого `adminseed` при первом старте,
  когда таблица `users` пуста; пароль хешируется bcrypt. Если пользователи уже
  есть, сид пропускается;
- `APP_ENV` — если равно `production`, сессионная cookie `pantheon_session`
  выставляется с `Secure`; в остальных случаях `Secure=false`. Cookie:
  `HttpOnly`, `SameSite=Lax`, `Path=/`. Время жизни сессии — 12 часов, при
  `remember=true` при логине — 30 дней.
- IP клиента для лимитера входа определяется по `RemoteAddr`; поддержки
  доверенных прокси и использования `X-Forwarded-For` нет, переменной окружения
  для настройки прокси не предусмотрено. Поведение `adminseed`/`ADMIN_*`/`APP_ENV`
  сохранено; администратор по умолчанию `admin/admin` остаётся предупреждением.
- UI-статика встраивается пакетом `backend/internal/webui` под build-тегом `ui`
  (`//go:embed dist`): без тега весь тулчейн Go не требует собранного frontend,
  бинарь с UI собирается `go build -tags ui`. В `main_notag.go` (`!ui`)
  `wrapHandler(h)` возвращает `security.New(h)`, в `main_ui.go` (`ui`) —
  `security.New(webui.NewUIHandler(h, webui.Dist))`; security снаружи `webui` и
  `authguard`. Раздача — верхний диспетчер по префиксу `/api` (внутри mux
  catch-all не вешать), SPA-fallback 200 на `index.html` для не-`/api` путей,
  `immutable` на `assets/*`, `no-cache` на `index.html`. Пакет `backend/lib`
  содержит `IsAPIPath` — единственный источник правды для префикса `/api`
  (`/api` и `/api/`), используется `authguard`, `security` и `webui`.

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
- `authguard` (`backend/middleware/authguard`) — fail-closed middleware вокруг
  всего mux: пропускает без сессии только `POST /api/auth/login`,
  `POST /api/auth/logout`, `GET /api/auth/me` и `OPTIONS`; остальные `/api`-пути
  требуют валидную сессию из cookie `pantheon_session` и кладёт пользователя в
  контекст (`lib.UserFromContext`). Не-`/api` пути middleware не трогает.
  `401` возвращается только при отсутствующей/невалидной/истёкшей сессии
  (`ErrUnauthorized` сервиса); внутренние ошибки — `500` с маскированным
  ответом и записью в лог. Токен сессии проверяется строго: 43 символа
  base64url, декодирование в 32 байта; некорректный/слишком длинный токен
  отклоняется `401` до обращения к БД.
- `security` (`backend/middleware/security`) — подключается через
  `wrapHandler` ровно один раз; на всех ответах (API, не-API, статика UI,
  отказы) выставляет `X-Content-Type-Options: nosniff`,
  `X-Frame-Options: DENY`, `Content-Security-Policy: frame-ancestors 'none'`,
  `Referrer-Policy: no-referrer`, а на `/api` — `Cache-Control: no-store` до
  вызова обработчиков; `Cache-Control` статики UI (`immutable` для `assets/*`,
  `no-cache` для `index.html`) не перезаписывается. `OPTIONS`, не-API пути и
  безопасные методы проходят без проверок. Для небезопасных методов
  (`POST`/`PUT`/`PATCH`/`DELETE`) на `/api`: Origin (единственное значение,
  не `null`, корректный `http`/`https` без opaque/User/Path/RawQuery/Fragment,
  хост сравнивается с `Host` без учёта регистра с учётом портов по умолчанию)
  или при отсутствии Origin `Sec-Fetch-Site` только `same-origin`/`none` без
  учёта регистра; иначе `403` JSON через `lib.WriteError` с текстом
  `недопустимый источник запроса`. При непустом теле
  (`ContentLength != 0 || len(TransferEncoding) > 0`) требуется ровно один
  `Content-Type`, разбираемый `mime.ParseMediaType` как `application/json`
  без учёта регистра (параметры допустимы), иначе `415` JSON с текстом
  `требуется Content-Type application/json`; без тела `Content-Type` не
  требуется; `r.Body` не читается и не подменяется. Проверки идут после
  заголовков/`no-store` и до `authguard`: Origin/`Sec-Fetch-Site` (`403`),
  затем Content-Type (`415`).
- Лимитер входа: атомарная резервация/допуск до bcrypt; бакет по IP
  (20 неудач/15 мин) и бакет по паре (IP, nickname) (5 неудач/15 мин);
  ключи фиксированного размера с хешированием; превышение — `429` и
  `Retry-After`; ранняя проверка длины (`400`) не учитывается; IP клиента —
  `RemoteAddr`; поддержки доверенных прокси и `X-Forwarded-For` нет, переменной
  окружения для настройки прокси не предусмотрено.
- Ошибки сервиса сопоставляются с HTTP-статусами в `writeServiceError`
  (`ErrNotFound` → 404, `ErrInvalidInput` → 400; для ресурсов склада
  `ErrInsufficient` → 409).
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
- Конфликты занятости/блокировки/уникальности → `409`; при ошибке rollback
  соединение отбрасывается через `driver.ErrBadConn` (пул `database/sql`
  уничтожает его, а не возвращает в пул). `DELETE /api/stockpiles/{id}` → `409`,
  пока на склад ссылаются активные (не мягко удалённые) задачи.
- Markdown `content` в DTO — `*string`: отсутствие/`null` → `400`, явная
  пустая строка `""` допустима, в ответе `content` остаётся строкой.
- Список проектов возвращает `items` и `total` из одного читающего снимка.
- `task_participants` — ограниченные по времени/контексту ретраи; исчерпание
  busy-ошибок → `409`, закрытые и прочие не-busy ошибки БД → `500`.
- В задачах `item_registry` — единственный владелец ретрая (бюджет 1 с),
  внешнего (мультипликативного) ретрая над ним нет; репозиторий `item_registry`
  при исчерпании ретраев/конфликте возвращает `regrepo.ErrConflict`, сервис
  задач отображает `regrepo.ErrConflict` в `tasks.ErrConflict`, контроллер
  возвращает HTTP `409`. Явный непустой `item_id` валидируется даже для
  чекбоксов, итоговый эффективный `item_id` — для ресурсной задачи и перехода
  чекбокс→ресурс; production-код `repository/tasks` не меняется.
- `langseed` — детерминированный отсортированный порядок, приоритет `item.*`
  над `block.*` (`minecraft:wheat` = `Пшеница`).

## Frontend конвенции (React/TypeScript/FSD)

### Структура (Feature-Sliced Design)

Код под `src/` разбит по слоям FSD: `entities/`, `features/`, `pages/`, `shared/`,
`widgets/`. Слой/фича, содержащая UI-код, называется в PascalCase (`FeatureName`):
`features/Task`, `widgets/TasksList`; без UI-кода — в camelCase (`featureName`).
Внутри слоя/фичи — подпапки:

- **UI** → `<Name>/ui` (см. правило именования файлов);
- **Сторы (Zustand)** → `<Name>/store`;
- **Хуки (обёртки над TanStack Query и пр.)** → `<Name>/hooks`;
- **Прочее (утилиты и т.п.)** → `<Name>/lib`.

### Именование файлов

- **UI-компоненты** (`*.tsx` и их CSS-модули) → **`ThisNaming.tsx`** (PascalCase):
  `AppCard.tsx`, `AppCard.module.css`.
- **Не-UI код** (утилиты, хуки, сторы, api-обёртки и т.п.) → **`thisNaming.ts`**
  (camelCase): `keys.ts`, `useStockpiles.ts`.
- Тесты — `*.test.ts` / `*.test.tsx` рядом с тестируемым кодом.

### Компоненты

- Компонент объявляется именованным `export function X()` и дополнительно
  экспортируется `export default X`.
- Интерфейс пропсов — `XProps` (без комментариев).
- Shared-примитивы идут с префиксом `App*`: `AppCard`, `AppLayout`, `AppText`,
  `AppTitle`, `AppProgressBar` и др.
- CSS-модули лежат рядом (`<Name>.module.css`), классы — camelCase
  (`root`, `topEdge`, `mainPane`).
- Глобальные токены — CSS-переменные в `src/index.css` (`--bg`, `--text`,
  `--border`, `--accent`). Тёмная тема — через атрибут `[data-theme='dark']`
  на `<html>`; выбранная тема хранится в localStorage (`pantheonv2.theme`) и
  применяется при импорте `features/theme/store/themeStore.ts`.
- Типы импортируются через `import type` (`verbatimModuleSyntax`); импорты
  локальных `.tsx`-модулей с явным расширением.

### Работа с API

- Обёртки `fetch` для запросов к бэкенду — плоские файлы в **`src/shared/api/`**,
  один файл на фичу (`tasks.ts`, `stockpile.ts`, `itemCompletions.ts`,
  `globalSearch.ts`, `auth.ts` …); рядом
  общий хелпер `request<T>` в `http.ts` и единственный экземпляр `QueryClient`
  в `queryClient.ts`. `request<T>` бросает `Error` с сообщением из поля `error`
  для не-2xx ответов и возвращает `undefined` для `204`. Для строкового тела
  (включая `""`) `request<T>` добавляет `Content-Type: application/json`, если
  заголовок не задан явно (проверка без учёта регистра для plain-object,
  `Headers` и массива кортежей); `Headers` клонируется, входные `init` и
  контейнеры заголовков не мутируются. При уже существующем `Content-Type`
  возвращается исходный `init` без изменений; `init === undefined`, запросы без
  тела и нестроковые тела передаются как есть, `fetch(url, undefined)`
  сохраняется.
- Ключи TanStack Query — централизованно в **`src/shared/api/keys.ts`** (фабрики
  вида `{ all, list(params), detail(id) }`).
- Сгенерированные из Go-DTO типы лежат в `src/shared/generated/dto.ts` (каталог
  в `.gitignore`) — после чистого клона и после изменений в `backend/dto/` нужен
  `pnpm run generate`.

### UI-особенности

- **Глобальный поиск**: `AppHeader` содержит `HeaderSearchBar`; открытие по клику
  или `Ctrl/Cmd+K`, диалог `GlobalSearchDialog` с дебаунсом 300 мс, фильтрами
  «Везде / Проекты / Задачи / Склады», навигацией `↑`/`↓`/`Enter`/`Esc`,
  удержанием фокуса (Tab-trap) и возвратом фокуса; результаты ведут на
  `/projects/:id`, `/tasks/:id`, `/stockpiles/:id`.
- **Навигационные кнопки**: карточки проектов и задач ведут на свои страницы
  («Открыть»); в списке задач проекта `TaskRow` — «Перейти» на `/tasks/:id`;
  в обзоре задачи карточки ссылок дают переход к проекту («Перейти») и складу
  («Подробнее»).

## Тесты

- Backend-тесты — white-box: файл объявляется в том же пакете, что и код под
  тестом (например, `package tasks`). Тесты есть у репозиториев, сервисов,
  контроллеров, `lib`, `middleware/authguard`, `middleware/security`,
  `internal/webui`, а также маршрутов/guard и обёрнутого `wrapHandler` в
  `main_test.go`/`main_notag_test.go`.
- Тестовая БД — in-memory SQLite через хелпер `backend/internal/testdb`
  (`testdb.New(t)`): применяются реальные миграции `backend/migrations`, схема
  создаётся только миграциями. База живёт в одном соединении
  (`SetMaxOpenConns(1)`) — не оставляйте открытые `*sql.Rows` и `*sql.Tx` между
  запросами. Внешние ключи по умолчанию выключены (как в `main.go`); тесту,
  которому нужны FK/cascade, следует выполнить `PRAGMA foreign_keys = ON` первым
  действием. API пакета `backend/internal/testdb` (`testdb.go`) заморожен —
  используйте как есть и не редактируйте; собственные тесты пакета дополнять
  можно.
- Стандартная библиотека плюс уже существующие зависимости проекта (например,
  `golang.org/x/crypto/bcrypt`); новые зависимости не добавляются.
- Табличные тесты — где это уместно; для sentinel-ошибок используется
  `errors.Is`.
- Имена тест-функций — английские (`TestTasksCreate`), имена подтестов —
  русские.
- Frontend-тесты — Vitest, файлы `*.test.ts(x)` рядом с кодом. Окружение по
  умолчанию — `node` (см. `vite.config.ts`); DOM-тесты явно включают `jsdom`
  директивой `// @vitest-environment jsdom` в начале файла (независимо от
  расширения; единственное разрешённое исключение из запрета комментариев —
  функциональная директива).
- Общий setup фронтенд-тестов — `frontend/src/test/setup.ts`, подключён через
  `test.setupFiles` в `frontend/vite.config.ts`. Setup выставляет
  `IS_REACT_ACT_ENVIRONMENT`, подключает matcher'ы `@testing-library/jest-dom`
  (доступны без отдельного импорта в тестах), в jsdom устанавливает заглушку
  `ResizeObserver` по умолчанию (только если глобальная ещё не задана) и
  регистрирует очистку RTL в `afterEach`.
- Компонентные тесты пишутся через React Testing Library: `render`, поиск
  элементов через `screen` (для ограниченной области — `within`),
  взаимодействия — через `userEvent.setup()`. Очистка JSX/DOM для jsdom-тестов
  выполняется автоматически в `afterEach`; ручной `unmount` нужен только в
  нестандартных случаях. Тестам, проверяющим работу `ResizeObserver`, следует
  локально подменять его через `vi.stubGlobal` и восстанавливать окружение.
- Fake timers не включаются глобально: `vi.useFakeTimers()` применяется
  локально в нужном тесте/группе, `vi.useRealTimers()` — в `afterEach`; при
  совместном использовании с `userEvent` при необходимости передаётся
  `advanceTimers` в `userEvent.setup(...)`.
- Проверка встроенного UI выполняется тестами пакета `internal/webui` под
  тегом `ui`: `pnpm run build:ui`, затем `pnpm run test:ui` (скрипт копирует
  `frontend/dist` в `backend/internal/webui/dist` и запускает
  `go -C backend test -tags ui ./...`). В `webui_test.go` проверяется связка
  `security.New` + `NewUIHandler` с сохранением `Cache-Control` статики.
- Frontend-тесты API включают `http.test.ts`, `auth.test.ts`, `projects.test.ts`
  (инъекция `Content-Type`, сохранение точной формы опций, `Headers`/массив
  кортежей, нестроковые тела, `undefined` для GET/bodyless).

## Команды

**Корень** (`package.json`, Node >= 20.19):

```sh
pnpm run generate    # check-tygo + tygo generate (frontend/src/shared/generated/dto.ts)
pnpm run install:ui  # pnpm install (workspace: зависимости frontend/)
pnpm run build:ui    # tygo generate + tsc -b && vite build
pnpm run copy-dist   # frontend/dist → backend/internal/webui/dist
pnpm run build       # build:ui + copy-dist + go build -tags ui -o backend.exe .
pnpm run build:api   # go -C backend build ./...
pnpm run test        # go -C backend test ./...
pnpm run test:ui     # copy-dist + go -C backend test -tags ui ./...
pnpm run lint        # go vet + gofmt -l + eslint frontend
pnpm run fmt         # go -C backend fmt ./...
pnpm run clean       # удалить frontend/dist и backend/internal/webui/dist
```

**Backend** (`backend/`):

```sh
go run .          # миграции + HTTP-сервер
go build ./...
go vet ./...
go test ./...
go fmt ./...
```

**Frontend** (`frontend/`):

```sh
pnpm run dev
pnpm run build     # tsc -b && vite build
pnpm run generate  # tygo generate — перегенерировать TS-типы из Go-DTO
pnpm run test      # vitest (watch)
pnpm run test:run  # vitest run
pnpm run lint
pnpm run preview
```

Пакетный менеджер — **pnpm** (workspace: `pnpm-workspace.yaml` в корне, пакет
`frontend`; lock-файл — единственный `pnpm-lock.yaml` в корне, версия закреплена
в `packageManager`). Команды пакета вызываются через `pnpm run <script>`; для
установки зависимостей используется `pnpm install` (пакеты берутся из общего
pnpm-store и хардлинкаются в `node_modules`, поэтому в новых worktree не нужно
заново скачивать пакеты). Из корня зависимости фронтенда ставятся командой
`pnpm run install:ui` (обёртка над `pnpm install`). `npm`/`package-lock.json` не
используются и не создаются.
