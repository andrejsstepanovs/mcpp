# CI/CD Configuration

This document describes the continuous integration and deployment setup for the MCPP library.

## Overview

The CI/CD pipeline includes:
- Automated testing across multiple Go versions
- Code quality checks with linting and security scanning
- Code coverage reporting
- Build verification for both main library and test server
- Pre-commit hooks for local development

## GitHub Actions Workflows

### Main CI Workflow (`.github/workflows/ci.yml`)

The main CI workflow runs on every push to `main`/`develop` branches and on pull requests:

#### Jobs:

1. **Test Job**
   - Runs tests on Go 1.24.x and 1.25.x
   - Generates code coverage reports
   - Uploads coverage to Codecov
   - Uses race detector for concurrent safety

2. **Lint Job**
   - Runs golangci-lint with comprehensive rule set
   - Checks code style, potential bugs, and performance issues
   - Configuration in `.golangci.yml`

3. **Security Job**
   - Runs Gosec security scanner
   - Uploads results to GitHub Security tab
   - Scans for common security vulnerabilities

4. **Build Test Server Job**
   - Verifies test server builds correctly
   - Tests server startup (with timeout)

## Code Quality Tools

### golangci-lint Configuration

The `.golangci.yml` file configures comprehensive linting:

- **Enabled Linters**: 30+ linters including deadcode, errcheck, gosec, etc.
- **Custom Rules**: Specific rules for test files and tools directory
- **Performance**: 5-minute timeout, optimized for CI

### Pre-commit Hooks

Install pre-commit hooks for local development:

```bash
# Install pre-commit
pip install pre-commit

# Install hooks
pre-commit install

# Run manually
pre-commit run --all-files
```

Hooks include:
- Go formatting (`gofmt`)
- Go vetting (`go vet`)
- Dependency tidying (`go mod tidy`)
- golangci-lint with auto-fix
- YAML/JSON validation
- Trailing whitespace removal

## Code Coverage

### Configuration

- **Target**: 80% project coverage, 70% patch coverage
- **Reporting**: Codecov integration with GitHub
- **Exclusions**: Test files, tools directory, testdata

### Viewing Coverage

1. **Local**: `make coverage` generates `coverage.html`
2. **CI**: Automatic upload to Codecov
3. **GitHub**: Coverage comments on pull requests

## Development Workflow

### Local Development

```bash
# Install development tools
make install-tools

# Run all checks
make check

# Run tests
make test

# Run tests without race detector (faster)
make test-fast

# Run specific test
make test-run TEST=TestConfigValidation

# Generate coverage report
make coverage

# Run linter
make lint

# Format code
make fmt
```

### Docker Development

```bash
# Start development container
docker-compose up mcpp-dev

# Run tests in container
docker-compose up mcpp-test

# Build production image
docker build -f Dockerfile.ci -t mcpp:latest .
```

## Makefile Targets

The `Makefile` provides convenient development commands:

| Target | Description |
|--------|-------------|
| `make help` | Show all available targets |
| `make build` | Build the library |
| `make test` | Run tests with coverage |
| `make test-fast` | Run tests without race detector |
| `make lint` | Run golangci-lint |
| `make fmt` | Format code |
| `make vet` | Run go vet |
| `make check` | Run all checks (fmt, vet, lint, test) |
| `make coverage` | Generate HTML coverage report |
| `make clean` | Clean build artifacts |
| `make deps` | Download dependencies |
| `make tidy` | Tidy dependencies |
| `make update` | Update dependencies |
| `make bench` | Run benchmarks |
| `make test-server` | Build test server |

## Branch Protection

Recommended GitHub branch protection rules for `main`:

- Require pull request reviews
- Require status checks to pass:
  - `Test (1.24.x)`
  - `Test (1.25.x)`
  - `Lint`
  - `Security Scan`
  - `Build Test Server`
- Require branches to be up to date
- Require linear history
- Include administrators

## Release Process

### Automated Releases

For automated releases, add this workflow (`.github/workflows/release.yml`):

```yaml
name: Release

on:
  push:
    tags:
      - 'v*'

jobs:
  release:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v4
    - uses: actions/setup-go@v5
      with:
        go-version: 1.24.x
    
    - name: Run tests
      run: go test -v ./...
    
    - name: Create Release
      uses: actions/create-release@v1
      env:
        GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
      with:
        tag_name: ${{ github.ref }}
        release_name: Release ${{ github.ref }}
        draft: false
        prerelease: false
```

### Manual Release Steps

1. Update version in documentation
2. Create and push tag: `git tag v1.0.0 && git push origin v1.0.0`
3. GitHub Actions will create the release
4. Update release notes with changelog

## Monitoring and Alerts

### Code Coverage Alerts

Codecov can be configured to:
- Comment on pull requests with coverage changes
- Fail CI if coverage drops below threshold
- Send notifications to Slack/email

### Security Alerts

GitHub Security tab shows:
- Gosec scan results
- Dependency vulnerability alerts
- Code scanning alerts

## Troubleshooting CI/CD

### Common Issues

1. **Test Failures in CI but not locally**
   - Check Go version differences
   - Verify race conditions with `-race` flag
   - Check environment-specific behavior

2. **Lint Failures**
   - Run `make lint` locally
   - Check `.golangci.yml` configuration
   - Use `golangci-lint run --fix` for auto-fixes

3. **Coverage Drops**
   - Add tests for new code
   - Check if test files are properly named (`*_test.go`)
   - Verify coverage exclusions in `codecov.yml`

4. **Build Failures**
   - Check `go.mod` and `go.sum` are committed
   - Verify build tags for test server
   - Check Docker build context

### Debug Commands

```bash
# Check what golangci-lint would report
golangci-lint run --dry-run

# Test coverage locally
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Test race conditions
go test -race ./...

# Verify module
go mod verify
```

## Performance Considerations

- **Parallel Testing**: Tests run with `-race` flag
- **Caching**: Go modules cached between CI runs
- **Matrix Builds**: Multiple Go versions tested in parallel
- **Timeouts**: 5-minute timeout for linting, appropriate timeouts for tests

## Security Best Practices

- **Dependency Scanning**: Automated vulnerability detection
- **Code Scanning**: Gosec integration
- **Secret Management**: No secrets in code, use GitHub Secrets
- **Minimal Permissions**: CI jobs use minimal required permissions