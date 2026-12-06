# flight-tracker agent rules

- Go service: chi HTTP API (`/api/v1` consumer, `/api/internal` operator), Postgres, background job workers.
- Always design for multiple HTTP replicas and workers. No single-process shortcuts (in-memory state, local locks, local caches as truth).
- Breaking API changes are fine; there are no outside clients yet.
- Reuse existing service/store code; don't duplicate query logic.
- Migrations: golang-migrate in `migrations/postgres`, one statement per file when using CONCURRENTLY.
- No data migrations, backfills, or other rewrites of existing data without explicit approval from the maintainer. Schema migrations the task needs are fine.
- Comments and docs: only non-obvious behavior. Don't restate field names or repeat caveats across code, Swagger, and README. Leave BTS and ASOS docs alone.
- README API examples: one short sentence per curl command.
- Tests must exercise real code. Don't reimplement logic inside tests to compare against itself.
- Tests never connect to a real database; use `storetest.Stub` or fakes.
- Never commit plans, reviews, or design notes to the repo.
- Keep changes scoped to the task. Don't refactor unrelated code.
- Follow-up fixes for an open PR go on that PR's branch, not a new or stacked PR.
- PR descriptions list only what shipped; no out-of-scope, not-done, or future-work sections.
- Run `make lint` and `make test` before pushing.
- Run `make swagger` after changing handler annotations; CI checks the generated docs.
