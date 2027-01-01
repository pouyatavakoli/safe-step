# Load .env if it exists
-include .env
export DATABASE_URL TEST_DATABASE_URL ADMIN_EMAIL ADMIN_PASSWORD API_URL HTTP_ADDR COOKIE_SECURE APP_URL MAILER SMTP_HOST SMTP_PORT SMTP_USERNAME SMTP_PASSWORD MAIL_FROM

.PHONY: db-up db-down db-reset psql migrate seed api lint test check web web-sample web-check web-e2e

db-up:
	@docker compose up -d db

db-down:
	@docker compose down

db-reset:
	@docker compose down -v
	@docker compose up -d db
	@echo "Waiting for PostgreSQL..."
	@for i in $$(seq 1 30); do \
		if docker compose exec -T db pg_isready -U postgres -d safestep > /dev/null 2>&1; then \
			echo "PostgreSQL is ready."; \
			exit 0; \
		fi; \
		sleep 1; \
	done; \
	echo "PostgreSQL did not become ready."; \
	exit 1

psql:
	@PGPASSWORD=postgres psql -U postgres -d safestep -h 127.0.0.1 -p 5432

migrate:
	@cd backend && go run ./cmd/migrate/

seed:
	@cd backend && go run ./cmd/seed/

api:
	@cd backend && go run ./cmd/api/

lint:
	@cd backend && files="$$(gofmt -l .)"; \
	if [ -n "$$files" ]; then \
		echo "Unformatted Go files:"; \
		echo "$$files"; \
		exit 1; \
	fi
	@cd backend && go vet ./...

test:
	@cd backend && go test -p 1 $(TEST_FLAGS) ./...

check: lint test

web:
	@cd frontend && npm run dev

web-sample:
	@cd frontend && npm run dev:sample

web-check:
	@cd frontend && npm run lint && npm run typecheck && npm test && npm run build

web-e2e:
	@cd frontend && npm run e2e
