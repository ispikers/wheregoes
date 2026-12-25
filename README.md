# Wheregoes

A simple tool to find out where a URL redirects

### Installation

```shell
go install github.com/jorgejr568/wheregoes@latest
```

### Usage

```shell
wheregoes https://maps.google.com

# Output:
# 1. https://maps.google.com (302, 87.0223ms)
# 2. https://maps.google.com/maps (302, 163.3216ms)
# 3. https://www.google.com/maps (200, 101.5991ms)
```

Only public addresses are tracked. URLs that resolve to localhost or a private network are refused, in both the CLI and server mode. Proxy settings (`HTTP_PROXY`, `HTTPS_PROXY`) are ignored.

### Server Mode

You can also run wheregoes as a server:

```shell
wheregoes serve
```

This starts an HTTP server on port 8080 with REST API and WebSocket support for real-time URL tracking.

## Development

### Testing

This project has comprehensive test coverage. See [TESTING.md](TESTING.md) for detailed information about:

- Test structure and coverage reports
- Running different types of tests
- CI/CD pipeline
- Test philosophy and best practices

**Quick test commands:**
```bash
# Run all tests
make test

# Generate coverage report
make coverage

# Run comprehensive test suite
./scripts/test.sh
```

**Current test coverage:** 95.5% on core functionality
