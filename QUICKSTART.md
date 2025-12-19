# Quick Start Guide

Get up and running with the IoT Fleet Management Backend in 5 minutes!

## Prerequisites

- Go 1.21+ installed
- `curl` and `jq` for testing (optional)

## Step 1: Install Dependencies

```bash
cd fleet-management
go mod download
```

## Step 2: Start the Server

```bash
go run cmd/server/main.go
```

You should see:
```
🚀 IoT Fleet Management Server starting on :8080
```

## Step 3: Test the API

Open a new terminal and try these commands:

### Register a Device
```bash
curl -X POST http://localhost:8080/api/v1/devices/register \
  -H "Content-Type: application/json" \
  -d '{
    "device_id": "my-first-device",
    "model": "IoT-Gateway",
    "firmware_version": "1.0.0"
  }'
```

### Submit Telemetry
```bash
curl -X POST http://localhost:8080/api/v1/telemetry/my-first-device \
  -H "Content-Type: application/json" \
  -d '{
    "temperature": 72.5,
    "battery": 85.0,
    "signal_strength": -45
  }'
```

### Get Device Info
```bash
curl http://localhost:8080/api/v1/devices/my-first-device
```

## Step 4: Run the Demo Script

```bash
bash examples/api_demo.sh
```

This will demonstrate all features of the system.

## Step 5: Run Tests

```bash
go test ./tests/... -v
```

## Common Commands

```bash
# Build binary
go build -o fleet-server cmd/server/main.go

# Run with Makefile
make run

# Run tests
make test

# Format code
make fmt
```

## API Endpoints Overview

- **Devices**: `/api/v1/devices/*`
- **Firmware**: `/api/v1/firmware/*`
- **Telemetry**: `/api/v1/telemetry/*`
- **Commands**: `/api/v1/commands/*`
- **Alerts**: `/api/v1/alerts/*`

## Authentication

For development, authentication is optional. To use an API key:

```bash
curl -H "X-API-Key: demo-api-key-12345" http://localhost:8080/api/v1/devices
```

Valid keys:
- `demo-api-key-12345`
- `test-key`

## Next Steps

1. Read the [README.md](README.md) for comprehensive documentation
2. Explore [examples/api_demo.sh](examples/api_demo.sh) for API examples
3. Check [PROJECT_SUMMARY.md](PROJECT_SUMMARY.md) for architecture details
4. Review [tests/](tests/) for usage examples

## Troubleshooting

**Port already in use?**
```bash
# Find process using port 8080
lsof -i :8080
# Kill it or change the port in main.go
```

**Dependencies not found?**
```bash
go mod tidy
go mod download
```

**Tests failing?**
```bash
# Clean and reinstall
go clean -testcache
go test ./tests/... -v
```

## Quick API Test Sequence

```bash
# 1. Register device
curl -X POST http://localhost:8080/api/v1/devices/register \
  -H "Content-Type: application/json" \
  -d '{"device_id": "test-001", "model": "Sensor", "firmware_version": "1.0.0"}'

# 2. Create alert rule
curl -X POST http://localhost:8080/api/v1/alerts/rules \
  -H "Content-Type: application/json" \
  -d '{"name": "High Temp", "metric": "temperature", "operator": ">", "threshold": 75.0, "severity": "high"}'

# 3. Send telemetry (triggers alert)
curl -X POST http://localhost:8080/api/v1/telemetry/test-001 \
  -H "Content-Type: application/json" \
  -d '{"temperature": 85.0, "battery": 75.0, "signal_strength": -50}'

# 4. Check alerts
curl http://localhost:8080/api/v1/alerts?device_id=test-001

# 5. Send command
curl -X POST http://localhost:8080/api/v1/commands/test-001 \
  -H "Content-Type: application/json" \
  -d '{"type": "reboot", "payload": {"delay_seconds": 30}}'
```

## Development Workflow

```bash
# Terminal 1: Run server with auto-reload (requires air)
air

# Terminal 2: Run tests on changes
find . -name "*.go" | entr -c go test ./tests/... -v

# Terminal 3: Test API calls
curl http://localhost:8080/api/v1/devices
```

## Production Deployment

For production use, consider:

1. **Build optimized binary**:
   ```bash
   CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o fleet-server cmd/server/main.go
   ```

2. **Add environment variables**: PORT, LOG_LEVEL, etc.

3. **Use proper database**: Replace memory store with PostgreSQL

4. **Enable TLS**: Add certificate configuration

5. **Add monitoring**: Prometheus metrics, health checks

6. **Deploy**: Docker, Kubernetes, or systemd service

See [README.md](README.md) for the full production checklist.

---

**Happy Building! 🚀**

