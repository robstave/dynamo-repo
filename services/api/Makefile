.PHONY: run lint test

run:
	TABLE_NAME=events DDB_ENDPOINT=http://localhost:8000 DEV_MODE=true go run ./cmd/api

test:
	go test ./...

lint:
	@echo "Add golangci-lint if you want (recommended)."
