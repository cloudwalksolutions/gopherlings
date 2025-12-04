# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Development Philosophy: TDD with Rapid Iteration

**ALWAYS follow short TDD cycles with incremental improvements:**

1. 🔴 **Red**: Write a failing test first (or ensure existing tests fail)
2. 🟢 **Green**: Write minimal code to make tests pass
3. 🔵 **Refactor**: Clean up while keeping tests green
4. 🔁 **Repeat**: Small, focused changes only

**Key principles:**
- `make cov` should be your north star - aim for 100% test coverage
- Make the smallest possible change that moves toward the goal
- Run tests after every change - they should always pass
- No large refactors without tests covering the changed code
- If tests are slow or brittle, fix the tests first

## Commands

### Core CLI Commands
- `go run cmd/gopherlings/main.go run <lesson_id>` - Run a specific lesson with hot reload TUI
- `go run cmd/gopherlings/main.go list` - Show all available lessons
- `go run cmd/gopherlings/main.go doctor` - Verify environment and dependencies
- `go run cmd/gopherlings/main.go generate` - AI-powered lesson creation

### Development Commands (Always Run These)
- `make cov` - Run unit tests with coverage (TARGET: 100%)
- `make lint` - Run golangci-lint on cmd/ and src/ directories
- `make fmt` - Format all Go code

### Testing Individual Lessons
- `cd lessons/<lesson_id> && go test -v` - Run tests for a specific lesson
- `go test ./src/... -cover` - Run all unit tests for the core system

## Architecture

This is a Go learning platform inspired by Rustlings that provides interactive coding exercises.

### Core Components

**CLI Layer** (`cmd/gopherlings/main.go`):
- Simple command dispatcher handling `run`, `list`, and `doctor` commands
- Delegates to `src/cli` package for actual implementation

**CLI Logic** (`src/cli/`):
- `run.go`: Handles lesson execution, switches between TUI and direct test modes
- `list.go`: Lists lessons from lesson-plan.yaml
- `doctor.go`: Environment verification
- `plan.go`: AI-powered lesson generation with user input prompts

**TUI System** (`src/tui/`):
- Interactive terminal interface using Bubble Tea framework
- Provides hot reload functionality for lesson development
- Only activated when running in an actual terminal (not pipes/redirects)

**Lesson Management** (`src/plan/`):
- Parses `lesson-plan.yaml` to understand lesson structure
- Each lesson has: main.go (broken), main_test.go, README.md, main.go.solution

**AI Integration** (`src/plan/ai.go`):
- Multi-provider architecture: Google Gemini (production), Ollama (local), Mock (testing)
- User input prompts: "What lesson would you like to create?"
- Generates complete lessons with broken code, tests, and documentation
- Robust test coverage using mock generators for fast, reliable tests

### Lesson Structure

Each lesson follows this pattern:
```
lessons/<id>/
├── main.go          # Broken code students must fix
├── main_test.go     # Tests that verify the fix
├── README.md        # Instructions and context
└── main.go.solution # Working solution (for scaffolding)
```

The system runs `go test -v` in each lesson directory. Students edit `main.go` until tests pass.

### Test Framework

Uses standard Go testing with custom output capture utilities. Tests verify program output rather than just function returns, teaching students about main() functions and real program behavior.

### Dependencies

- Ginkgo/Gomega for TUI component testing
- Bubble Tea for terminal interface
- Standard Go toolchain (no external build tools required)
