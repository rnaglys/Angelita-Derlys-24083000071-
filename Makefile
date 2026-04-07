.PHONY: help build run stop down clean migrate-up migrate-down run-staging

help: ## Show this help
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

run: ## Run the development environment (docker-compose)
	docker-compose down
	docker-compose up --build

stop: ## Stop the development environment
	docker-compose stop

down: ## Stop and remove the development environment containers
	docker-compose down -v

run-staging: ## Run the staging environment
	docker-compose -f docker-compose.staging.yml down
	docker-compose -f docker-compose.staging.yml up --build

migrate-up: ## Run database migrations up
	docker-compose exec -T -w /migrations backend migrate -path /migrations -database "postgres://user:password@db:5432/fullstack?sslmode=disable" up

migrate-down: ## Run database migrations down
	docker-compose exec -T -w /migrations backend migrate -path /migrations -database "postgres://user:password@db:5432/fullstack?sslmode=disable" down -all

clean: down ## Clean all containers, volumes, and dangling images
	docker system prune -f
