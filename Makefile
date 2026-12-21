include .env
export

export PROJECT_ROOT=${shell pwd}

run:
	@case "$$DATABASE_URL" in \
		postgres://*@127.0.0.1:5433/*) echo "DATABASE_URL points to Docker" ;; \
		"") echo "DATABASE_URL is empty"; exit 1 ;; \
		*) echo "DATABASE_URL has an unexpected format"; exit 1 ;; \
	esac
	go run .
	
env-up:
	@docker compose up -d helpdeskapp-postgres

env-down:
	@docker compose down helpdeskapp-postgres

env-cleanup:
	@read -p "очистить все файлы volume? [y,N]: " ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose down helpdeskapp-postgres && \
		rm -rf out/pgdata && \
		echo "Файлы удаленны"; \
	else \
		echo "очистка отменена"; \
	fi
	

migrate-create:
	@if [ -z "$(seq)" ]; then \
		echo "отсутствует нужный параметр seq. пример: make migrate-create seq=init"; \
		exit 1; \
		fi; \
	docker compose run --rm helpdeskapp-postgres-migrations \
	create \
	-ext sql \
	-dir /migrations \
	-seq "$(seq)"

migrate-up:
	@make migrate-action action=up

migrate-down:
	@make migrate-action action=down

migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "отсутствует нужный параметр action. пример: make migrate-action action=up"; \
		exit 1; \
		fi; \
	docker compose run --rm helpdeskapp-postgres-migrations \
		-path /migrations \
		-database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@helpdeskapp-postgres:5432/${POSTGRES_DB}?sslmode=disable \
		"$(action)"

