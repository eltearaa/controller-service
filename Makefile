.PHONY: run migrate-create

run:
	@echo "Running controller-service"
	@go run . $(filter-out $@,$(MAKECMDGOALS))

migrate-create:
	@echo "Creating migration script"
	@migrate create -seq -ext sql -dir ./internal/infrastructure/database/migration $(filter-out $@,$(MAKECMDGOALS))