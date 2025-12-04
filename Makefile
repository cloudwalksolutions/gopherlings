# =========================
# Gopherlings Makefile
# =========================

SCAFFOLD_DIR = cmd/scaffold
MAIN_CLI = cmd/gopherlings
LESSON_DIR = lessons

.PHONY: all lint scaffold fmt test coverage report mutate run generate list doctor

all: fmt lint test mutate


lint:
	@echo "🪮 Linting..."
	@golangci-lint run --timeout 5m ./cmd/... ./src/...


scaffold:
	@echo "🛠️  Scaffolding new lesson..."
	@go run $(SCAFFOLD_DIR)/main.go


list:
	@echo "🚀 Running Gopherlings..."
	@go run $(MAIN_CLI)/main.go list


doctor:
	@echo "🚀 Running Gopherlings..."
	@go run $(MAIN_CLI)/main.go doctor


run:
	@echo "🚀 Running Gopherlings..."
	@go run $(MAIN_CLI)/main.go run 00_hello_world


generate:
	@echo "🔍 Generating Gopherlings Lesson..."
	@go run $(MAIN_CLI)/main.go generate


fmt:
	@echo "🧹 Formatting code..."
	@go fmt ./...


test:
	@echo "🧪 Running unit tests..."
	@go test ./src/... -cover -coverprofile=./cover.out -covermode=atomic -coverpkg=./...


coverage: test
	@echo "📊 Calculating coverage..."
	@go-test-coverage --config=./.coverage.yaml

cov: coverage


report: test
	@echo "📊 Generating coverage report..."
	@go tool cover -html=cover.out


mutate:
	@echo "👾 Running mutation tester..."
	@go-mutesting ./src/...

