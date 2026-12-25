# Codebase Review — актуальное состояние

Дата проверки: 2026-12-25. Первый аудит — 2026-11-28 (результат зафиксирован коммитом
`81c5219`); предыдущая редакция — 2026-12-08. Настоящая редакция фиксирует состояние
после доработок флота: тесты, HTTP-безопасность, лимитер входа, `authguard`,
миграцию `000015` и согласованные исправления сервисов.

Область: всё дерево `pantheonv2` — `backend/`, `frontend/`, корневые `README.md`, `AGENTS.md`,
`.gitignore`, `docs/` и состояние git.

## Состояние на дату проверки

- Backend: Go 1.25.7, SQLite (`modernc.org/sqlite`), `golang-migrate` —
  **15 пар миграций**, встраивание миграций в бинарник и применение при старте.
  Контроллеры с префиксом `/api`, сессионная аутентификация (bcrypt + cookie
  `pantheon_session`), `authguard` с fail-closed, лимитер входа, middleware
  безопасности `backend/middleware/security`, сидирование локализаций
  (`backend/lib/langseed`), сидирование администратора, markdown-файлы в `DATA_DIR`.
- Backend-тесты присутствуют: white-box тесты репозиториев, сервисов,
  контроллеров, `lib`, `middleware/authguard`, `middleware/security`,
  `internal/webui`, а также маршрутов и обёрнутого `wrapHandler` в
  `main_test.go`/`main_notag_test.go`.
- Frontend: React 19 + Vite 8 + TypeScript ~6, FSD-слои, TanStack Query + Zustand,
  `ItemPicker` с серверным автодополнением, страницы проектов/задач/складов/
  объявлений, фильтры «мои задачи» и поиск проектов, участие в задачах, тёмная
  тема, страница 404 для несовпавших маршрутов. Тесты Vitest присутствуют.
- Переменные окружения `ADMIN_NICKNAME`, `ADMIN_PASSWORD`, `APP_ENV`, `DATA_DIR`
  описаны в `README.md` и `AGENTS.md`; администратор по умолчанию `admin/admin`
  остаётся предупреждением, поведение `adminseed`/`ADMIN_*`/`APP_ENV` сохранено.

## Резюме

Ключевые находки прошлой редакции закрыты: тесты восстановлены и расширены,
добавлены лимитер входа, CSRF/Content-Type/security-заголовки, строгая проверка
сессионного токена, миграция `000015` с ограничением `item_count`, а также
исправления конфликтов/ретраев/валидаций в проектах, задачах, участниках,
складах, markdown-файлах и `langseed`. Повторная сверка кода подтвердила
закрытие устаревших пунктов про кэш мутаций, catch-all 404/`NaN`, валидацию
форм задач, пагинацию пикеров/`EditProjectPage`, markdown-файлы и
`useWithdrawStockpileResource`. Ниже зафиксированы детали контракта и
действительно оставшиеся открытые вопросы.

## Уже закрыто ранее (не переоткрывать)

| Старый пункт | Статус |
| --- | --- |
| 1, 2 — слоистость tasks и конвертеры Model↔DTO | Закрыто в `0d5367b`: `model/tasks`, `services/tasks`, `controller/tasks.go:213` (`toCreateModel`), `dto/tasks.go` не знает модель. |
| 7 — `GetByStockpileAndItem` + связывание | Закрыто в `0d5367b`: `repository/stockpile_resources`, `services/stockpile_resources`. |
| `DELETE /api/tasks/{id}` и кнопка удаления | Закрыто в `81c5219` (мягкое удаление) + `frontend/src/widgets/TasksList/hooks/useDeleteTask.ts`, подключён в `TasksList.tsx:7,22,66`. |
| `item_localizations` «наполовину построена» | Закрыто: `156486a` заменил старые repo/service на `item_registry` + `GET /api/loc/{lang}/{item}`; `81c5219` добавил `langseed` с встроенным `ru.json`, `POST /api/itemcompletions`; фронтенд потребляет `/api/loc` через `features/localization/hooks/useItemLocalization.ts`. |
| `InventorySlot.tsx` «никогда не импортируется» | Ложная находка: `InventorySlotWithItem.tsx:2,25` импортирует и использует его с первого коммита `498828e`. |
| ESLint «нет react-плагинов» | Частично закрыто в `d24b273`: подключены `eslint-plugin-react-hooks` и `react-refresh`; type-aware конфигурация (`recommendedTypeChecked`) по-прежнему не включена. |
| `.gitignore` не покрывает `backend.db` | Закрыто: корневой `.gitignore:13` содержит `backend/*.db`. |
| Тема: «AGENTS.md обещает prefers-color-scheme» | Ложная формулировка: в текущем `AGENTS.md` нет `prefers-color-scheme`; реализация соответствует документации (`[data-theme='dark']` + localStorage). Остаётся только SSR-риск чтения `window` на импорте. |

## Исправления флота (2026-12-25)

- **Лимитер входа**: атомарная резервация/допуск до проверки `bcrypt`; при
  превышении — `429` с заголовком `Retry-After`. Бакет по IP — 20 неудач за
  15 минут, бакет по паре `(IP, nickname)` — 5 неудач за 15 минут; ключи
  фиксированного размера с хешированием. Ранняя проверка длины (ответ `400`)
  в лимите не учитывается. IP клиента определяется по `RemoteAddr`;
  поддержки доверенных прокси и использования `X-Forwarded-For` нет, переменной
  окружения для настройки прокси не предусмотрено.
- **`authguard`**: `401` возвращается только при отсутствующей, невалидной или
  истёкшей сессии (`ErrUnauthorized` сервиса); внутренние ошибки — `500` с
  маскированным ответом и записью в лог. Токен сессии строго проверяется:
  43 символа base64url, декодирование в 32 байта; некорректный или слишком
  длинный токен отклоняется `401` до обращения к БД.
- **HTTP-безопасность**: для небезопасных методов (`POST`, `PUT`, `PATCH`,
  `DELETE`) на `/api` проверяются `Origin`/`Sec-Fetch-Site` (`403`) и
  `Content-Type: application/json` при непустом теле (`415`; без тела заголовок
  не требуется). На всех ответах выставляются `X-Content-Type-Options: nosniff`,
  `X-Frame-Options: DENY`, `Content-Security-Policy: frame-ancestors 'none'`,
  `Referrer-Policy: no-referrer`; на `/api` — `Cache-Control: no-store`;
  `Cache-Control` статики UI (`immutable` для `assets/*`, `no-cache` для
  `index.html`) не меняется. Middleware подключается ровно один раз через
  `wrapHandler` в обеих сборках (`!ui` и `ui`), снаружи `authguard` и `webui`.
  Frontend `request<T>` автоматически добавляет `Content-Type: application/json`
  для строкового тела, не мутируя входные объекты и сохраняя точную форму
  опций при уже заданном заголовке.
- **Удаление склада**: `DELETE /api/stockpiles/{id}` возвращает `409`, пока на
  склад ссылаются активные (не мягко удалённые) задачи; иначе выполняется
  прежняя очистка и удаление (`204`).
- **Миграция `000015`**: `stockpile_resources.item_count` ограничивается
  диапазоном `[0, 1_000_000_000]` (`CHECK`) через пересборку таблицы с
  сохранением id, внешних ключей и уникального индекса; down-миграция снимает
  `CHECK`, не восстанавливая обрезанные значения. Всего 15 пар миграций.
- **Markdown-файлы**: `content` обязателен в input DTO (`*string`):
  отсутствие/`null` → `400`, явная пустая строка `""` допускается; в ответе
  `content` остаётся строкой. Сервис проверяет лимит
  `model.MaxContentBytes = 1<<20`, пересчитывает хеш содержимого, а репозиторий
  обновляет `file_hash` и файл по новому хешу.
- **Проекты**: список возвращает `items` и `total` из одного читающего снимка
  (согласованные данные); busy/locked/unique-конфликты → `409`. При ошибке
  rollback соединение отбрасывается через `driver.ErrBadConn` (пул
  `database/sql` уничтожает его, а не возвращает в пул).
- **Участники задач**: ограниченные по времени/контексту ретраи; исчерпание
  busy-ошибок → `409`; закрытые и прочие не-busy ошибки БД остаются `500`.
- **Задачи**: `item_registry` — единственный владелец ретрая (бюджет 1 с),
  внешнего (мультипликативного) ретрая над ним нет; репозиторий `item_registry`
  при исчерпании ретраев/конфликте возвращает `regrepo.ErrConflict`, сервис
  задач отображает `regrepo.ErrConflict` в `tasks.ErrConflict`, контроллер
  возвращает HTTP `409`. Явный непустой `item_id` валидируется даже для
  чекбоксов; итоговый эффективный `item_id` проверяется для ресурсной задачи
  и перехода чекбокс→ресурс. Production-код `repository/tasks` не менялся.
- **`langseed`**: детерминированный отсортированный порядок сидирования,
  приоритет `item.*` над `block.*` сохранён (`minecraft:wheat` = `Пшеница`).
- **Администратор по умолчанию**: поведение `backend/lib/adminseed`,
  `ADMIN_NICKNAME`, `ADMIN_PASSWORD`, `APP_ENV` не менялось; предупреждение о
  небезопасных значениях `admin/admin` сохранено.

## Закрыто по повторной сверке (2026-12-25)

| Пункт | Подтверждение в коде |
| --- | --- |
| Устаревший кэш TanStack Query | `useDepositStockpileResource.ts:12-14` инвалидирует `stockpileKeys.lists()`, `stockpileKeys.detail(stockpileId)`, `stockpileResourceKeys.forStockpile(stockpileId)`; `useDepositTask.ts:11-28` инвалидирует `taskKeys.detail/lists/allPages/taskLink/editProject`, а при наличии `project_id`/`stockpile_id` — `projectKeys.lists/detail/taskLink/editPage`, `stockpileKeys.lists/detail`, `stockpileResourceKeys.forStockpile`; проверяется `shared/api/mutationInvalidations.test.tsx`. |
| Catch-all 404 и `NaN` на складе | `App.tsx:73` содержит `<Route path="*" element={<NotFoundPage />} />`; `StockpileOverviewPage.tsx:27-28,48-66` проверяет `Number.isFinite(id) && id > 0` и рендерит `Inventory`/кнопки только при `loaded`. |
| Валидация форм задач | `CreateTaskPage.tsx` и `EditTaskPage.tsx` используют `validateTaskFormFields` из `features/Task/lib/taskValidation.ts` (`parseStrictCount`/`parseTaskFormCount` проверяют целые числа в диапазоне `0..1_000_000_000`); существование `stockpile_id`/`project_id` проверяется в `repository/tasks/tasks.go` через `ensureRowExists` при создании (~строки 195-204) и обновлении (~строки 550-556, 593). |
| Обрезание списков в пикерах и `EditProjectPage` | `EditProjectPage/hooks/useProjectTasks.ts` использует `fetchAllTasks()`; `ProjectPicker/hooks/useProjectSuggestions.ts` (`fetchAllProjects`) и `StockpilePicker/hooks/useStockpileSearch.ts` (`fetchAllStockpiles`) догружают все страницы `page: 1..N` с `pageSize: 100`; тесты пикеров проверяют страницы 1 и 2. Устаревшие ссылки на несуществующие хуки опций удалены; остаточный случай `ProjectTasksList` вынесен в открытые находки. |
| Markdown-файлы: хеш и размер | `model/markdown_files/markdown_files.go` задаёт `MaxContentBytes = 1<<20`; `services/markdown_files/markdown_files.go` проверяет лимит, пересчитывает `newHash` в `Update`; `repository/markdown_files/markdown_files.go` обновляет `file_hash` в `UpdateTx` и пишет файл по новому хешу. |
| `useWithdrawStockpileResource` | Хук импортирован и используется в `widgets/Inventory/ui/Inventory.tsx:13,127` и покрыт тестами (`mutationInvalidations.test.tsx`, тесты Inventory); утверждение о его неиспользуемости удалено. |

## Открытые находки

### P0 — блокеры

1. **Операционный риск администратора по умолчанию.** `backend/lib/adminseed`
   создаёт `admin/admin`, если не заданы `ADMIN_*`; обязательной смены пароля
   при первом входе нет. Поведение `adminseed`/`ADMIN_*`/`APP_ENV` сохранено по
   контракту, предупреждение задокументировано в `README.md`/`AGENTS.md`.

### P1 — заметные дефекты

2. **Список задач в обзоре проекта ограничен 100 задачами.**
   `frontend/src/widgets/ProjectTasksList/hooks/useProjectTasks.ts:7` запрашивает
   одну страницу `{ page: 1, pageSize: 100, projectId }`; в отличие от
   `EditProjectPage` (`fetchAllTasks`) и пикеров (`fetchAllProjects`/
   `fetchAllStockpiles`) задачи сверх первых 100 не догружаются и не отображаются
   в `ProjectTasksList` (`widgets/ProjectTasksList/ui/ProjectTasksList.tsx`).

### P2 — качество/процессы

3. **SSR-хрупкость темы.** `frontend/src/features/theme/store/themeStore.ts:13-19`
   на импорте модуля читает `window.localStorage` и вызывает `applyTheme`
   (`document.documentElement.dataset.theme`); при рендере вне браузера модуль
   не загрузить.
4. **Размер чанков сборки.** `npm run lint` проходит без ошибок и предупреждений;
   `npm run build:ui` успешно собирает бандл, но Vite предупреждает о чанках
   крупнее 500 kB. Код-сплиттинг/размер бандла остаётся зоной улучшения.
5. **Мёртвый/несогласованный код.** `shared/api/stockpile.ts` (`deleteStockpile`)
   не имеет вызывающих в `frontend/src`; имя файла
   `entities/SidebarComponents/ui/sidebarButton.tsx` нарушает PascalCase из
   `AGENTS.md`.
6. **Инфраструктура.** Нет CI (`go test/vet`, `npm run build/lint/generate`), нет
   Docker/Compose и описания `--data` тома; ручное связывание в `backend/main.go`
   растёт вместе с числом фич.

### P3 — отложено решением автора (не переоткрывать без нового решения)

- Транзакции вокруг двухзаписного `Deposit`, `withdraw` не уменьшает `tasks.item_count`,
  сбой `Touch` после успешной мутации → `500` при изменившемся состоянии.
- N+1/коррелированные подзапросы в агрегатах списка складов — нормально на масштабе MVP.

## По дизайну (не баг)

- `lib.ParseID` отклоняет `id < 1` → `400` (`backend/lib/response.go:40-48`).
- Обработка `204` в `shared/api/http.ts`.
- `max_page_size = 100`, дефолтные `page=1`, `page_size=6`.
- `authguard` пускает без сессии только `/api/auth/login|logout|me` и `OPTIONS`;
  остальное требует валидную сессию; ошибки `401`/`500` разделены по контракту.
- HTTP security: `403` за Origin/`Sec-Fetch-Site`, `415` за Content-Type,
  security-заголовки на всех ответах, `Cache-Control: no-store` только на `/api`,
  статика UI сохраняет свои значения `Cache-Control`.
- gofmt-clean по построению.

## Приоритеты и план

- **A — оставшаяся стабилизация:** догрузка всех страниц или явная пагинация в
  `ProjectTasksList`, удаление `deleteStockpile` и переименование
  `sidebarButton.tsx` по PascalCase, снижение размера чанков/предупреждения
  сборки, SSR-устойчивость `themeStore`.
- **B — доработка фич:** полный CRUD проектов, редактирование задач и участников,
  страница пользователей, подтверждение удаления и восстановление soft-deleted задач.
- **C — инфраструктура и безопасность:** CI, Docker Compose, обязательная смена
  пароля администратора по умолчанию, code-splitting. Лимитер входа, CSRF/security
  middleware и тесты уже реализованы.
- **D — процессы:** поддерживать синхронизацию `README.md`/`AGENTS.md`/этого
  документа; фиксировать definition of done (`build+lint+test+generate`).

## Верификация (2026-12-25)

Проверка выполнена в worktree `fleet-fix-backend-http--7e0cd9a5631eeb2a` (ветка `fleet/fix-backend-http-hardening`, база `39af3bd`):

- `gofmt -l` по изменённым Go-файлам среза — пусто. Полный `gofmt -l .` из `backend/`
  выводит существующие неизменённые файлы вне среза (CRLF в checkout); они не
  редактировались.
- `go test ./...` из `backend/` — все пакеты прошли (`ok`), включая
  `backend/middleware/security` и `backend/internal/webui`.
- `go vet ./...` из `backend/` — без замечаний.
- `npm install --prefix frontend` — зависимости установлены; отслеживаемый
  `frontend/package-lock.json` не изменён.
- `npm run generate` — успешно.
- `npm run test:run --prefix frontend` — 77 тестовых файлов, 847 тестов прошли.
- `npm run lint --prefix frontend` — без ошибок.
- `npm run build:ui`, `npm run copy-dist` — успешно (сборка выдаёт только
  предупреждения Vite о размере чанков).
- `go test -tags ui ./...` из `backend/` — все пакеты прошли, включая
  `backend/internal/webui` и `backend/middleware/security`.
- `git status --short` — изменены только файлы в рамках среза: `README.md`,
  `AGENTS.md`, `docs/CODEBASE_REVIEW.md`, backend `main_notag.go`,
  `main_ui.go`, `main_test.go`, `main_notag_test.go`,
  `internal/webui/webui_test.go`, `middleware/security/**`,
  `frontend/src/shared/api/http.ts`, `http.test.ts` и новые `auth.test.ts`,
  `projects.test.ts`; сгенерированные `frontend/src/shared/generated/dto.ts`,
  `frontend/node_modules`, `frontend/dist`, `backend/internal/webui/dist`
  остаются gitignored.

Повторная проверка после раунда исправлений (2026-12-25):

- `gofmt -w` и контрольный `gofmt -l` для
  `backend/middleware/security/security.go` и `security_test.go` — пусто.
- `go test ./...` из `backend/` — все пакеты прошли (`ok`), включая
  `backend/middleware/security` с новыми кейсами Origin/портов.
- `go vet ./...` из `backend/` — exit 0 без замечаний.
- `git status --short` — в этом раунде изменены только
  `backend/middleware/security/security.go`, `security_test.go`, `README.md`,
  `AGENTS.md`, `docs/CODEBASE_REVIEW.md`; frontend-файлы не менялись, поэтому
  результаты ранее выполненных `npm run test:run --prefix frontend`
  (77 файлов, 847 тестов) и `npm run lint --prefix frontend` остаются
  актуальными.

## Связь с Linear

Все пункты сведены в один issue в Linear (метка `tohuman`) и ссылаются на этот документ:
<https://linear.app/vadim-petrov/issue/PTH-2/pantheonv2-codebase-review-aktualnye-nahodki-i-plan-2026-12-08>.
Предыдущий аналитический issue PTH-1 не удалялся: новый собран на его основе и дополнен
проверкой от 2026-12-08.
