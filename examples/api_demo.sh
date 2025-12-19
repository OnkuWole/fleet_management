#!/bin/bash

# IoT Fleet Management API Demo Script
# This script demonstrates the core functionality of the fleet management system

BASE_URL="http://localhost:8080/api/v1"
API_KEY="demo-api-key-12345"

echo "🚀 IoT Fleet Management API Demo"
echo "================================="
echo ""

# 1. Register a device
echo "1️⃣  Registering device..."
curl -s -X POST "$BASE_URL/devices/register" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "device_id": "sensor-demo-001",
    "model": "TempSensor-Pro",
    "firmware_version": "1.0.0",
    "metadata": {
      "location": "warehouse-a",
      "zone": "zone-1"
    }
  }' | jq '.'
echo ""

# 2. Create alert rule for high temperature
echo "2️⃣  Creating alert rule for high temperature..."
curl -s -X POST "$BASE_URL/alerts/rules" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "name": "High Temperature Alert",
    "metric": "temperature",
    "operator": ">",
    "threshold": 75.0,
    "severity": "critical"
  }' | jq '.'
echo ""

# 3. Create alert rule for low battery
echo "3️⃣  Creating alert rule for low battery..."
curl -s -X POST "$BASE_URL/alerts/rules" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "name": "Low Battery Alert",
    "metric": "battery",
    "operator": "<",
    "threshold": 20.0,
    "severity": "high"
  }' | jq '.'
echo ""

# 4. Submit telemetry (will trigger high temp alert)
echo "4️⃣  Submitting telemetry data (high temperature)..."
curl -s -X POST "$BASE_URL/telemetry/sensor-demo-001" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "temperature": 85.5,
    "battery": 75.0,
    "signal_strength": -45
  }' | jq '.'
echo ""

# 5. Submit normal telemetry
echo "5️⃣  Submitting normal telemetry data..."
curl -s -X POST "$BASE_URL/telemetry/sensor-demo-001" \
  -H "Content-Type: application/json" \
  -H "X-API-KEY: $API_KEY" \
  -d '{
    "temperature": 68.0,
    "battery": 82.0,
    "signal_strength": -42
  }' | jq '.'
echo ""

# 6. Check alerts
echo "6️⃣  Checking alerts for device..."
curl -s -X GET "$BASE_URL/alerts?device_id=sensor-demo-001" \
  -H "X-API-Key: $API_KEY" | jq '.'
echo ""

# 7. Upload firmware
echo "7️⃣  Uploading new firmware version..."
curl -s -X POST "$BASE_URL/firmware/upload" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "version": "2.0.0",
    "description": "Major update with bug fixes and new features",
    "url": "https://cdn.example.com/firmware/v2.0.0.bin",
    "checksum": "sha256:abc123def456789",
    "size": 2097152
  }' | jq '.'
echo ""

# 8. Check for firmware update
echo "8️⃣  Checking for firmware updates..."
curl -s -X GET "$BASE_URL/firmware/check/sensor-demo-001" \
  -H "X-API-Key: $API_KEY" | jq '.'
echo ""

# 9. Send command to device
echo "9️⃣  Sending command to device..."
curl -s -X POST "$BASE_URL/commands/sensor-demo-001" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "type": "reboot",
    "payload": {
      "delay_seconds": 30,
      "reason": "firmware_update"
    }
  }' | jq '.'
echo ""

# 10. Get device commands
echo "🔟 Getting device commands..."
curl -s -X GET "$BASE_URL/commands/sensor-demo-001" \
  -H "X-API-Key: $API_KEY" | jq '.'
echo ""

# 11. Send heartbeat
echo "1️⃣1️⃣  Sending device heartbeat..."
curl -s -X POST "$BASE_URL/devices/sensor-demo-001/heartbeat" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{}' | jq '.'
echo ""

# 12. Get device info
echo "1️⃣2️⃣  Getting device information..."
curl -s -X GET "$BASE_URL/devices/sensor-demo-001" \
  -H "X-API-Key: $API_KEY" | jq '.'
echo ""

# 13. Get all devices
echo "1️⃣3️⃣  Getting all devices..."
curl -s -X GET "$BASE_URL/devices" \
  -H "X-API-Key: $API_KEY" | jq '.'
echo ""

# 14. Get telemetry history
echo "1️⃣4️⃣  Getting telemetry history..."
curl -s -X GET "$BASE_URL/telemetry/sensor-demo-001?limit=5" \
  -H "X-API-Key: $API_KEY" | jq '.'
echo ""

echo "✅ Demo completed!"
echo ""
echo "Note: Make sure the server is running on $BASE_URL"
echo "Start server with: go run cmd/server/main.go"

