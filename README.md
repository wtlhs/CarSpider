# CarSpider

A robust, efficient web crawler for gasgoo.com automotive news articles.

## Features

- **Multi-category crawling**: Supports multiple article categories (class IDs 21, 22, 23, 25, 26, 27, 28, 32)
- **Pagination handling**: Automatic pagination with API parameter tracking
- **Anti-scraping protection**:
  - Realistic browser headers (User-Agent rotation)
  - Configurable rate limiting
  - Random delays between requests
  - Connection pooling and reuse
- **Concurrent processing**: Worker pool pattern for efficient parallel crawling
- **Resume capability**: Skip existing articles for interrupted runs
- **Structured logging**: Detailed progress tracking and error reporting
- **Clean output**: Articles saved as UTF-8 text files with proper formatting

## Installation

### Prerequisites

- Go 1.21 or higher

### Build from Source

```bash
# Clone the repository
git clone https://github.com/wtlhs/CarSpider.git
cd CarSpider

# Download dependencies
go mod download

# Build
make build

# The binary will be created at: bin/carspider
```

### Cross-Platform Build

```bash
make build-all
```

This creates binaries for:
- `bin/carspider-windows.exe`
- `bin/carspider-linux`
- `bin/carspider-macos`

## Usage

### Basic Usage

```bash
# Crawl all categories with default settings
carspider

# Crawl specific categories
carspider -c 23,25,27

# Custom output directory
carspider -o ./articles

# With custom rate limiting
carspider -m 3 -r 0.5

# Resume from previous run
carspider --resume
```

### Command-Line Options

| Option | Short | Type | Default | Description |
|--------|-------|------|---------|-------------|
| `--class-ids` | `-c` | string | "21,22,23,25,26,27,28,32" | Comma-separated class IDs |
| `--output` | `-o` | string | "./output" | Output directory |
| `--max-concurrent` | `-m` | int | 5 | Max concurrent goroutines |
| `--requests-per-second` | `-r` | float | 1.0 | Request rate limit |
| `--min-delay` | | duration | 2s | Minimum delay between requests |
| `--max-delay` | | duration | 5s | Maximum delay between requests |
| `--max-retries` | | int | 4 | Max retry attempts |
| `--overwrite` | | bool | false | Overwrite existing files |
| `--resume` | | bool | false | Skip existing articles |
| `--log-level` | `-l` | string | "INFO" | Log level (DEBUG/INFO/WARN/ERROR) |
| `--log-file` | | string | "" | Log file path |
| `--timeout` | | duration | 30s | HTTP request timeout |
| `--help` | `-h` | bool | false | Show help |
| `--version` | `-v` | bool | false | Show version |

### Examples

```bash
# Crawl category 23 with 2 concurrent workers
carspider -c 23 -m 2

# Debug mode with logging to file
carspider -l DEBUG --log-file crawler.log

# Very conservative settings to avoid blocking
carspider -r 0.2 --min-delay 5s --max-delay 10s

# Overwrite existing files (careful!)
carspider --overwrite
```

## Output Format

Articles are saved as UTF-8 text files with the following format:

```
Article Title

Article content paragraph 1.

Article content paragraph 2.

Article content paragraph 3.

---
URL: https://m.gasgoo.com/News/...
ClassID: 23
```

Paragraphs are separated by blank lines for easy segmentation.

## Architecture

```
CarSpider/
├── cmd/carspider/main.go          # CLI entry point
├── internal/
│   ├── crawler/                   # Core crawling logic
│   │   ├── client.go              # HTTP client with anti-scraping
│   │   ├── paginator.go           # Pagination handling
│   │   ├── scraper.go             # HTML parsing
│   │   └── ratelimit.go           # Rate limiting
│   ├── repository/                # Storage layer
│   │   ├── article.go             # Repository interface
│   │   └── file_repository.go     # File system implementation
│   ├── models/                    # Data models
│   │   ├── article.go
│   │   ├── request.go
│   │   └── response.go
│   ├── config/                    # Configuration
│   │   ├── config.go
│   │   └── defaults.go
│   └── logger/                    # Logging
│       └── logger.go
├── pkg/                           # Utilities
│   ├── utils/
│   │   ├── filename.go            # Filename sanitization
│   │   └── retry.go               # Retry logic
│   └── headers/
│       └── browser.go             # Browser headers
└── Makefile
```

## Anti-Scraping Strategy

1. **Request Headers**: Realistic User-Agent rotation, proper Referer, Accept headers
2. **Rate Limiting**: Token bucket algorithm with configurable rate
3. **Random Delays**: Variable delays (2-5 seconds default) with ±20% jitter
4. **Connection Reuse**: HTTP/2 support with connection pooling
5. **Exponential Backoff**: Retry logic for transient errors
6. **Behavioral Mimicry**: Non-fixed intervals, occasional longer pauses

## Development

### Running Tests

```bash
# Run all tests
make test

# Run with coverage
make test-coverage
```

### Code Quality

```bash
# Format code
make fmt

# Run go vet
make vet

# Run linter (requires golangci-lint)
make lint
```

### Adding New Features

1. Follow Go best practices and coding standards
2. Add tests for new functionality (target 80%+ coverage)
3. Update documentation as needed
4. Ensure thread-safety for concurrent operations

## Troubleshooting

### Getting Blocked

If you're experiencing blocking or rate limiting:

1. **Reduce request rate**: `carspider -r 0.2` (1 request every 5 seconds)
2. **Increase delays**: `carspider --min-delay 5s --max-delay 10s`
3. **Reduce concurrency**: `carspider -m 1` (single-threaded)
4. **Check logs**: Use `-l DEBUG --log-file crawler.log` for details

### Disk Space Issues

- Check available space before running: `df -h`
- Monitor during run: The crawler logs each saved article
- Consider processing fewer categories per run

### Network Errors

- Verify internet connectivity
- Check if the website is accessible
- Review logs for specific error messages
- Consider increasing `--timeout` value

## License

MIT License - See LICENSE file for details

## Contributing

Contributions are welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Make your changes with tests
4. Submit a pull request

## Disclaimer

This tool is for educational and research purposes. Please:

- Respect the website's terms of service
- Use conservative rate limits
- Don't overload the target server
- Be prepared to be blocked if you abuse the service
