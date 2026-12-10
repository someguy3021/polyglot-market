# Polyglot Market

**One API contract — four backends — seven frontends.** A marketplace with a single OpenAPI contract: the same store, the same PostgreSQL database, the same feature set — implemented four times on the backend (Laravel, NestJS, Spring Boot 4, Spring Boot 2.7) and seven times on the frontend (Vue 3 + Quasar, Vue 2, Angular, React, Nuxt, Next.js, SvelteKit). Automated conformance and end-to-end suites verify that every frontend runs against every backend without a single code change — demonstrating with executable tests that the framework choice is an interchangeable detail.

> **Status: complete.** All development phases are delivered and the full test matrix is green. The codebase is actively maintained, with targeted improvements applied as needed.

## The idea

- **Contract-first.** `shared/api-spec/openapi.yaml` is the single source of truth. Every application communicates through it; a conformance suite verifies all four backends answer it identically.
- **One active backend at a time.** Stop one, start another — the same frontend, the same data, zero code changes.
- **A real domain.** Not a todo-list: a marketplace with four roles — buyer, seller, moderator, admin — guest carts with merge-on-login, promo codes, shipping methods, order lifecycle, idempotent checkout, and image uploads to S3-compatible storage.
- **Managed runs.** `pnpm doctor && pnpm setup && pnpm start` — a web control panel boots any backend/frontend combination with live logs.
- **Containers where they belong.** PostgreSQL + MinIO always run in containers; application processes run natively (WSL2 / Linux / macOS). Ready-made Docker images cover every "1 frontend + 1 backend" pair.
- **Production-grade stand.** A local Kubernetes environment (kind) with ingress, health probes, HPA autoscaling and a Prometheus/Grafana/Loki observability stack, load-tested with k6.
- **Enforced architecture.** Clean Architecture on every backend, Feature-Sliced Design on every frontend — boundaries checked by automated arch-linting (0 violations).
- **The extract factory.** `pnpm extract --front=react --back=nestjs` turns this monorepo into a standalone repository for a single stack, with a committed lockfile; the factory itself is covered by a 14-case verification matrix.

## Testing

| Suite | Command | Current result |
|---|---|---|
| Contract conformance | `pnpm conformance` | 17/17 per backend |
| Unit tests (Laravel, NestJS) | `vendor/bin/phpunit tests/Unit` · `pnpm --dir backend/nestjs test` | 7/7 each |
| E2E matrix (backend × frontend) | `pnpm e2e:matrix` | 14/14 pairs |
| Docker images (frontends) | `node scripts/test-docker-fronts.mjs` | 7/7 |
| Extract factory matrix | `node scripts/test-extracts.mjs` | 14/14 |
| Architecture boundaries | `devst arch check` | 0 violations |

Full local run: `pnpm check:all` (spec lint + unit + conformance + live-pair E2E).

## Documentation

| Doc | What's inside |
|---|---|
| [docs/README.md](docs/README.md) | Docs map & current state |
| [Architecture overview](docs/architecture/01-overview.md) | Layers, ports, launch flow |
| [ADR index](docs/open-questions.md) | Decisions & open questions |
| Features 01–20 | Contract, 4 backends, 7 frontends, infra, panel, E2E, CI, factory, k8s, observability |

## Requirements

Linux, macOS, or Windows via **WSL2** · Node.js (LTS, pinned via `.nvmrc`) · pnpm · Docker · PHP 8.4+ & Composer (only for the Laravel backend) · JDK 17+ (only for the Java backends). The generated TypeScript SDK is committed to the repository, so Java is not required for the TypeScript stack.

## License

[MIT](LICENSE)
