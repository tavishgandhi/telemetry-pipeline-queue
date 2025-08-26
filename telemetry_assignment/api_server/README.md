# GPU Telemetry API Server

REST API server for querying GPU telemetry data from MySQL database with OpenAPI/Swagger documentation.

## Features

- List all GPUs with telemetry data
- Query telemetry by GPU with time filtering
- Health check endpoint
- Interactive Swagger UI at `/swagger/index.html`
- CORS enabled

## Quick Start

### Prerequisites
- Go 1.24+
- MySQL database with telemetry data

### Environment Variables
| Variable | Default | Description |
|----------|---------|-------------|
| `MYSQL_HOST` | `mysql-service` | MySQL hostname |
| `MYSQL_PORT` | `3306` | MySQL port |
| `MYSQL_USER` | `mquser` | MySQL username |
| `MYSQL_PASSWORD` | `mqpassword` | MySQL password |
| `MYSQL_DATABASE` | `gpu` | Database name |
| `API_PORT` | `8081` | API server port |

### Running Locally

1. **Install dependencies:**
   ```bash
   go mod tidy
   ```

2. **Generate Swagger docs:**
   ```bash
   go install github.com/swaggo/swag/cmd/swag@latest
   swag init -g cmd/server/main.go
   ```

3. **Run with local MySQL:**
   ```bash
   # Port forward MySQL if using Kubernetes
   kubectl port-forward service/mysql-service 3306:3306
   
   # Start server
   MYSQL_HOST=localhost go run cmd/server/main.go
   ```

4. **Access Swagger UI:** `http://localhost:8081/swagger/index.html`

## API Endpoints

### Health Check
```
GET /health
```

### List GPUs
```
GET /api/v1/gpus
```

### Get GPU Telemetry
```
GET /api/v1/gpus/{gpu_id}/telemetry?start_time=2024-01-01T00:00:00Z&end_time=2024-01-31T23:59:59Z
```

## Example Usage

```bash
# Health check
curl http://localhost:8081/health

# List all GPUs
curl http://localhost:8081/api/v1/gpus

# Get GPU telemetry with time filter
curl "http://localhost:8081/api/v1/gpus/GPU-001/telemetry?start_time=2024-01-01T00:00:00Z"
```

## Development

### Build
```bash
go build -o api-server cmd/server/main.go
```

### Test
```bash
go test ./...
```

### Docker
```bash
docker build -t api-server .
docker run -p 8081:8081 -e MYSQL_HOST=localhost api-server
```

### Update Swagger Documentation
```bash
# After modifying handlers
swag init -g cmd/server/main.go
```

## Deployment

**Kubernetes:**
```bash
# Port forward for testing
kubectl port-forward service/api-server-service 8081:8081
```

**Production Notes:**
- Use Kubernetes secrets for environment variables
- Consider disabling Swagger UI in production
- Configure health checks and resource limits
