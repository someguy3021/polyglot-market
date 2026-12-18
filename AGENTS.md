# AGENTS.md — Polyglot Market (megarepo витрина)

> **Суть:** точка входа для ИИ-агентов. L0-файл: читать целиком перед любой работой.
> **Связанное:** [docs/README.md](./docs/README.md) — карта и панель «Сейчас»

Монорепа-витрина «1 API — 5 бекендов (Laravel, NestJS, spring4/Spring Boot 4, spring27/Spring Boot 2.7 легаси, go/Go 1.27 + Gin) — 7 фронтов (quasar, vue2, angular, react, nuxt, next, sveltekit)»: маркетплейс с общим OpenAPI-контрактом, общей PostgreSQL и MinIO, панелью управления процессами и фабрикой автономных экстракт-репо. Тир dev-standard: T2 (dev-standard v1.28). Ключевые принципы: контракт — источник правды; активен один бекенд; явные `pnpm doctor/setup/start` без postinstall-магии; целевая платформа WSL2/Linux/macOS (Windows — только через WSL2); везде TypeScript на Node-стороне (Java и Go — витринные бекенды-исключения, ADR-015/ADR-016). Архитектура описана arch-моделью devst (ADR-014, фича 16): Clean на бекендах, FSD на фронтах — границы проверяет `devst arch check`, карта — `devst arch map`. Состояние: фазы 1–4 готовы (полный E2E-матрица 2×7 зелёная), фаза 5 «фабрика и витрина» — в работе (осталось видео и публикация — автор); Java-бекенды — сессия 12 (ADR-015), Go-бекенд — сессия 13 (ADR-016).

## Окружение (проверка перед работой)

| Что | Команда |
|---|---|
| Проверка окружения | `pnpm doctor` |
| Установка/настройка | `pnpm setup` (install + .env + infra + migrate + seed) |
| Инфраструктура (postgres+minio/s3rver) | `pnpm infra:up` / `pnpm infra:down` / `pnpm infra:reset` |
| Миграции / сиды | `pnpm db:migrate` / `pnpm db:seed [--force]` / `pnpm db:reset` |
| Линт контракта | `pnpm spec:lint` (spectral, 0 ошибок) |
| Перегенерация клиентов (Java) | `pnpm generate:clients` |
| Conformance против бекенда | `CONFORMANCE_BASE_URL=http://127.0.0.1:8010 pnpm conformance` (теги: `CONFORMANCE_TAGS=service,auth`) |
| Laravel-бекенд (:8010 локально) | `cd backend/laravel && php artisan serve --port=8010` |
| NestJS-бекенд (:3000) | `cd backend/nestjs && pnpm build && node dist/main.js` |
| Бекенд spring4 (:8020, Boot 4) | `cd backend/spring4 && mvnw spring-boot:run` (mvnw сам качает Maven; нужен JDK 17+; сборка jar: `mvnw package -DskipTests` → `java -jar target/spring4-1.0.0.jar`; ADR-015) |
| Бекенд spring27 (:8030, Boot 2.7 легаси) | `cd backend/spring27 && mvnw spring-boot:run` (код Java 8, runtime 21; ADR-015) |
| Бекенд go (:8040, Go 1.27 + Gin) | `cd backend/go && go run ./cmd/server` (флаг `--port=` для панели; нужен Go на PATH — тулчейн в `D:\()Store\dev\_tools\go`, кэши там же; ADR-016) |
| Юниты Go | `cd backend/go && go test ./...` — 7/7 (чистая логика: промокоды, переходы статусов; паритет ContractLogicTest) |
| Линт / типы (корень) | `pnpm lint` / `pnpm typecheck` |
| Панель управления (:5555) | `pnpm start` (tsx scripts/panel/manager.ts; проверено, сессия 02) |
| E2E Playwright | `pnpm --dir packages/e2e test` (channel:chrome; E2E_FRONT_URL; через pw-run.mjs — кэш в репу, не в temp) |
| E2E матрица 2×7 | `pnpm e2e:matrix` (поднимает бекенды по очереди + фронты, db:reset на пару; `--back=`/`--pairs=`) — 14/14 + сквозной кейс; Java/Go-бекенды: `--back=spring4` / `--back=spring27` / `--back=go` (ADR-015/016) |
| Полный локальный прогон | `pnpm check:all` (spectral + юниты + conformance + E2E живой пары) |
| Мусор тестов в temp ОС | `node scripts/check-temp.mjs` (`--clean` — удалить найденное; следы проекта в %TEMP% = красный) |
| Матричный тест фабрики | `node scripts/test-extracts.mjs` (14 экстрактов в .cache/extract-matrix, состав+git+lockfile) — 14/14 |
| Смоук docker-образов фронтов | `node scripts/test-docker-fronts.mjs` (`--front=<имя>`; нужна живая infra:up) — 7/7 |
| k8s-стенд (kind, фича 18) | `pnpm k8s:up` / `pnpm k8s:down` / `pnpm k8s:status` — витрина http://localhost:8080 (SPA + /api → NestJS + /api/laravel → Laravel), Grafana http://localhost:8180, postgres :55432, S3 :59002; работает на WSL2 (win32) и нативном docker (linux/macOS) |
| Нагрузочный прогон k8s (k6 + HPA) | `pnpm k8s:load` (после k8s:up; таймлайн реплик nestjs 1→5, laravel 1→3; 2 мин) |
| Юниты Laravel | `cd backend/laravel && vendor/bin/phpunit tests/Unit` — 7/7 |
| Юниты NestJS | `pnpm --dir backend/nestjs test` (vitest) — 7/7 |
| Юниты всех бекендов | `pnpm test` (node scripts/test-units.mjs — Laravel/NestJS/Go одной командой, шаг без окружения — честный skip; сессия 14) |
| Arch-линтинг границ (фича 16) | `devst arch check` (перед ним `devst analyze` — индекс кода; модель docs/architecture/arch.model.json, ADR-014) — 0 нарушений |
| Карта архитектуры (фича 17) | `devst arch map [--json]` (роли/потоки; в devst-ui — вкладка Arch, PNG-экспорт) |
| Глоссарий проекта (фича 26) | `devst glossary show|check|generate` (канон docs/glossary.model.json, генеримка docs/glossary.md; гипотезы ждут автора: `devst glossary confirm <term>`) |
| Поиск по докам (фича 25) | `devst docsearch "запрос"` (гибрид FTS+вектора; после больших правок — `devst docsearch index`, состояние — `docsearch status`) |
| Метрики кода (фича 31) | `devst stats [--json]` (объёмы по ролям/форматам; `stats save` — снапшот в память, `stats trend|quality|cohorts`) |
| Тест-память (фичи 28/29) | прогоны пишутся в tests.db подключенными стеками; здесь wire не подключён (монорепа: детект видит только корень) — статусы `devst test wire --check`, ретеншн `devst test compact` |
| Фабрика экстрактов | `pnpm extract --front=<имя> --back=<имя> [--ci] [--dry-run]` |

Особенности: **порты этой машины** — laravel на 8010 (8000 занят соседним docker-проектом `engineering-family`, см. ADR-009), nestjs 3000, spring4 8020, spring27 8030 (ADR-015), go 8040 (ADR-016), панель 5555 (план), postgres 5432, s3 9002 (console 9003); k8s-стенд — витрина 8080, postgres 55432, S3 59002 (фича 18, ADR-012). Инфра живёт в WSL-docker (дистрибутив Ubuntu-24.04); при недоступности образа MinIO — s3rver-fallback на :9002 (ADR-008), в k8s-стенде S3 — s3rver-образ pm-s3rver; WSL-docker циклится при простое — `infra:up` может упасть первым прогоном (s3 не успевает), ретрай после `infra:down` лечит. Реестры машины: docker.io и GitHub доступны, ghcr.io заблокирован (поэтому kind, а не k3d), proxy.golang.org доступен. Демо-аккаунты всех ролей `*@demo.dev` / пароль `password` (сидами). Схема БД меняется ТОЛЬКО общими SQL-миграциями `shared/db/migrations` (ADR-002); artisan-миграции и TypeORM synchronize запрещены. Сгенерированный SDK `packages/api-client` коммитится; перегенерация требует Java (ADR-004). Секреты — только локальные `.env`; JWT_SECRET общий у всех пяти бекендов (токены взаимозаменяемы, проверено). Windows-native не поддерживается — WSL2 (ADR-009). Maven в систему не ставится — каждый Java-бекенд несёт wrapper `mvnw` (сам скачивает Maven; системный кэш в `~/.m2`). Go в систему не ставится — тулчейн распакован в `D:\()Store\dev\_tools\go` (вне репы, карман dev-инструментов автора), user-level env `GOPATH`/`GOCACHE` — туда же (кэши Go иначе растут на C:), `go\bin` в user PATH (ADR-016).

_Проверено: 2026-12-18 (сессия 14: апгрейд dev-standard v1.10→v1.28 — обвязка/хуки на деплой-бинарь, devst.json (фичи on/errorLog/actor/ru), реестр вместо open-questions (T-1…T-4), team/glossary/invariants/links, корневой `pnpm test` (юниты 3 бекендов зелёные), тир-метки v1.28; ранее сессия 13: Go-бекенд go (Go 1.27.5/Gin/pgx, :8040) — ADR-016; юниты Go 7/7 (`go test ./...`), go vet 0, conformance 17/17 на :8040, e2e-матрица 7/7 пар × go, arch check 0 (роли go/*, покрытие 59%); ранее сессия 12: Java-бекенды spring4 (Boot 4.1.2/JDK 21, :8020) и spring27 (Boot 2.7.18, код Java 8, :8030) — ADR-015; conformance 17/17 × 2, e2e quasar×spring4 5/5, quasar×spring27 5/5; сборка обеих через mvnw, `mvn package -DskipTests` зелёный; ранее сессия 11: arch-модель devst — ADR-014, 26 ролей, Clean бекенды / FSD фронты; юниты 7/7 × 2, conformance 17/17 × 2, arch check 0 нарушений, e2e-матрица 14/14; локальный `next build` на этой машине падает EPERM/symlink (прехат, stash-тестом доказан) — next проверяется `tsc --noEmit` + docker/CI в Linux; ранее сессии 02–10: infra/migrate/seed/conformance/E2E-матрица 2×7, docker-образы 7/7, панель, фабрика 14/14, фаза 6 целиком (k8s, HPA, наблюдаемость, ночная kind-джоба); WSL-docker с Windows-якорём циклится при простое — infra:up может потребовать ретрай, k8s:up сам поднимает всё)._

_Таблица — канон: любой тест/скрипт проверки, существующий в репе, обязан быть здесь.
Нашёл скрипт, которого нет в таблице, — это док-долг: внеси. Пометку «Проверено»
обновляй при изменении манифестов (package.json/go.mod/composer.json/Makefile/…) —
линт сверяет её с mtime; календарный максимум — раз в квартал._

## Соседние репозитории

| Репо | Роль в окружении | Наша? | Менять можно? |
|---|---|---|---|
| `../zcode` | harness/инструменты агента, где живёт CLI devst | да (инфраструктура) | **нет в рамках этой репы** — только чтение |
| `../zcode/devst` | CLI dev-standard (`dist/sea/devst.exe`) | да (инструмент) | **нет** — read-only; обновления через его собственный процесс |
| `../figma-dump`, `../deepseek_harness`, `../claude` | посторонние проекты соседней папки | нет | **нет — read-only** |

Правила: чужие репы не изменяем никогда; экстракты фабрики (фича 16) создаются СОСЕДНИМИ папками (`../<имя>`) — это выход репы, не соседи.

## Уровни чтения

- **L0 (всегда):** этот файл + [docs/README.md](./docs/README.md).
- **L1 (при взятии задачи):** шапки релевантных доков по карте + последний `docs/log/` +
  активные вопросы — реестр задач (`devst board`; открытые записи open-questions.md
  мигрированы в T-1…T-4, файл — надгробие).
- **L2 (по необходимости):** тела доков, опции ADR, протоколы решений. Шапки — до тел.

## Как искать

1. Тема → карта в `docs/README.md` → шапка → тело.
2. Символ/файл кода → grep по имени в `docs/`.
3. «Что сейчас» → панель «Сейчас» + последний log.

## Правила

- Язык: идентификаторы — английский; комментарии и доки — русский.
- **Подробные логи — обязательны (требование автора, 2026-10-19):**
  1. Лог сессии в `docs/log/` фиксирует хронологию работы: какие команды гонялись, какие
     ошибки упали (с дословными сообщениями/кодами), как чинились, какие прогоны и с какими
     числами зелёные. Не «настроил инфраструктуру», а «infra:up упал: pull access denied для
     minio/minio → s3rver-fallback на :9002, креды minioadmin через реестр аккаунтов».
  2. Факты о тестах и проверках — в activity-журнал: `devst log add tests.green "..." --ref путь`.
     Агент пишет факты (зелёный/красный), вердикты человека не сочиняет.
  3. Грабли окружения, которые переживут сессию, — в ADR «Последствия/Дополнения» и в лог.
- Стиль кода: `docs/architecture/NN-code-style.md` **[обязательно для агентов]** (появится в фазе 1).
- Архитектуру менять только с ADR — в момент решения.
- Требования автора фиксируются дословно, протоколом решений в фича-доке (источник — опрос из 40 вопросов, 2026-10-19).
- Каждый новый эндпоинт контракта = conformance-кейсы в том же PR (ADR-005).
- Если есть docs/ui-freeze.md — его статусы абсолютны: 🔒🔒 не редактировать вообще
  (спроси автора), 🔒 — только убедившись, что автор этого хочет.
- Ссылки на код в доках — от корня репы, имена символов.

## После работы (Definition of Done)

- [ ] Тесты из таблицы «Окружение» прогнаны и зелёные (e2e — если затронут UI/интеграции).
- [ ] Запись/дополнение в `docs/log/` (что сделали, коммиты, что осталось).
- [ ] Чекбоксы `docs/roadmap/` и TODO-секции `docs/architecture/` обновлены.
- [ ] Архитектурное изменение → ADR + строка в карте.
- [ ] Новые вопросы → `docs/open-questions.md`.
- [ ] Панель «Сейчас» в `docs/README.md` обновлена.
