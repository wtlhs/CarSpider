# Build Instructions

## Prerequisites

- Go 1.21 or higher installed
- Git (optional, for cloning)

## Quick Start

### Windows

1. Open a Command Prompt or PowerShell in the project directory

2. Run the initialization script:
   ```cmd
   init.bat
   ```

3. Build the project:
   ```cmd
   make build
   ```
   OR directly:
   ```cmd
   go build -o bin/carspider.exe ./cmd/carspider
   ```

4. Run the crawler:
   ```cmd
   bin\carspider.exe
   ```

### Linux / macOS

1. Open a terminal in the project directory

2. Make the init script executable and run:
   ```bash
   chmod +x init.sh
   ./init.sh
   ```

3. Build the project:
   ```bash
   make build
   ```
   OR directly:
   ```bash
   go build -o bin/carspider ./cmd/carspider
   ```

4. Run the crawler:
   ```bash
   ./bin/carspider
   ```

## Manual Build (Without Scripts)

If the scripts don't work, you can manually build:

```bash
# 1. Initialize module (if not already done)
go mod init github.com/wtlhs/CarSpider

# 2. Add required dependencies
go get golang.org/x/net/html

# 3. Download all dependencies
go mod tidy

# 4. Build
go build -o bin/carspider ./cmd/carspider

# 5. Run
./bin/carspider  # Linux/macOS
bin\carspider.exe  # Windows
```

## Cross-Platform Build

To build binaries for multiple platforms:

```bash
make build-all
```

This creates:
- `bin/carspider-windows.exe` - Windows 64-bit
- `bin/carspider-linux` - Linux 64-bit
- `bin/carspider-macos` - macOS 64-bit

## Running Tests

```bash
make test
```

With coverage:

```bash
make test-coverage
```

## Common Issues

### "go: command not found"

- Make sure Go is installed: https://golang.org/dl/
- Verify installation: `go version`

### Permission Denied (Linux/macOS)

- Make init script executable: `chmod +x init.sh`
- Or use manual build steps above

### Module Errors

- Delete `go.sum` and run `go mod tidy` again
- Check network connectivity for downloading dependencies

## Docker (Optional)

If you prefer using Docker:

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o carspider ./cmd/carspider

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/carspider .
ENTRYPOINT ["./carspider"]
```

Build and run:
```bash
docker build -t carspider .
docker run -v $(pwd)/output:/app/output carspider
```

## Next Steps

After building:

1. Read [README.md](README.md) for usage examples
2. Customize with CLI options
3. Check output in `./output` directory
4. Review logs for any errors
