# CLAUDE.md

Smart Campaign Composer: a brief goes to Claude, which returns a validated audience rule and SMS/email copy. A human approves. A queued, rate-limited send goes to a mock provider, and a live dashboard tracks it. Go backend, Vue 3 frontend, Postgres as both DB and queue. See README.md for architecture and DECISIONS.md for why.

## Commands

- `make test`: all tests inside Docker. This is the gate before every commit.
- `make test-local`: Go tests on the host against Postgres in Docker (port 5433), then the web tests.
- `go test ./internal/<pkg>/ -run <Name>`: needs `TEST_DATABASE_URL=postgres://test:test@localhost:5433/test?sslmode=disable` for DB tests. Start the DB with `docker compose -f docker-compose.test.yml -p scc-test up -d --wait postgres-test`.
- `cd web && npm ci && npx vitest run`: web tests only (`npm ci` once per fresh clone).
- `docker compose up --build`: the full app on http://localhost:8080.

## Layout

`internal/audience` (rule, SQL), `internal/content` (copy limits), `internal/compose` (prompts, repair loops), `internal/llm` (Claude, Fake), `internal/send` (approve, workers, retry), `internal/store` (schema, queries), `internal/httpapi` (endpoints), `web/src` (Vue).

## Invariants: never break these

- LLM output never becomes SQL. SQL text comes only from the whitelists in `internal/audience/rule.go`. Every value is a `$n` parameter.
- The consent filter (`sms_opt_in` / `email_opt_in`) is applied in code (`audience.Count`, `send.Approve`, and again at send time through `store.ClaimBatch`'s `Consent`, which skips withdrawn users), never by the prompt.
- Every LLM answer is parsed strictly (`DisallowUnknownFields`) and validated. The JSON schema sent to Claude is built from the validator's whitelist constants. The prompt prose in `internal/compose/prompts/rule.tmpl` repeats some of them by hand, so update it too when a whitelist changes.
- `UNIQUE (campaign_id, user_id, channel)` is the dedup guarantee. Don't send outside `send.Workers`, and keep `Idempotency-Key: msg-<id>` on provider calls.
- Mark* updates only apply while the caller holds the lease (`lease_token`); they return `store.ErrLeaseLost` otherwise. Workers `store.Renew` before each send.
- Inside a transaction, query through the tx (`audience.Querier`). Taking a second pool connection deadlocked concurrent approvals once.
- Content limits are measured after placeholders are filled with the longest real value in the audience. Use `content.ValidateChannels` with the rule's channels wherever the rule is known. When a campaign has an A/B variant (`content_b`), also run `content.ValidateB`: B names one `varies` element per channel of the rule, may differ from A only in those elements, and must differ in each of them in every language.

## Working rules

- Any change to the send path (`internal/send`, `internal/store/messages.go`) needs an integration test in `internal/send/send_integration_test.go`.
- Tests must pass without `ANTHROPIC_API_KEY`. Use `llm.NewFake(llm.Reply{...})` to script model answers, including bad ones.
- Keep `web/src/lib/sms.js` in sync with `internal/content`. Their encoding test cases are identical on purpose.
- Record any non-obvious decision in DECISIONS.md with the alternatives you rejected.
- A hook runs `gofmt -l` and `go vet ./...` after each Go edit. Fix whatever it reports before moving on.
