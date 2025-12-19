# IoT Device Fleet Management Backend

A lightweight, production-inspired backend service for managing IoT device fleets. Built with Go and the Gin framework, this system provides comprehensive device management, firmware updates, telemetry monitoring, command distribution, and intelligent alerting.

## 🚀 Features

### 1. Device Registration & Management
- Register IoT devices with unique identifiers
- Track device model, firmware version, and metadata
- Prevent duplicate device registrations
- Real-time device status tracking (online/offline)

### 2. Firmware Management
- Upload and manage firmware versions with metadata
- Assign firmware updates to specific devices
- Device polling for available updates
- Checksum verification support

### 3. Device Heartbeat
- Track device connectivity via heartbeat endpoints
- Automatic online/offline status updates
- Last-seen timestamp tracking

### 4. Command Distribution (MQTT Stub)
- Send commands to devices via MQTT protocol
- Command status tracking (pending, sent, delivered, failed)
- Simulated MQTT implementation for development
- Command history per device

### 5. Telemetry Collection
- Collect device telemetry data (temperature, battery, signal strength)
- Time-series storage with timestamps
- Query recent telemetry data
- Real-time data ingestion

### 6. Intelligent Alerting Engine
- Define custom alert rules with thresholds
- Support for multiple metrics and operators (>, <, >=, <=, ==)
- Automatic alert generation on telemetry ingestion
- Alert severity levels (low, medium, high, critical)
- Alert status management (active, acknowledged, resolved)
- Background alert processing

### 7. Cross-Cutting Concerns
- API key authentication middleware
- Structured request/response logging
- Centralized error handling
- RESTful API design

## 📁 Project Structure

```
fleet-management/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── api/                     # HTTP handlers
│   │   ├── devices.go
│   │   ├── firmware.go
│   │   ├── telemetry.go
│   │   ├── commands.go
│   │   └── alerts.go
│   ├── models/                  # Data models
│   │   ├── device.go
│   │   ├── firmware.go
│   │   ├── telemetry.go
│   │   ├── command.go
│   │   └── alert.go
│   ├── services/                # Business logic
│   │   ├── device_service.go
│   │   ├── firmware_service.go
│   │   ├── telemetry_service.go
│   │   ├── command_service.go
│   │   └── alert_engine.go
│   ├── store/                   # Data storage
│   │   └── memory_store.go
│   ├── queue/                   # Message queue
│   │   └── mqtt_stub.go
│   ├── middleware/              # HTTP middleware
│   │   ├── auth.go
│   │   ├── logging.go
│   │   └── error.go
│   └── utils/                   # Utilities
│       ├── id.go
│       └── time.go
├── tests/                       # Unit tests
│   ├── device_test.go
│   ├── alert_engine_test.go
│   └── firmware_test.go
├── go.mod
└── README.md
```

## 🛠️ Installation & Setup

### Prerequisites
- Go 1.21 or higher
- Git (optional)

### Installation

1. Clone or download the project:
```bash
cd fleet-management
```

2. Install dependencies:
```bash
go mod download
```

3. Run the server:
```bash
go run cmd/server/main.go
```

The server will start on `http://localhost:8080`

### Running Tests

```bash
go test ./tests/... -v
```

## 📚 API Documentation

### Base URL
```
http://localhost:8080/api/v1
```

### Authentication
Include the API key in the request header:
```
X-API-Key: demo-api-key-12345
```

For development/testing, authentication can be bypassed by omitting the header.

---

## Device Endpoints

### Register Device
```http
POST /api/v1/devices/register
Content-Type: application/json

{
  "device_id": "device-001",
  "model": "IoT-Gateway-Pro",
  "firmware_version": "1.0.0",
  "metadata": {
    "location": "warehouse-a"
  }
}
```

### Get All Devices
```http
GET /api/v1/devices
```

### Get Device by ID
```http
GET /api/v1/devices/{id}
```

### Send Heartbeat
```http
POST /api/v1/devices/{id}/heartbeat
Content-Type: application/json

{
  "timestamp": "2024-01-15T10:30:00Z"
}
```

---

## Firmware Endpoints

### Upload Firmware
```http
POST /api/v1/firmware/upload
Content-Type: application/json

{
  "version": "2.0.0",
  "description": "Major update with security patches",
  "url": "https://cdn.example.com/firmware/v2.0.0.bin",
  "checksum": "sha256:abc123def456...",
  "size": 2048576
}
```

### Get All Firmware
```http
GET /api/v1/firmware
```

### Get Firmware by Version
```http
GET /api/v1/firmware/{version}
```

### Assign Firmware to Device
```http
POST /api/v1/firmware/assign/{deviceId}
Content-Type: application/json

{
  "version": "2.0.0"
}
```

### Check for Firmware Update
```http
GET /api/v1/firmware/check/{deviceId}
```

---

## Telemetry Endpoints

### Submit Telemetry Data
```http
POST /api/v1/telemetry/{deviceId}
Content-Type: application/json

{
  "temperature": 72.5,
  "battery": 85.0,
  "signal_strength": -45
}
```

### Get Device Telemetry
```http
GET /api/v1/telemetry/{deviceId}?limit=10
```

---

## Command Endpoints

### Send Command to Device
```http
POST /api/v1/commands/{deviceId}
Content-Type: application/json

{
  "type": "reboot",
  "payload": {
    "delay_seconds": 30
  }
}
```

### Get Device Commands
```http
GET /api/v1/commands/{deviceId}
```

### Get Command Status
```http
GET /api/v1/commands/status/{commandId}
```

---

## Alert Endpoints

### Create Alert Rule
```http
POST /api/v1/alerts/rules
Content-Type: application/json

{
  "name": "High Temperature Alert",
  "metric": "temperature",
  "operator": ">",
  "threshold": 80.0,
  "severity": "high"
}
```

**Supported Metrics:** `temperature`, `battery`, `signal_strength`  
**Supported Operators:** `>`, `<`, `>=`, `<=`, `==`  
**Severity Levels:** `low`, `medium`, `high`, `critical`

### Get All Alert Rules
```http
GET /api/v1/alerts/rules
```

### Get Alert Rule by ID
```http
GET /api/v1/alerts/rules/{id}
```

### Delete Alert Rule
```http
DELETE /api/v1/alerts/rules/{id}
```

### Get Alerts
```http
GET /api/v1/alerts?device_id=device-001&status=active
```

### Get Alert by ID
```http
GET /api/v1/alerts/{id}
```

### Update Alert Status
```http
PATCH /api/v1/alerts/{id}
Content-Type: application/json

{
  "status": "acknowledged"
}
```

**Alert Statuses:** `active`, `acknowledged`, `resolved`

---

## Health Check

### Check Server Health
```http
GET /health
```

---

## 🔧 Configuration

### Environment Variables
Currently, the application uses sensible defaults. Future versions may support:
- `PORT` - Server port (default: 8080)
- `LOG_LEVEL` - Logging level
- `MQTT_BROKER` - MQTT broker URL for production

### API Keys
For development, valid API keys are:
- `demo-api-key-12345`
- `test-key`

In production, implement proper key management with a database or secrets manager.

## ⚠️ Limitations & TODO Items

### Current Limitations

1. **No Persistence**: All data is stored in memory and lost on restart
   - TODO: Add database support (PostgreSQL, MongoDB, or SQLite)

2. **MQTT Stub**: Command delivery is simulated
   - TODO: Integrate with real MQTT broker (Mosquitto, AWS IoT, etc.)

3. **Basic Authentication**: Simple API key validation
   - TODO: Implement JWT tokens, OAuth2, or certificate-based auth

4. **No Rate Limiting**: API endpoints are unprotected from abuse
   - TODO: Add rate limiting middleware

5. **Single Instance**: Not designed for horizontal scaling
   - TODO: Add Redis for distributed state, message queue for commands

6. **No TLS/HTTPS**: HTTP only in development
   - TODO: Add TLS certificate configuration

7. **Limited Telemetry Storage**: Unbounded memory growth
   - TODO: Implement time-series database (InfluxDB, TimescaleDB)

8. **No Device Authentication**: Devices don't authenticate themselves
   - TODO: Add device certificates or token-based auth

9. **Basic Alert Rules**: Simple threshold-based rules only
   - TODO: Add complex rules with multiple conditions, time windows

10. **No Web Dashboard**: API only
    - TODO: Build React/Vue frontend for visualization

### Production Readiness Checklist

- [ ] Replace in-memory store with persistent database
- [ ] Integrate real MQTT broker
- [ ] Add comprehensive input validation
- [ ] Implement request rate limiting
- [ ] Add API versioning strategy
- [ ] Set up structured logging (JSON format)
- [ ] Add metrics collection (Prometheus)
- [ ] Implement health checks with dependencies
- [ ] Add graceful shutdown handling
- [ ] Configure CORS for frontend integration
- [ ] Add API documentation (Swagger/OpenAPI)
- [ ] Implement backup/restore procedures
- [ ] Add monitoring and alerting
- [ ] Configure TLS/HTTPS
- [ ] Add Docker containerization
- [ ] Create Kubernetes deployment manifests

## 🧪 Testing

### Running Tests
```bash
# Run all tests
go test ./tests/... -v

# Run specific test file
go test ./tests/device_test.go -v

# Run with coverage
go test ./tests/... -cover
```

### Test Coverage
- Device registration and management
- Alert rule creation and evaluation
- Firmware upload and assignment
- Heartbeat tracking

## 📊 Example Usage Flow

```bash
# 1. Register a device
curl -X POST http://localhost:8080/api/v1/devices/register \
  -H "Content-Type: application/json" \
  -d '{
    "device_id": "sensor-001",
    "model": "TempSensor-V2",
    "firmware_version": "1.0.0"
  }'

# 2. Create an alert rule for high temperature
curl -X POST http://localhost:8080/api/v1/alerts/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "High Temp Alert",
    "metric": "temperature",
    "operator": ">",
    "threshold": 75.0,
    "severity": "critical"
  }'

# 3. Submit telemetry data (triggers alert if temp > 75)
curl -X POST http://localhost:8080/api/v1/telemetry/sensor-001 \
  -H "Content-Type: application/json" \
  -d '{
    "temperature": 85.5,
    "battery": 80.0,
    "signal_strength": -50
  }'

# 4. Check for alerts
curl http://localhost:8080/api/v1/alerts?device_id=sensor-001

# 5. Send a command to the device
curl -X POST http://localhost:8080/api/v1/commands/sensor-001 \
  -H "Content-Type: application/json" \
  -d '{
    "type": "update_interval",
    "payload": {
      "interval_seconds": 60
    }
  }'

# 6. Upload new firmware
curl -X POST http://localhost:8080/api/v1/firmware/upload \
  -H "Content-Type: application/json" \
  -d '{
    "version": "1.1.0",
    "description": "Bug fixes",
    "url": "https://cdn.example.com/fw-1.1.0.bin",
    "checksum": "sha256:xyz789",
    "size": 1048576
  }'

# 7. Check for firmware updates
curl http://localhost:8080/api/v1/firmware/check/sensor-001
```

## 🏗️ Architecture Decisions

### Why Gin Framework?
- Lightweight and fast HTTP router
- Built-in middleware support
- Excellent documentation
- Active community

### Why In-Memory Storage?
- Simplicity for demo/development
- Fast read/write operations
- No external dependencies
- Easy to swap with real database

### Why MQTT Stub?
- Demonstrates command pattern
- No broker setup required for testing
- Easy to replace with real MQTT client
- Logs provide visibility into command flow

### Service Layer Pattern
- Separation of concerns
- Business logic isolated from HTTP handlers
- Easy to test
- Reusable across different interfaces (REST, gRPC, CLI)

## 📝 License

This is a demonstration project. Feel free to use and modify as needed.

## 🤝 Contributing

This is a learning/demonstration project. Suggestions and improvements are welcome!

## 📧 Contact

For questions or feedback, please open an issue in the repository.

---

**Note**: This is a demonstration project showcasing IoT fleet management patterns. For production use, address the limitations listed above and implement proper security, persistence, and monitoring.

