# Telemetry Consumer Service

A Go-based service that consumes GPU telemetry data from a message queue and stores it in MySQL.

## Quick Start

### Prerequisites
- Go 1.24+
- MySQL database
- Message Queue service

### Environment Variables
```bash
export MYSQL_DSN="user:pass@tcp(localhost:3306)/gpu?parseTime=true"
export MQ_URL="http://localhost:8080"
export CALLBACK_ADDR="http://localhost:9000/callback"
export PORT="9000"
```

### Database Setup
```sql
CREATE TABLE telemetry (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    timestamp DATETIME NOT NULL,
    metric_name VARCHAR(255) NOT NULL,
    gpu_id VARCHAR(100),
    device VARCHAR(100),
    uuid VARCHAR(100),
    modelName VARCHAR(255),
    hostname VARCHAR(255),
    container VARCHAR(255),
    pod VARCHAR(255),
    namespace VARCHAR(255),
    value JSON,
    labels_raw TEXT,
    processed_timestamp DATETIME NOT NULL,
    INDEX idx_timestamp (timestamp),
    INDEX idx_gpu_id (gpu_id),
    INDEX idx_metric_name (metric_name)
);
```

### Run
```bash
go mod download
go build -o consumer ./cmd/consumer
./consumer
```

## Architecture

```
[Message Queue] → [HTTP POST /callback] → [Consumer Service] → [MySQL Database]
                                               ↓
                                         [GET /health]
```

## API Endpoints

### `POST /callback`
Receives telemetry batches from MQ.

**Request:**
```json
{
  "topic": "telemetry",
  "batch_id": "batch_123",
  "messages": [
    {
      "timestamp": "2025-08-25T10:00:00Z",
      "metric_name": "gpu_utilization",
      "gpu_id": "GPU-0",
      "value": 85.5,
      ...
    }
  ]
}
```

**Responses:**
- `200` - Success
- `400` - Invalid payload
- `500` - Processing error

### `GET /health`
Returns `200 OK` with `"ok"` body.

## Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `MYSQL_DSN` | MySQL connection string | Required |
| `MQ_URL` | Message queue base URL | `http://localhost:8080` |
| `CALLBACK_ADDR` | This service's callback URL | `http://localhost:9000/callback` |
| `PORT` | HTTP server port | `9000` |

## Development

### Project Structure
```
consumer/
├── cmd/consumer/main.go       # Entry point
├── pkg/consumer/              # Core logic
│   ├── consumer_config.go     # Configuration
│   ├── db.go                  # Database operations
│   ├── handlers.go            # HTTP handlers
│   ├── mq.go                  # MQ integration
│   └── service.go             # Data structures
└── go.mod
```

### Testing
```bash
go test -v ./pkg/consumer
```

**Coverage:** 70.8%

### Running Locally
```bash
# Start dependencies (MySQL, MQ)
export MYSQL_DSN="user:pass@tcp(localhost:3306)/gpu?parseTime=true"
export MQ_URL="http://localhost:8080"

go run ./cmd/consumer/main.go
```

## How It Works

1. **Startup**: Registers with MQ for `telemetry` topic
2. **Processing**: Receives batches via `/callback`, stores in MySQL
3. **Acknowledgment**: Sends ACK to MQ after successful storage
4. **Monitoring**: Health endpoint for service monitoring

## Error Handling

- Database failures return `500` status
- Invalid payloads return `400` status
- Failed MQ ACKs are logged but don't affect response
- Service fails to start if DB/MQ unreachable

## Troubleshooting

**Common Issues:**
- **DB Connection**: Verify MySQL running and DSN format
- **MQ Registration**: Check MQ service availability
- **No Messages**: Verify callback URL accessible from MQ