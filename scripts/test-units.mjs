// pnpm test — юниты трёх бекендов одной командой (Laravel/NestJS/Go).
// Стиль и запуск шагов — как в check-all.mjs: нехватка окружения — честный skip.
import { spawnSync } from "node:child_process";

const run = (name, cmd, args, opts = {}) => ({ name, cmd, args, opts });
const skip = (name, kind, reason) => ({ name, cmd: null, args: [], opts: {}, kind, reason });

const steps = [];

// 1. Юниты Laravel (нужен PHP)
const php = spawnSync("php", ["--version"], { encoding: "utf8", shell: process.platform === "win32" });
if (php.status === 0) {
  steps.push(run("laravel: юниты", "php", ["vendor/bin/phpunit", "tests/Unit"], { cwd: "backend/laravel" }));
} else {
  steps.push(skip("laravel: юниты", "skip", "PHP не найден"));
}

// 2. Юниты NestJS (vitest)
steps.push(run("nestjs: юниты", "pnpm", ["--dir", "backend/nestjs", "test"]));

// 3. Юниты Go (нужен go на PATH)
const go = spawnSync("go", ["version"], { encoding: "utf8", shell: process.platform === "win32" });
if (go.status === 0) {
  steps.push(run("go: юниты", "go", ["test", "./..."], { cwd: "backend/go" }));
} else {
  steps.push(skip("go: юниты", "skip", "go не найден на PATH"));
}

// Прогон — последовательный, как в check-all.mjs
let failed = 0;
for (const step of steps) {
  if (step.kind === "skip") {
    console.log(`  ⏭  ${step.name} — ${step.reason}`);
    continue;
  }
  console.log(`  ▶ ${step.name}`);
  const r = spawnSync(step.cmd, step.args, {
    stdio: "inherit",
    shell: process.platform === "win32",
    cwd: step.opts?.cwd ?? process.cwd(),
    env: { ...process.env, ...step.opts?.env },
  });
  if (r.status !== 0) {
    console.log(`  ✗ ${step.name} — упал`);
    failed++;
  }
}
console.log(failed === 0 ? "\n✅ юниты зелёные" : `\n✗ упавших шагов: ${failed}`);
process.exit(failed > 0 ? 1 : 0);