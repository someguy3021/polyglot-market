# Сессия 14 (2026-12-18): апгрейд dev-standard v1.10 → v1.28: обвязка, миграции, новые канон-объекты

> **Суть:** репа переведена на dev-standard v1.28 (CLI уже был свеж — v1.28 от 18:31 деплоя сессии 92 devst): обвязка/хуки перезалиты на деплой-бинарь, state-семантики v1.14 приняты (легаси-db удалены), open-questions → реестр (T-1…T-4 + надгробие), новые канон-объекты (devst.json, team, glossary, invariants, links), корневой `pnpm test`, тир-метки v1.28.
> **Коммиты:** docs+chore: апгрейд dev-standard v1.10→v1.28 (сессия 14) — единый коммит, включает этот лог (см. HEAD).
> **Файлы:** см. коммит

## Что сделано

1. **Диагностика.** Деплой-бинарь `D:/()Store/_tools/devst/devst.exe` — v1.28; монорепа devst (`D:/AI_Cwork/zcode/devst`, ветка master) на HEAD `2eba412`, `0 0` с origin — обновлять код нечего. Чексумма md5 деплой-`devst.exe` = сборке `ui/src-tauri/target/release/devst.exe` (`e3e3651e…`) — деплой идентичен свежей сборке (последний кодовый коммит 889dafa 18:29:59 < сборка 18:31; после — только docs). `devst check`: 0 ошибок, 2 предупреждения (стандарт-устарел v1.10 vs v1.28; оq-полумигрант) + arch warn.

2. **Обвязка харнесса.** `devst integrations install` из деплой-бинаря — 21 шаг ✓ (скилл, 12 команд — новые docs-verify/test-triage/loop, 4 хука в D:/ZCODE_Data/.zcode, config-мерж с бэкапом `.bak-devst`, refspec `+refs/devst/*:refs/devst/*`). `devst doctor`: 18 ✓ / 0 ошибок; предупреждение «WAL не пуст — чекпоинт на следующем коммите» — штатное.

3. **Хуки репы.** Старый pre-commit звал сборочный путь `dist/sea/devst.exe`; `hook install` его не перезаписал («уже стоит») → `hook remove` + `hook install`. Теперь pre-commit и post-commit зовут деплой-путь; post-commit — чекпоинт state + тихий синк (ADR-038/041), warn-режим.

4. **Миграции.** `devst migrate --repo-lang ru` → создан `devst.json` (1 изменение). `migrate-state` честно отказал: state-реф уже есть — импорт выполнен 2026-12-10 (сессия 13, коммит state-рефа `devst migrate-state: импорт registry.db/activity.db — задач 0, событий 158`). Сверил содержимое (read-only sqlite: registry.db tasks 0 / feature_items 35 = 35 в state; activity.db 122 события, все ≤ 2026-10-30) → `git rm docs/registry.db docs/activity.db` (легаси, суперседятся).

5. **Реестр вместо open-questions.** 4 активных вопроса → задачи реестра: T-1 (имя/бренд, obj README.md), T-2 (озвучка видео), T-3 (состав публикуемых экстрактов), T-4 (пробелы devst arch-тулзы, obj arch.model.json; в body факт: deploy-модель фичи 18 частично закрывает пункт про топологию). `docs/open-questions.md` → надгробие-указатель (по образцу надгробия самого devst), решённые вопросы сохранены. Панель «Сейчас» обновлена: «Задачи: 4 открытых», «Горячее: реестр задач».

6. **Новые канон-объекты.**
   - `devst.json`: lang ru, actor @author, errorLog errors (фича 19 включена), все 11 фич явно `on` (canon-check, registry-board, links, freeze-ui-check, reminders, bugs, mcp, code-graph, code-git, code-health, docs-search).
   - `docs/team.md` (фича 09): соло, @author = someguy3021 с 2026-10-19.
   - `docs/glossary.model.json` + `docs/glossary.md` (фича 26): 8 терминов (Товар, Заказ, Корзина, Промокод, Роль пользователя, Контракт, Conformance, Экстракт) — все `hypothesis`, ждут `devst glossary confirm` автора (ADR-044: домен-первичный ритуал — сущности от автора; детект-кандидаты оказались частотным шумом, вторичный слой).
   - `docs/invariants.md` (фича 27): INV-1 file-exists/AGENTS.md, INV-2 map-panel-fresh, INV-3 glossary-sync — `docs verify` 3/3 proved, покрытие 100%. Первоначальный INV-2 (probe standard-sync) удалён до коммита: probe ждёт `src/util.ts`/`docs/standard/README.md` (devst-специфика), в этой репе unsupported.
   - `docs/links.json` (фича 17 этап 3): сосед devst (producer), пин standard-readme → `../zcode/devst/docs/standard/README.md`; `links check` ок (взаимность — нет, сосед нас не заявил; логи соседа видны: сессии 88–92).

7. **Тест-память (фичи 28/29).** `test wire --check` с корня и из подпакетов — «стеков не найдено». Причина (по src devst): детект читает манифесты только корня (go.mod должен быть в корне) и обходит файлы с капом 5000 — на этой репе кап съедает `backend/laravel/vendor` (vendor нет в WIRE_SKIP), до `backend/nestjs/vitest.config.ts` (глубина 2) и `backend/go/go.mod` обход не доходит. Per-test запись честно НЕ подключена — фидбек автору devst (пополнение T-4-стиля «пробелы тулзы»). Практичный шаг: добавлен корневой `pnpm test` (scripts/test-units.mjs, фан-аут юнитов 3 бекендов в стиле check-all, честный skip без окружения) — закрывает напоминание «команды запуска не видно».

8. **Индексы и метрики.** `devst analyze` — переиндексация (последняя была на 1d341ea/30.10). `devst stats save` — снапшот #1 «—» @ 2bca3b6, 38667 строк (базовый для `stats diff`). `devst docsearch index` — проиндексировано 69, чанков 475, векторов 468; смоук `docsearch "промокод"` — hybrid, движок bge-m3-q8_0-gguf-cuda (cuda, deploy), семантика + связки работают.

9. **Arch.** `arch check` — 1 warn `canon-drift` (02-arch-roles.md разошёлся с arch.model.json) → `devst arch canon` перегенерировал; `arch check` — 0 нарушений, непокрытых 359, покрытие 62%.

10. **Доки.** AGENTS.md: тир T2 (dev-standard v1.28), таблица «Окружение» +5 строк (pnpm test, глоссарий, docsearch, stats, тест-память), L1 → реестр (`devst board`) вместо open-questions, «Проверено» 2026-12-18 (package.json менялся). docs/README.md: Обновлено/Тир v1.28. package.json: description 4→5 backends (дрейф от сессии 13), скрипт test.

## Что осталось / что всплыло

- Гипотезы глоссария ждут автора: `devst glossary check` → `devst glossary confirm <term>` (или reject).
- ТЗ-пункты фич 14/15/16 ждут верификации автора (0/4, 0/3, 0/4, 54д) — агенту запрещено (verify-inbox / `devst feature verify`).
- Тест-wire per-test не подключён (монорепа: vendor в капе детекта, go.mod не в корне) — кандидат в фидбек автору devst; пока `pnpm test` даёт только сводный факт (не per-test).
- Хвосты: «хвостов нет» — задачи T-1…T-4 открытые и ждут решений автора (как и были открытыми вопросами).

## Гейт закрытия сессии (фича 04 §7)

- Затронутые задачи сведены: T-1…T-4 созданы этой сессией (миграция open-questions) — devst board
- Хвостов нет
- Свип: коммиты сессии делают неправдой: docs/README.md панель (обновлена `status`), AGENTS.md уровни чтения (обновлён), README.ru.md не затронут (числа бекендов не менялись)

## Итог

- Состояние: юниты 3 бекендов зелёные (laravel OK 7 tests/14 assertions; nestjs vitest 7/7; go test ok — 18:15–19:15); `arch check` 0 нарушений (62%); `devst check` — 0 ошибок; `docs verify` 3/3 proved; `links check` ок; docsearch hybrid (cuda) 475 чанков; stats снапшот #1 сохранён.
