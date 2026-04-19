# Contributing to RelayHub

Thank you for considering contributing to RelayHub! This document provides guidelines for contributing.

## Getting Started

### Prerequisites

- **Go 1.22+**: [Install Go](https://golang.org/dl/)
- **Node.js 20+**: [Install Node.js](https://nodejs.org/) (for SDK development)
- **Docker & Docker Compose**: [Install Docker](https://docs.docker.com/get-docker/)
- **Redis** (optional): For local multi-instance testing

### Setup

```bash
# Clone the repository
git clone https://github.com/relayhub/relayhub.git
cd relayhub

# Build the server
make build

# Run tests
make test

# Start with Docker Compose
make docker-up
```

## Development Workflow

1. **Fork** the repository
2. **Create a branch** from `main`: `git checkout -b feature/my-feature`
3. **Make your changes** with clear, focused commits
4. **Add tests** for new functionality
5. **Run the full test suite**: `make lint test`
6. **Submit a Pull Request** against `main`

## Code Guidelines

### Go Server

- Follow standard Go conventions (`gofmt`, `go vet`)
- Use `slog` for structured logging
- Every exported function needs a doc comment
- Error messages should be lowercase, no punctuation
- Prefer returning errors over panicking
- Keep packages focused — each package should have a clear, single responsibility

### TypeScript SDK

- Strict TypeScript (`strict: true`)
- Use `interface` for public API types
- Document all public methods with JSDoc
- No default exports

### Commit Messages

Use conventional commits:

```
feat: add group wildcard subscriptions
fix: handle Redis reconnection during publish
docs: update deployment guide for Kubernetes 1.29
test: add benchmark for group broadcast fan-out
chore: update Go to 1.22
```

## Architecture

Before proposing major changes, please:

1. Read the [Architecture docs](docs/architecture/)
2. Open an issue to discuss the change
3. If needed, create an ADR (Architecture Decision Record) in `docs/architecture/adr/`

## Testing

- **Unit tests**: Required for all new logic
- **Integration tests**: Required when touching backplane or auth
- **Benchmark tests**: Appreciated for performance-sensitive code

```bash
# Run all tests
make test

# Run with coverage
make test-cover

# Run a specific test
go test -run TestGroupBroadcast ./internal/hub/
```

## Reporting Issues

When reporting bugs, please include:

1. RelayHub version
2. Go version
3. OS and architecture
4. Steps to reproduce
5. Expected vs actual behavior
6. Relevant logs (with `--log-level debug`)

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
