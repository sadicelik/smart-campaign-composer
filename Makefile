TEST_COMPOSE := docker compose -f docker-compose.test.yml -p scc-test

.PHONY: test test-go test-web test-local up down

# Runs every test inside Docker; the host needs nothing but Docker.
test: test-go test-web

test-go:
	$(TEST_COMPOSE) run --rm go-test; status=$$?; $(TEST_COMPOSE) down -v >/dev/null 2>&1; exit $$status

test-web:
	$(TEST_COMPOSE) run --rm web-test; status=$$?; $(TEST_COMPOSE) down -v >/dev/null 2>&1; exit $$status

# For developers with Go installed: Postgres in Docker, tests on the host.
test-local:
	$(TEST_COMPOSE) up -d --wait postgres-test
	TEST_DATABASE_URL=postgres://test:test@localhost:5433/test?sslmode=disable go test ./... -race -count=1
	cd web && npm ci --no-audit --no-fund && npx vitest run

up:
	docker compose up --build

down:
	docker compose down -v
