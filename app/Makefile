.PHONY: migrate-up migrate-down test

# Generate migration files
make-migration:
	@read -p "Enter migration name: " name; \
	touch db/migrations/$(shell date +%Y%m%d%H%M%S)_$$name.up.sql; \
	touch db/migrations/$(shell date +%Y%m%d%H%M%S)_$$name.down.sql; \

# Run database migrations up
migrate-up:
	@echo "Running database migrations..."
	@go run ./cmd/migrate up
	@echo "Database migrations completed successfully."

migrate-down:
	@echo "Rolling back database migrations..."
	@go run ./cmd/migrate down
	@echo "Database migrations rolled back successfully."

db-seed:
	@echo "Seeding the database..."
	@go run ./cmd/seed
	@echo "Database seeding completed successfully."

test:
	@go test ./... -race -count=1
