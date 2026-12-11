# Фича: Бекенд go (Go 1.27 + Gin)

> **Статус:** актуально · **Обновлено:** 2026-12-11

**Суть:** пятый бекенд витрины — маркетплейс на Go 1.27 (Gin + pgx, порт 8040): та же общая PostgreSQL/MinIO, тот же JWT_SECRET, тот же OpenAPI-контракт, Clean из 5 слоёв.

**Ключевое:** conformance 17/17 · юниты 7/7 (зеркало ContractLogicTest) · e2e-матрица 7/7 фронтов × go · arch check 0 нарушений (5 ролей `go/*`) · тулчейн в `D:\()Store\dev\_tools\go` (вне репы)

**Связанное:** [ADR-016](../decisions/adr-016-go-бекенд-gin-pgx.md) · [ADR-002](../decisions/adr-002-общие-sql-миграции-с-node-раннером.md) · [ADR-011](../decisions/adr-011-идемпотентность-заказов-через-idempotency-key.md) · [features/01](01-openapi-контракт-и-генерация-клиентов.md) · [features/19](19-бекенд-spring4-spring-boot-4.md)

## 1. Суть и потребители

| Потребитель | Как пользуется |
|---|---|
| Рекрутер / ИИ-скринер | видит в витрине актуальный Go-стек 2026 (Gin ~48% рынка, pgx — стандарт драйвера, zero-ORM) рядом с PHP/TS/Java |
| Фронтенды (7 шт) | работают с go-бекендом без правок: контракт тот же, `--back=go` в e2e-матрице |
| Соседние бекенды | общие пользователи/товары/корзины/заказы; JWT взаимозаменяем (общий JWT_SECRET, HS256, sub, 24ч) |
| Автор | развёртка Clean на Go: domain/application/infrastructure/presentation/composition — паритет spring4 |

## 2. Сценарии

1. **Запуск:** `cd backend/go && go run ./cmd/server` (порт из env `PORT`, дефолт 8040; `--port=` для панели) — нужен Go 1.27 на PATH; тулчейн машины в `D:\()Store\dev\_tools\go`, user-env GOPATH/GOCACHE там же.
   - Реализация: `cmd/server/main.go` — композиция: Load() → pgxpool → MinIO → сервисы → gin.
2. **Проверка контракта:** `CONFORMANCE_BASE_URL=http://127.0.0.1:8040 pnpm conformance` — 17 сценариев (service/auth/catalog/cart/orders/roles/promo).
   - Реализация: все 34 операции контракта; форматы ошибок `{status, error, message, details?}`; гость по `X-Cart-Token`; Idempotency-Key (ADR-011) — транзакция с FOR UPDATE на корзину и товары.
3. **Юниты чистой логики:** `cd backend/go && go test ./...` — 7 тестов, дословное зеркало `backend/nestjs/src/contract-logic.spec.ts` (промокоды ×5, переходы статусов ×2).
   - Реализация: `internal/domain/contract_logic_test.go`; логика в `domain.Promo.RejectionReason/DiscountFor` и `domain.OrderTransitions`.
4. **Границы:** `devst analyze && devst arch check` — роли `go/{domain,application,infrastructure,presentation,composition}` в arch.model.json (ADR-014), рёбра как у spring4 (application→infrastructure разрешён — прагматичный Clean).
5. **E2E:** `pnpm e2e:matrix --back=go` — матрица сама собирает (`go build`) и поднимает бекенд, db:reset на пару; полный прогон 2026-12-11 — **7/7 пар зелёные** (все 7 фронтов × go).
6. **Картинки товара:** upload в MinIO (`/seller/products/{id}/images`) + превью 320×240 PNG (вебп поддержан через x/image — паритет sharp в NestJS).

## 3. Протокол решений

| № | Дата | Вопрос | Решение |
|---|---|---|---|
| 1 | 2026-12-11 | Фреймворк и стек Go | Gin + pgx/v5 (явный SQL), golang-jwt/v5, bcrypt, minio-go — разведка рынка, детали в [ADR-016](../decisions/adr-016-go-бекенд-gin-pgx.md) |
| 2 | 2026-12-11 | Где тулчейн при нехватке места на C: | zip в `D:\()Store\dev\_tools\go` (вне репы), GOPATH/GOCACHE рядом — выбор автора |
| 3 | 2026-12-11 | Порт | 8040 (ряд 8010/3000/8020/8030 занят) |

## ТЗ

> Источник — запрос автора (2026-12-11, дословно): «Проверь текущие "рабочие" решения рынка для Go. И напиши "еще один бекенд" для этого проекта на Go, по всем правилам репы.» + утверждённый план (ExitPlanMode, 2026-12-11).

- [x] **R1.** Разведка рынка Go (тулчейн, фреймворки, стек) с выводом в ADR — сделано: [ADR-016 §Контекст](../decisions/adr-016-go-бекенд-gin-pgx.md) · источник: запрос автора, «Проверь текущие "рабочие" решения рынка для Go» · приоритет: must
- [x] **R2.** backend/go: все 34 операции контракта, паритет spring4 (ошибки 422/401/403/404/409, гость X-Cart-Token, Idempotency-Key) — сделано: `backend/go/internal/**` · источник: «напиши "еще один бекенд" для этого проекта на Go» · приоритет: must
- [x] **R3.** Юниты 7/7 — зеркало ContractLogicTest — сделано: `internal/domain/contract_logic_test.go`, `go test ./...` зелёный · источник: «по всем правилам репы» (паритет таблицы «Окружение») · приоритет: must
- [x] **R4.** Conformance 17/17 против :8040 — сделано: прогон 2026-12-11 · источник: ADR-005 · приоритет: must
- [x] **R5.** Обвязка: e2e-матрица `--back=go`, doctor (go), панель, arch-роли + arch check — сделано: `scripts/e2e-matrix.mjs`, `scripts/doctor.mjs`, `scripts/panel/apps.ts`, `docs/architecture/arch.model.json` · источник: «по всем правилам репы» (ADR-015-паттерн) · приоритет: must
- [x] **R6.** Доки: ADR-016, features/21, AGENTS.md (таблица/Проверено), log сессии — сделано: этой сессией · источник: DoD в AGENTS.md · приоритет: must

## 4. Этапы

- [x] Тулчейн Go 1.27.5 в `D:\()Store\dev\_tools\go` + user env (GOPATH/GOCACHE/PATH)
- [x] Скелет 5 слоёв, go.mod, зависимости
- [x] Домен + 7 юнит-тестов (зелёные)
- [x] Инфраструктура (pgx, JWT, bcrypt $2y$, S3, превью) и сервисы
- [x] Presentation (gin, middleware, хендлеры) + main
- [x] Conformance 17/17 на :8040
- [x] Обвязка: матрица/doctor/панель/arch-роли (arch check 0)
- [x] E2E-смоук quasar×go
- [x] Доки (ADR, фича, AGENTS, log, панель «Сейчас»)

## 5. НЕ-цели

- Docker-образ и k8s-стенд для go — следующий ход (как в ADR-015 для Java).
- Поддержка фабрики экстрактов для `--back=go` (в `scripts/extract-stack.mjs` нужны правки start-скрипта/README/needs-флагов).
- Полная e2e-матрица 7×5 (смоук-парой доказан инвариант; полная — по требованию).
- sqlc-кодогенерация, gRPC, реактивность — вне витринного скоупа.
