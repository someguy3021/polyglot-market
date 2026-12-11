# Сессия 13 (2026-12-11): Go-бекенд: Gin+pgx — 5-й бекенд витрины

> **Суть:** витрина выросла до 5 бекендов: go (Go 1.27.5 + Gin + pgx, :8040) — все 34 операции контракта, conformance 17/17, юниты 7/7, e2e-матрица 7/7 фронтов × go, arch check 0 (ADR-016).
> **Коммиты:** 0c76d73 feat(backs): Go-бекенд go (код+обвязка+arch-модель); 0a4476a docs: ADR-016/фича 21/AGENTS/панель/roadmap; docs-коммит с README и этим логом — третьим.
> **Файлы:** +7832/−15 по 94 файлам (дифф-стат коммитов сессии)

## Что сделано

- **Разведка рынка Go** (по запросу автора): актуальный стабильный — Go 1.27.5; фреймворки — Gin ~48% (JetBrains State of Go 2026), chi ~15%, Echo ~13%, Fiber быстрый но несовместим с net/http; pgx/v5 — стандарт драйвера, консенсус продакшена zero-ORM. Итог в ADR-016 §Контекст.
- **Тулчейн** (решение автора: места мало на C:): `go1.27.5.windows-amd64.zip` → `D:\()Store\dev\_tools\go` (вне репы; карман dev-инструментов), user-level env `GOPATH=D:\()Store\dev\_tools\go\home`, `GOCACHE=...\build-cache` (иначе кэш сборки растёт на C:), `go\bin` в user PATH. Прокси proxy.golang.org доступен (200).
- **backend/go** (~25 файлов Go, модуль `polyglot-market/backend/go`): Clean 5 слоёв как spring4 — `cmd/server/main.go`, `internal/domain` (сущности, ContractError, PageMeta, Promo.RejectionReason/DiscountFor, OrderTransitions), `internal/application` (Auth/Catalog/Cart/Orders/Seller/Staff), `internal/infrastructure` (pgx-репозитории, JWT HS256, bcrypt $2y$, MinIO, превью 320×240), `internal/presentation` (gin, middleware bearer/роли/X-Cart-Token, маппинг ошибок 422 с details по json-тегам). Зависимости: gin, pgx/v5, golang-jwt/v5, x/crypto, minio-go/v7, google/uuid, x/image.
- **Юнит-тесты 7/7** — дословное зеркало `backend/nestjs/src/contract-logic.spec.ts` (промо ×5 + переходы ×2), `go test ./...` зелёный, go vet 0.
- **Conformance 17/17** против :8040 (infra:up с ретраем — WSL-docker спал; s3rver-fallback по ADR-008).
- **E2E-матрица 7/7 пар × go** — все 7 фронтов без правок (первый прогон был 5/7 из-за коллизии с ручным server.exe на :8040; чистый реран 7/7).
- **Обвязка:** `scripts/e2e-matrix.mjs` (BACKENDS.go + ветка go build/run), `scripts/doctor.mjs` (tryCmd go), `scripts/panel/apps.ts` (запись go, запуск `go run ./cmd/server --port={port}` — флаг добавлен в main).
- **Arch-модель:** 5 ролей `go/{domain,application,infrastructure,presentation,composition}` (глоб-массивы, рёбра как spring4: application→infrastructure разрешён), 40→45 ролей; canon перегенерирован; `devst analyze` + `arch check` — 0 нарушений, покрытие 57%→59%. **Роли ждут верификации автора** (правило фичи 16).
- **Доки:** ADR-016 (принят), features/21 (ТЗ R1–R6), AGENTS.md (5 бекендов, таблица +3 строки, Особенности, Проверено), панель «Сейчас», карта, roadmap 5.6.

## Грабли (для потомков)

- **bcrypt `$2y$`:** сиды пишут хэши с PHP-префиксом `$2y$` — Go x/crypto знает только `$2a$/$2b$`. При записи нормализуем `$2a$→$2y$`, при сверке обратно. Без этого login демо-аккаунтов даёт 401.
- **numeric/enum в pgx:** сканы через `::float8`/`::text`-касты в SELECT — надёжнее pgtype.Numeric.Value().
- **validator на nil-указатель:** `Line2 *string binding:"max=200"` фейлил отсутствующий line2 → нужно `omitempty,max=200`; details-имена полей из вложенных структур — рекурсивный сбор json-тегов.
- **Конфликт поле/метод:** у ContractError поле `Error` и метод `Error()` не уживаются — поле переименовано в ErrText (json-тег остался `error`).

## Сознательные отклонения от баг-в-баг паритета spring4

- Неизвестный промокод (/promo/validate и в чекауте): у spring4 NPE→500; go отдаёт 422 «Promo code not found.» (интенция NestJS, сообщение есть в его коде).
- webp-превью принимается (x/image; sharp в NestJS тоже умеет — ImageIO в spring4 нет).

## Что осталось / что всплыло

- Роли `go/*` arch-модели — верификация автора (devst-ui → вкладка Arch).
- Docker-образ, фабрика экстрактов (`extract-stack.mjs` needs правки start/README/needs-флагов), k8s-стенд для go — roadmap 5.6.
- Preexisting: 3 коммита без записей в log/ (2520bdb и др., заметка хука сессии) — долг прошлых сессий, не этой.
- `.cache/e2e-go-full.log` — полный лог прогона 7/7 (в .cache, не в git).

## Гейт закрытия сессии (фича 04 §7)

- Затронутые задачи сведены: задач нет — devst board
- Хвосты: «хвостов нет»
- Свип: факты «4 бекенда» в README/README.ru/llms.txt/docs — обновлены README-шапка? **нет**: README.md/README.ru.md/llms.txt ещё говорят «4 бекенда» — витринный пересказ отложен автору (публикация, фаза 5); docs/ и AGENTS.md обновлены.

## Дополнение 1 (2026-12-11, тот же день): README витрины

- По прямому запросу автора README.md и README.ru.md переведены на «5 бекендов»: новая секция «Бекенды» — таблица всех пяти стеков с ролями в витрине + абзац про Go (Gin ~48% рынка, pgx zero-ORM, ~4.3k строк, `$2y$`-совместимость, один статичный бинарник); юнит-строка таблицы тестов дополнена Go, e2e-строка — сноской про `--back=spring4|spring27|go`; фичи 01–21; требования — Go 1.27+. Стиль сохранён ATS-заточенный (без воды), по прецеденту коммита 2520bdb.

## Итог

- Состояние: зелёное. Юниты Go 7/7, vet 0, conformance 17/17 (:8040), e2e-матрица 7/7 × go, spec:lint 0 ошибок, юниты NestJS 7/7 (регресса нет), arch check 0, devst check — 0 ошибок / 2 пред. (обе pre-existing: стандарт v1.10 vs CLI v1.24; oq-полумигрант).
