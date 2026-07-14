# Contributing to repo-sync

Thank you for your interest in contributing to `repo-sync`! This document provides guidelines and workflows for setting up a local development environment, running tests, and submitting changes.

## Development Setup & Prerequisites

To develop on `repo-sync`, ensure you have the following tools installed:
- **Go**: Version 1.26+ (from [go.mod](go.mod))
- **Git CLI**: Configured for local authentication

### Setting Up the Repository

1. Clone the repository to your local machine:
   Run from your local development directory:
   ```bash
   git clone git@github.com:dkbrummitt/repo-sync.git
   ```

2. Build the executable locally to verify the setup:
   Run from repository root:
   ```bash
   go build -o repo-sync ./cmd/repo-sync
   ```

## Running Tests

All configuration validation, git commands, and synchronization logic are covered by unit tests.

### Running All Unit Tests

Run from repository root:
```bash
go test -v ./...
```

### Running Tests with Coverage

To measure unit test coverage, compile a coverage profile and open the results:

Run from repository root:
```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Code Guidelines & Architecture

Please adhere to the following architecture and style guidelines when modifying the codebase:

- **Style Formatting**: Always run `go fmt ./...` and `go vet ./...` before submitting your pull request.
- **Dependency Isolation**:
  - Keep filesystem walks and copy actions in the [internal/sync/sync.go](internal/sync/sync.go) submodule.
  - Store command line parsing and CLI configurations in the [internal/config/config.go](internal/config/config.go) submodule.
  - Keep interactive console outputs separate in [internal/prompt/prompt.go](internal/prompt/prompt.go).
- **No External Code Dependencies**: Minimize imports of external packages. The current dependencies are limited to Go standard libraries and `gopkg.in/yaml.v3` for configuration parsing.

## Pull Request Workflow

1. **Fork & Branch**: Create a personal fork of the repository and create your feature branch from the `main` branch.
   Run from repository root:
   ```bash
   git checkout -b feature/your-feature-name
   ```
2. **Commit Guidelines**: Write clear, descriptive commit messages.
3. **Verify Changes**: Make sure all unit tests pass:
   - [ ] Build compiles successfully via `go build`.
   - [ ] All unit tests pass via `go test ./...`.
4. **Submit PR**: Open a pull request against the upstream `main` branch.

## Related docs

- [Main README](README.md)
