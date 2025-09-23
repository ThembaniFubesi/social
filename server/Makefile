include .envrc
MIGRATION_PATH=./cmd/migrate/migrations

.PHONY: migrate-create
migration:
	@migrate create -ext sql -dir $(MIGRATION_PATH) -seq $(filter-out $@,$(MAKECMDGOALS))

.PHONY: migrate-up
migrate-up:
	@migrate -path $(MIGRATION_PATH) -database "$(DB_ADDR)" up

.PHONY: migrate-dow
migrate-down:
	@migrate -path $(MIGRATION_PATH) -database "$(DB_ADDR)" down $(filter-out $@,$(MAKECMDGOALS))


.PHONY: seed
seed:
	@go run ./cmd/migrate/seed/main.go -db "$(DB_ADDR)"
