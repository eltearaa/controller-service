.PHONY: run

run:
	@echo "Running controller-service"
	@go run . $(filter-out $@,$(MAKECMDGOALS))
