# Contribution Guidelines

Thanks for your interest in contributing to System Manager! We appreciate any kind of contribution, no matter how small.

## Types of Contributing

There are many ways to contribute, but here are a few if you want a place to start:

1. **Opening an issue.** Before opening an issue, please check that there is not an issue already open. If there is, feel free to comment more details, explanations, or examples within the open issue rather than duplicating it.
2. **Resolving an issue.** You can resolve an issue either by showing that it is not an issue or by fixing the issue with code changes, additional tests, etc. Any pull request fixing an issue should reference that issue.
3. **Reviewing open PRs.** You can provide comments, code review feedback, naming suggestions, performance optimizations, or ideas for alternative designs on any open pull request.

## Development Setup

### Prerequisites

- Go 1.22 or later
- Docker and Docker Compose
- Make
- PostgreSQL client (optional, for direct DB access)
- Redis client (optional, for direct cache access)

### Getting Started

```bash
# Clone the repository
git clone https://github.com/paxeer-network/system-manager.git
cd system-manager

# Install dependencies
go mod download

# Start development infrastructure
make docker-up

# Run database migrations
make migrate-up

# Run the application
make run
```

## Opening an Issue

When opening an issue, choose the appropriate template:

- **Bug Report**: For reporting bugs with reproduction steps
- **Feature Improvement**: For suggesting new features or improvements

Please provide as much detail as possible to help us understand and address the issue.

## Opening a Pull Request

All pull requests should be opened against the `main` branch. In the pull request, please reference the issue you are fixing.

### Before Opening a PR

1. **Run tests**: `make test`
2. **Run linter**: `make lint`
3. **Format code**: `make fmt`
4. **Update documentation** if needed
5. **Add tests** for new functionality

### PR Guidelines

- Keep changes focused and atomic
- Write clear commit messages following [Conventional Commits](https://www.conventionalcommits.org/)
- Include tests for new functionality
- Update documentation as needed

## Code Standards

### Go Code Style

1. Follow the [Effective Go](https://golang.org/doc/effective_go) guidelines
2. Use `gofmt` and `goimports` for formatting
3. Pass `golangci-lint` checks
4. Write meaningful comments for exported functions and types
5. Use table-driven tests where appropriate

### Commit Messages

Follow the Conventional Commits specification:

```
<type>(<scope>): <description>

[optional body]

[optional footer(s)]
```

Types: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `chore`, `ci`

### Testing

- Unit tests should be in `*_test.go` files alongside the code
- Integration tests should be in the `test/` directory
- Aim for meaningful test coverage, not just high percentages
- Use table-driven tests for multiple test cases

## Code of Conduct

Above all else, please be respectful of the people behind the code. Any kind of aggressive or disrespectful comments, issues, and language will be removed.

Issues and PRs that are obviously spam and unhelpful to the development process or unrelated to the core code will also be closed.
