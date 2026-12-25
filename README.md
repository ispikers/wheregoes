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

#### Works with local URLs too:

```shell
wheregoes http://localhost:8080

# Output:
# 1. http://localhost:8080 (200, 1.2ms)
```

Set `DISABLE_LOCAL=true` to refuse URLs that resolve to localhost or a private network.

### Server Mode

You can also run wheregoes as a server:

```shell
wheregoes serve
```

This starts an HTTP server on port 8080 with REST API and WebSocket support for real-time URL tracking.

The server refuses URLs that resolve to localhost or a private network. Set `DISABLE_LOCAL=false` to allow them, but only if everyone who can reach the server is trusted.

Proxy settings (`HTTP_PROXY`, `HTTPS_PROXY`) are ignored while local URLs are refused.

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
