# PowerShell build script for Windows development
param(
    [Parameter(Position=0)]
    [string]$Target = "help"
)

function Show-Help {
    Write-Host ""
    Write-Host "MCPP Build Script"
    Write-Host "Usage: .\build.ps1 [target]"
    Write-Host ""
    Write-Host "Targets:"
    Write-Host "  help         Show this help message"
    Write-Host "  build        Build the library"
    Write-Host "  test         Run tests with coverage"
    Write-Host "  test-fast    Run tests without race detector"
    Write-Host "  lint         Run golangci-lint (requires golangci-lint installed)"
    Write-Host "  fmt          Format code"
    Write-Host "  vet          Run go vet"
    Write-Host "  check        Run all checks (fmt, vet, test)"
    Write-Host "  coverage     Generate HTML coverage report"
    Write-Host "  clean        Clean build artifacts"
    Write-Host "  deps         Download dependencies"
    Write-Host "  tidy         Tidy dependencies"
    Write-Host "  update       Update dependencies"
    Write-Host "  test-server  Build test server"
    Write-Host "  bench        Run benchmarks"
    Write-Host ""
}

function Invoke-Build {
    Write-Host "Building library..."
    go build -v ./...
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    Write-Host "Build completed successfully!"
}

function Invoke-Test {
    Write-Host "Running tests with coverage..."
    go test -v -race -coverprofile=coverage.out ./...
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    Write-Host "Tests completed successfully!"
}

function Invoke-TestFast {
    Write-Host "Running tests (fast mode)..."
    go test -v ./...
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    Write-Host "Tests completed successfully!"
}

function Invoke-Lint {
    Write-Host "Running golangci-lint..."
    if (Get-Command golangci-lint -ErrorAction SilentlyContinue) {
        golangci-lint run --timeout=5m
        if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
        Write-Host "Linting completed successfully!"
    } else {
        Write-Warning "golangci-lint not found. Install it with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"
    }
}

function Invoke-Format {
    Write-Host "Formatting code..."
    go fmt ./...
    Write-Host "Code formatting completed!"
}

function Invoke-Vet {
    Write-Host "Running go vet..."
    go vet ./...
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    Write-Host "Vet completed successfully!"
}

function Invoke-Check {
    Write-Host "Running all checks..."
    Invoke-Format
    Invoke-Vet
    if (Get-Command golangci-lint -ErrorAction SilentlyContinue) {
        Invoke-Lint
    }
    Invoke-Test
    Write-Host "All checks completed successfully!"
}

function Invoke-Coverage {
    Write-Host "Generating coverage report..."
    go test -v -coverprofile=coverage.out ./...
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    go tool cover -html=coverage.out -o coverage.html
    Write-Host "Coverage report generated: coverage.html"
}

function Invoke-Clean {
    Write-Host "Cleaning build artifacts..."
    go clean
    if (Test-Path "coverage.out") { Remove-Item "coverage.out" }
    if (Test-Path "coverage.html") { Remove-Item "coverage.html" }
    if (Test-Path "tools/test-server.exe") { Remove-Item "tools/test-server.exe" }
    Write-Host "Clean completed!"
}

function Invoke-Deps {
    Write-Host "Downloading dependencies..."
    go mod download
    Write-Host "Dependencies downloaded!"
}

function Invoke-Tidy {
    Write-Host "Tidying dependencies..."
    go mod tidy
    Write-Host "Dependencies tidied!"
}

function Invoke-Update {
    Write-Host "Updating dependencies..."
    go get -u ./...
    go mod tidy
    Write-Host "Dependencies updated!"
}

function Invoke-TestServer {
    Write-Host "Building test server..."
    Push-Location tools
    try {
        go build -tags testserver -o test-server.exe .
        if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
        Write-Host "Test server built successfully!"
    } finally {
        Pop-Location
    }
}

function Invoke-Bench {
    Write-Host "Running benchmarks..."
    go test -bench=. -benchmem ./...
    Write-Host "Benchmarks completed!"
}

# Main execution
switch ($Target.ToLower()) {
    "help" { Show-Help }
    "build" { Invoke-Build }
    "test" { Invoke-Test }
    "test-fast" { Invoke-TestFast }
    "lint" { Invoke-Lint }
    "fmt" { Invoke-Format }
    "vet" { Invoke-Vet }
    "check" { Invoke-Check }
    "coverage" { Invoke-Coverage }
    "clean" { Invoke-Clean }
    "deps" { Invoke-Deps }
    "tidy" { Invoke-Tidy }
    "update" { Invoke-Update }
    "test-server" { Invoke-TestServer }
    "bench" { Invoke-Bench }
    default {
        Write-Error "Unknown target: $Target"
        Show-Help
        exit 1
    }
}