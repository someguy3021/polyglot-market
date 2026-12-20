# Polyglot Market

**One API contract — five backends — seven frontends.** A marketplace with a single OpenAPI contract: the same store, the same PostgreSQL database, the same feature set — implemented five times on the backend (Laravel, NestJS, Spring Boot 4, Spring Boot 2.7, **Go**) and seven times on the frontend (Vue 3 + Quasar, Vue 2, Angular, React, Nuxt, Next.js, SvelteKit). Automated conformance and end-to-end suites verify that every frontend runs against every backend without a single code change — demonstrating with executable tests that the framework choice is an interchangeable detail.

> **Status: complete.** All development phases are delivered and the full test matrix is green. The codebase is actively maintained, with targeted improvements applied as needed.

## The idea

- **Contract-first.** `shared/api-spec/openapi.yaml` is the single source of truth. Every application communicates through it; a conformance suite verifies all five backends answer it identically.
- **One active backend at a time.** Stop one, start another — the same frontend, the same data, zero code changes.
- **A real domain.** Not a todo-list: a marketplace with four roles — buyer, seller, moderator, admin — guest carts with merge-on-login, promo codes, shipping methods, order lifecycle, idempotent checkout, and image uploads to S3-compatible storage.
- **Managed runs.** `pnpm doctor && pnpm setup && pnpm start` — a web control panel boots any backend/frontend combination with live logs.
- **Containers where they belong.** PostgreSQL + MinIO always run in containers; application processes run natively (WSL2 / Linux / macOS). Ready-made Docker images cover every "1 frontend + 1 backend" pair.
- **Production-grade stand.** A local Kubernetes environment (kind) with ingress, health probes, HPA autoscaling and a Prometheus/Grafana/Loki observability stack, load-tested with k6.
- **Enforced architecture.** Clean Architecture on every backend, Feature-Sliced Design on every frontend — boundaries checked by automated arch-linting (0 violations).
- **The extract factory.** `pnpm extract --front=react --back=nestjs` turns this monorepo into a standalone repository for a single stack, with a committed lockfile; the factory itself is covered by a 14-case verification matrix.

## Backends

Five interchangeable implementations of the same 34-operation contract — pick by taste, not by lock-in:

| Backend | Stack | Why it's in the showcase |
|---|---|---|
| `laravel` :8010 | Laravel 12 · PHP 8.4 · Eloquent | The dominant PHP framework, as used across half the web |
| `nestjs` :3000 | NestJS 11 · Node · TypeScript · TypeORM | Enterprise TypeScript API with DI, guards and interceptors |
| `spring4` :8020 | Spring Boot 4.1 · Java 21 · virtual threads (Loom) | The modern Java enterprise stack, blocking code without thread pools |
| `spring27` :8030 | Spring Boot 2.7 · Java 8 sources | The legacy `javax.*` profile still running in most enterprises |
| `go` :8040 | Go 1.27 · Gin · pgx | The current Go mainstream — see below |

**The Go backend** (`backend/go`) is the freshest exhibit. It is built on the stack the Go market actually converged on in 2026: **Gin** — the most widely used Go web framework (~48% adoption) — over **pgx**, the standard PostgreSQL driver, with explicit SQL instead of an ORM. The full marketplace lives in ~4.3k lines of dependency-light Go: the same five-layer Clean Architecture as the Java backends, JWTs interchangeable with every other backend (shared secret, HS256), guest carts, idempotent checkout in a single `FOR UPDATE` transaction, bcrypt auth compatible with the Laravel-seeded `$2y$` hashes, and image uploads with server-side thumbnails to MinIO. One static binary, goroutine per request, zero migrations of its own — the shared SQL schema is the only source of structure.

## Testing

| Suite | Command | Current result |
|---|---|---|
| Contract conformance | `pnpm conformance` | 17/17 per backend |
| Unit tests (Laravel, NestJS, Go) | `vendor/bin/phpunit tests/Unit` · `pnpm --dir backend/nestjs test` · `cd backend/go && go test ./...` | 7/7 each |
| E2E matrix (backend × frontend) | `pnpm e2e:matrix` | 14/14 pairs |
| Docker images (frontends) | `node scripts/test-docker-fronts.mjs` | 7/7 |
| Extract factory matrix | `node scripts/test-extracts.mjs` | 14/14 |
| Architecture boundaries | `devst arch check` | 0 violations |

Full local run: `pnpm check:all` (spec lint + unit + conformance + live-pair E2E). Java and Go backends join the matrix on demand — `pnpm e2e:matrix --back=spring4` / `--back=spring27` / `--back=go` (7/7 frontends each).

## The codebase in numbers

One marketplace, five backends, seven frontends — and here is what that actually weighs (snapshot via `devst stats`, HEAD `418021a`, 2026-12-20):

> **~90,000 lines in the repository — ~71,500 of them actual code.**

- **~38,700 lines written by human hands** across 546 tracked files — **~32,700 of them code**, in **ten-plus languages and formats**.
- The other **~38,800 code lines are OpenAPI-generated clients**: a machine wrote them, and we only hold them accountable — conformance 17/17.

Every major stack gets a full production-grade implementation of the same 34 operations:

| Language / stack | Where it lives | Files | Lines of code |
|---|---|---|---|
| TypeScript | NestJS backend, all 7 frontends, control panel, tooling | 119 | 6,858 |
| Java | Spring Boot 4 **and** Spring Boot 2.7 backends | 76 | 5,346 |
| Go | The Go backend (Gin + pgx) | 31 | 3,572 |
| YAML | The OpenAPI contract, Kubernetes manifests, CI | 27 | 3,532 |
| JavaScript | Panel & extract-factory scripts, tooling | 43 | 2,601 |
| Vue | Quasar / Vue 2 / Nuxt single-file components | 32 | 2,264 |
| PHP | The Laravel backend | 47 | 1,707 |
| SQL | The shared schema — the single source of structure | 1 | 139 |

And the scaffolding that makes it a showcase rather than a pile of code: **71 documentation files (~4,200 lines, ~9% of the repo)**, a **1,314-line OpenAPI contract** every backend answers identically, and an architecture model whose boundaries are linted to **0 violations**. No line of it is a stub — each stack runs the same real marketplace, and the test matrix proves it.

## Documentation

| Doc | What's inside |
|---|---|
| [docs/README.md](docs/README.md) | Docs map & current state |
| [Architecture overview](docs/architecture/01-overview.md) | Layers, ports, launch flow |
| [ADR index](docs/open-questions.md) | Decisions & open questions |
| Features 01–21 | Contract, 5 backends, 7 frontends, infra, panel, E2E, CI, factory, k8s, observability |

## Requirements

Linux, macOS, or Windows via **WSL2** · Node.js (LTS, pinned via `.nvmrc`) · pnpm · Docker · PHP 8.4+ & Composer (only for the Laravel backend) · JDK 17+ (only for the Java backends) · Go 1.27+ (only for the Go backend). The generated TypeScript SDK is committed to the repository, so Java is not required for the TypeScript stack.

## License

[MIT](LICENSE)
