# Codebase Review — актуальное состояние

Дата проверки: 2026-12-08. Первый аудит — 2026-11-28 (результат зафиксирован коммитом
`81c5219`). Настоящая редакция сверяет старые находки с текущим кодом и дополняет их новыми.

Область: всё дерево `pantheonv2` — `backend/`, `frontend/`, корневые `README.md`, `AGENTS.md`,
`.gitignore`, `docs/` и состояние git.

## Состояние на дату проверки

- Ветка `master` == `origin/master` (`github.com/VadimP22/pantheonv2`), HEAD `ddf6156`,
  11 коммитов, рабочее дерево чистое. В старом отчёте значилось «3 коммита, remote нет,
  правки не закоммичены» — это уже не так.
- Backend: Go 1.25.7, SQLite (`modernc.org/sqlite`), golang-migrate (13 пар миграций),
  11 доменных контроллеров, 35 маршрутов с префиксом `/api`, сессионная аутентификация
  (bcrypt + cookie, `authguard` с fail-closed), сидирование локализаций из встроенного
  `ru.json` (`backend/lib/langseed`), сидирование администратора, markdown-файлы в `DATA_DIR`.
- Frontend: React 19 + Vite 8 + TypeScript ~6, FSD-слои, TanStack Query + Zustand,
  `ItemPicker` с серверным автодополнением, страницы проектов/задач/складов/объявлений,
  фильтры «мои задачи» и поиск проектов, участие в задачах, тёмная тема.
- Новые переменные окружения (`ADMIN_NICKNAME`, `ADMIN_PASSWORD`, `APP_ENV`, `DATA_DIR`)
  появились в коде, но не описаны ни в `README.md`, ни в `AGENTS.md`.

## Резюме

Сборки зелёные, но проект живёт без единого теста и без защиты от регрессий: коммит `ddf6156`
удалил два единственных тестовых файла. Самая заметная пользовательская проблема —
неполная инвалидация TanStack Query после внесения ресурсов. Свежий клон не соберётся без
`npm run generate`, потому что сгенерированные типы лежат в `.gitignore`. Ряд пунктов
старого отчёта закрыт; часть закрытых формулировок была неточной и исправлена ниже.

## Закрыто после 28.11 (не переоткрывать)

| Старый пункт | Статус сейчас |
| --- | --- |
| 1, 2 — слоистость tasks и конвертеры Model↔DTO | Закрыто в `0d5367b`: `model/tasks`, `services/tasks`, `controller/tasks.go:213` (`toCreateModel`), `dto/tasks.go` не знает модель. |
| 7 — `GetByStockpileAndItem` + связывание | Закрыто в `0d5367b`: `repository/stockpile_resources`, `services/stockpile_resources`. |
| `DELETE /api/tasks/{id}` и кнопка удаления | Закрыто в `81c5219` (мягкое удаление) + `frontend/src/widgets/TasksList/hooks/useDeleteTask.ts`, подключён в `TasksList.tsx:7,22,66`. |
| `item_localizations` «наполовину построена» | Закрыто: `156486a` заменил старые repo/service на `item_registry` + `GET /api/loc/{lang}/{item}`; `81c5219` добавил `langseed` с встроенным `ru.json`, `POST /api/itemcompletions`; фронтенд потребляет `/api/loc` через `features/localization/hooks/useItemLocalization.ts`. |
| `InventorySlot.tsx` «никогда не импортируется» | Ложная находка: `InventorySlotWithItem.tsx:2,25` импортирует и использует его с первого коммита `498828e`. |
| ESLint «нет react-плагинов» | Частично закрыто в `d24b273`: подключены `eslint-plugin-react-hooks` и `react-refresh`; type-aware конфигурация (`recommendedTypeChecked`) по-прежнему не включена. |
| `.gitignore` не покрывает `backend.db` | Закрыто: корневой `.gitignore:13` содержит `backend/*.db`. |
| Тема: «AGENTS.md обещает prefers-color-scheme» | Ложная формулировка: в текущем `AGENTS.md:137-139` нет `prefers-color-scheme`; реализация соответствует документации (`[data-theme='dark']` + localStorage). Остаётся только SSR-риск чтения `window` на импорте. |

Пункты старого отчёта 3 (дрейф комментариев модели), 4 (транзакции deposit), 5 (withdraw не
трогает `tasks.item_count`), 6 (Touch после мутации) и 8 (мёртвые `List`/`GetByID`, N+1)
остаются отложенными решением автора — переоткрывать только по отдельному решению.

## Открытые находки

### P0 — блокеры

1. **Ноль тестов, регрессия тестов.** `ddf6156` удалил
   `backend/repository/task_participants/task_participants_test.go` (113 строк) и
   `backend/services/task_participants/task_participants_test.go` (123 строки). Сейчас
   `go test ./...` сообщает `no test files` во всех пакетах; `*.test.ts` тоже нет.
   Не защищены самая свежая функциональность (участники, поиск/filter), а также
   инварианты депозита/снятия и soft-delete.
2. **Устаревший кэш TanStack Query.**
   - `frontend/src/features/Stockpile/hooks/useDepositStockpileResource.ts:12-14` инвалидирует
     только `stockpileResourceKeys.list(stockpileId)`; не инвалидируются `stockpileKeys.list`
     и `stockpileKeys.detail` → счётчики «предметов/типов» на `StockpilesPage` и заголовок
     на `StockpileOverviewPage` остаются старыми.
   - `frontend/src/features/Task/hooks/useDepositTask.ts:11-13` инвалидирует только
     `taskKeys.all`; не инвалидируются `stockpileResourceKeys` и `stockpileKeys` →
     инвентарь склада после депозита в задачу устаревает.
3. **Онбординг сломан на чистом клоне.** 24 файла импортируют
   `shared/generated/dto.ts`, но каталог `frontend/src/shared/generated/` в `.gitignore:10`.
   `README.md:48-52` говорит делать `npm run generate` «после изменений в backend/dto», а не
   как обязательный шаг после `npm install`; без генерации `npm run build` падает.
4. **Эксплуатационная безопасность.** `backend/lib/adminseed/adminseed.go:15-19` создаёт
   `admin/admin`, если нет `ADMIN_*`; нет обязательной смены пароля при первом входе,
   rate-limit на `/api/auth/login`, CSRF-политики для cookie-сессий. `Secure` выставляется
   только при `APP_ENV=production` (`controller/auth/auth.go:102`), `DATA_DIR` и размер
   markdown-контента нигде не ограничены.

### P1 — заметные дефекты

5. **Нет catch-all 404 в `frontend/src/App.tsx:24-48`.** Несовпавший путь рендерит пустой
   `AppLayout`. `/stockpiles/abc` даёт `NaN`: `StockpileOverviewPage.tsx:14` показывает
   «Некорректный идентификатор», но всё равно рендерит `<Inventory stockpileId={NaN}>` и
   кнопку «Внести ресурс» (`:32-42`), хотя `useStockpile` запрос отключает (`:10`).
6. **Валидация форм.** `CreateTaskPage.tsx:78-79` шлёт `Number('') === 0` для
   `item_count`/`target_item_count`; нет проверки на положительность, имя проверяется только
   на бэкенде (`services/tasks/tasks.go:75-77`), существование `stockpile_id` сервис
   сознательно не проверяет (`:71-73`).
7. **Молчаливое обрезание списков.** `useStockpileOptions.ts:8-9`,
   `useProjectsOptions.ts:11-12`, `useProjectTasks.ts:7` запрашивают `pageSize: 100` —
   это максимум бэкенда (`backend/lib/response.go:15`); всё, что выше 100 складов/проектов/
   задач проекта, в выпадающих списках не появляется.
8. **Markdown-файлы.** `services/markdown_files/markdown_files.go:57-68` при `Update` не
   пересчитывает `file_hash`, поэтому имя файла `<hash>.md` и колонка `file_hash` перестают
   соответствовать содержимому; размер контента не ограничен ни сервисом, ни репозиторием
   (`repository/markdown_files/markdown_files.go:109-116`).

### P2 — качество/процессы

9. **SSR-хрупкость темы.** `frontend/src/features/theme/store/themeStore.ts:24-26` читает
   `window.localStorage` и трогает `document` на импорте модуля; при рендере вне браузера
   модуль не загрузить. (Расхождение с AGENTS.md по `prefers-color-scheme`, указанное в
   старом отчёте, не подтвердилось.)
10. **Рассинхронизация документации.** `AGENTS.md` всё ещё говорит «коммитов и remote пока
    нет»; `README.md:54-67` описывает только API складов (нет auth/projects/tasks/
    announcements/participants/markdown); `frontend/README.md` — дефолтный шаблон Vite;
    `docs/CODEBASE_REVIEW.md` до этой правки был на 10 дней устаревшим.
11. **Качество сборки.** `npm run lint` — 0 ошибок, 1 warning:
    `features/itemCompletions/ui/ItemPicker.tsx:66` (`react-hooks/exhaustive-deps`, `items`
    пересоздаётся каждый рендер). `npm run build` успешно, но `dist/assets/index-*.js`
    ≈ 709 kB (>500 kB) и 13 предупреждений `INEFFECTIVE_DYNAMIC_IMPORT` для `@imumd/mcicons`
    (dynamic import в `minecraftIconMap.ts` перекрывается статическими импортами в Sidebar,
    OverviewCards и др.).
12. **Мёртвый/несогласованный код.** `features/Stockpile/hooks/useWithdrawStockpileResource.ts`
    и `shared/api/stockpile.ts:79` (`deleteStockpile`) не имеют вызывающих. Имя файла
    `entities/SidebarComponents/ui/sidebarButton.tsx` нарушает PascalCase из `AGENTS.md`.
13. **Инфраструктура.** Нет CI (`go test/vet`, `npm run build/lint/generate`), нет Docker/
    Compose и описания `--data` тома; ручное связывание в `backend/main.go:119-177` растёт
    вместе с числом фич.

### P3 — отложено решением автора (не переоткрывать без нового решения)

- Транзакции вокруг двухзаписного Deposit, `withdraw` не уменьшает `tasks.item_count`,
  сбой `Touch` после успешной мутации → 500 при изменившемся состоянии.
- N+1/коррелированные подзапросы в агрегатах списка складов — нормально на масштабе MVP.

## По дизайну (не баг)

- `lib.ParseID` отклоняет `id < 1` → 400 (`backend/lib/response.go:40-48`).
- Обработка 204 в `shared/api/http.ts:26-28`.
- `max_page_size = 100`, дефолтные `page=1`, `page_size=6`.
- `authguard` пускает без сессии только `/api/auth/login|logout|me` и OPTIONS; остальное
  требует валидную сессию.
- gofmt-clean по построению.

## Приоритеты и план

- **A — стабилизация (рекомендуется, ~1-2 дня):** вернуть/написать тесты, починить
  инвалидацию кэша, добавить `npm run generate` в онбординг, catch-all 404, валидацию
  `CreateTaskPage`, убрать lint-warning и мёртвый код.
- **B — доработка фич (~2-4 дня):** полный CRUD проектов (сейчас create/get/list),
  редактирование задач и участников, страница пользователей, подтверждение удаления
  и восстановление soft-deleted задач.
- **C — инфраструктура и безопасность (~2-3 дня):** CI, Docker Compose, обязательная смена
  пароля admin, лимит markdown, rate-limit/CSRF, code-splitting.
- **D — процессы (~0.5 дня):** синхронизировать `AGENTS.md`/`README.md`/этот документ,
  разнести пункты по issue, зафиксировать definition of done (`build+lint+test+generate`).

## Верификация (2026-12-08)

- `git status --porcelain=v1 -uall` на момент проверки — пусто (после проверки изменён только
  этот документ); `git log --oneline -12` — HEAD `ddf6156`, `master` == `origin/master`.
- Из `backend/`: `go build ./...`, `go vet ./...` — exit 0; `go test ./...` — exit 0,
  но `no test files` во всех пакетах.
- Из `frontend/`: `npm run build` — exit 0 (chunk `index-*.js` 709.16 kB, 13 warnings
  `INEFFECTIVE_DYNAMIC_IMPORT`); `npm run lint` — 0 ошибок, 1 warning (`ItemPicker.tsx:66`);
  `npm run generate` — exit 0.
- Сверка выполнялась по исходникам: `App.tsx`, хукам мутаций, `keys.ts`, `CreateTaskPage`,
  `themeStore.ts`, `eslint.config.js`, контроллерам/сервисам/репозиториям бэкенда, миграциям,
  `README.md`, `AGENTS.md`, `.gitignore`.

## Связь с Linear

Все пункты сведены в один issue в Linear (метка `tohuman`) и ссылаются на этот документ:
<https://linear.app/vadim-petrov/issue/PTH-2/pantheonv2-codebase-review-aktualnye-nahodki-i-plan-2026-12-08>.
Предыдущий аналитический issue PTH-1 не удалялся: новый собран на его основе и дополнен
проверкой от 2026-12-08.
