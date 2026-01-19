# Anthropic API Proxy

A lightweight HTTP proxy server for the Anthropic API, written in Go. This proxy allows you to centralize API key management and provides full support for SSE streaming responses.

## Features

- Proxy all Anthropic API endpoints (Messages, Models, Batches, etc.)
- Pre-configured API key management via environment variables
- Full SSE (Server-Sent Events) streaming support for the Messages API
- Simple configuration via environment variables
- Built with Go standard library only (no external dependencies)
- Graceful shutdown handling
- Request logging with duration tracking

## Installation

### Prerequisites

- Go 1.16 or later

### Build from source

```bash
git clone <repository-url>
cd anthropic-api-proxy
go build -o anthropic-proxy
```

## Configuration

The proxy is configured using environment variables:

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `ANTHROPIC_API_KEY` | Yes | - | Your Anthropic API key |
| `PROXY_PORT` | No | 8080 | Port for the proxy server |
| `ANTHROPIC_API_BASE_URL` | No | https://api.anthropic.com | Anthropic API base URL |
| `LOG_LEVEL` | No | info | Log level |

Copy `.env.example` to `.env` and set your configuration:

```bash
cp .env.example .env
# Edit .env with your API key
```

## Usage

### Running the proxy

```bash
export ANTHROPIC_API_KEY=sk-ant-your-api-key-here
go run main.go
```

Or with the compiled binary:

```bash
export ANTHROPIC_API_KEY=sk-ant-your-api-key-here
./anthropic-proxy
```

The proxy will start on port 8080 (or your configured port) and forward all requests to the Anthropic API.

### Using the proxy

Replace the Anthropic API base URL with your proxy URL. The proxy will automatically inject the API key.

#### Non-streaming request

```bash
curl -X POST http://localhost:8080/v1/messages \
  -H "Content-Type: application/json" \
  -H "anthropic-version: 2023-06-01" \
  -d '{
    "model": "claude-sonnet-4-5-20250929",
    "max_tokens": 1024,
    "messages": [
      {"role": "user", "content": "Hello, Claude!"}
    ]
  }'
```

#### Streaming request

```bash
curl -X POST http://localhost:8080/v1/messages \
  -H "Content-Type: application/json" \
  -H "anthropic-version: 2023-06-01" \
  -d '{
    "model": "claude-sonnet-4-5-20250929",
    "max_tokens": 1024,
    "stream": true,
    "messages": [
      {"role": "user", "content": "Count to 10"}
    ]
  }'
```

#### Other endpoints

All Anthropic API endpoints are supported:

```bash
# List models
curl http://localhost:8080/v1/models \
  -H "anthropic-version: 2023-06-01"

# Create batch
curl -X POST http://localhost:8080/v1/messages/batches \
  -H "Content-Type: application/json" \
  -H "anthropic-version: 2023-06-01" \
  -d '{ ... }'
```

### Using with Anthropic SDK

You can configure the official Anthropic SDKs to use your proxy:

#### Python

```python
from anthropic import Anthropic

client = Anthropic(
    base_url="http://localhost:8080",
    # No need to set api_key - the proxy handles it
)

message = client.messages.create(
    model="claude-sonnet-4-5-20250929",
    max_tokens=1024,
    messages=[
        {"role": "user", "content": "Hello, Claude!"}
    ]
)
```

#### TypeScript/JavaScript

```typescript
import Anthropic from '@anthropic-ai/sdk';

const client = new Anthropic({
  baseURL: 'http://localhost:8080',
  // No need to set apiKey - the proxy handles it
});

const message = await client.messages.create({
  model: 'claude-sonnet-4-5-20250929',
  max_tokens: 1024,
  messages: [
    { role: 'user', content: 'Hello, Claude!' }
  ]
});
```

## Architecture

The proxy consists of three main components:

1. **Config Module** (`proxy/config.go`) - Manages environment variable configuration
2. **Handler** (`proxy/handler.go`) - Proxies HTTP requests and injects API key
3. **Stream Handler** (`proxy/stream.go`) - Handles SSE streaming responses

### Request Flow

1. Client sends request to proxy
2. Proxy copies request headers and body
3. Proxy injects `x-api-key` header with configured API key
4. Proxy forwards request to Anthropic API
5. For streaming responses, proxy flushes each SSE event in real-time
6. For non-streaming responses, proxy copies the full response

## Logging

The proxy logs:
- Server startup and configuration
- Each request: method, path, status code, duration
- Errors during request processing

Example log output:

```
2024/01/19 10:30:00 Starting Anthropic API proxy on port 8080
2024/01/19 10:30:00 Proxying requests to: https://api.anthropic.com
2024/01/19 10:30:15 POST /v1/messages 200 1.234s
2024/01/19 10:30:20 POST /v1/messages 200 5.678s (streaming)
```

## Deployment

### Docker

Create a `Dockerfile`:

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o anthropic-proxy

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/anthropic-proxy .
EXPOSE 8080
CMD ["./anthropic-proxy"]
```

Build and run:

```bash
docker build -t anthropic-proxy .
docker run -p 8080:8080 -e ANTHROPIC_API_KEY=sk-ant-... anthropic-proxy
```

### Systemd Service

Create `/etc/systemd/system/anthropic-proxy.service`:

```ini
[Unit]
Description=Anthropic API Proxy
After=network.target

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/anthropic-proxy
Environment="ANTHROPIC_API_KEY=sk-ant-your-key"
ExecStart=/opt/anthropic-proxy/anthropic-proxy
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

Enable and start:

```bash
sudo systemctl enable anthropic-proxy
sudo systemctl start anthropic-proxy
```

## Security Considerations

- Keep your `ANTHROPIC_API_KEY` secret and never commit it to version control
- Consider using HTTPS if exposing the proxy over the internet
- The proxy is designed for server-to-server communication
- Implement authentication if exposing the proxy to untrusted clients
- Consider rate limiting for production deployments

## License

MIT

## Contributing

Contributions are welcome! Please open an issue or submit a pull request.
