# Producer Service

The **Producer** is a Go service that streams telemetry data from a CSV file and publishes it to a specific topic in the custom MQ. It supports health checks for the MQ, graceful shutdown, and configurable streaming intervals.

---

## Features

* Streams telemetry data line-by-line from a CSV file.
* Publishes messages to a configurable **topic** "telemetry" in the MQ.
* **Concurrent health monitoring**: A separate goroutine monitors MQ health only during active data streaming.
* **Smart health checking**: Health checker runs every 5 seconds and stops streaming if MQ becomes unreachable for 3 consecutive checks.
* Graceful shutdown on completion of CSV streaming or external interrupt (Ctrl+C).

---

## Workflow

The Producer follows this execution workflow:

1. **Initialization**: Loads configuration and creates streamer, publisher, and health checker components.
2. **Data Streaming**: Main goroutine reads CSV file and publishes telemetry data to MQ at configured intervals, configured via env variable **INTERVAl**
3. **Concurrent Health Monitoring**: A separate goroutine monitors MQ health every 5 seconds, but **only runs during active data streaming**.
4. **Health Check Logic**: 
   - If MQ health check fails 3 consecutive times, the health checker cancels the context to stop streaming
   - If all data is successfully streamed, the main goroutine cancels the context, which signals the health checker to exit
5. **Graceful Shutdown**: Both goroutines coordinate through shared context for clean termination.

### Key Points:
- Health checker goroutine is **not running when no data is being streamed**
- Health monitoring starts only when `streamer.Run()` begins and stops when streaming completes or fails
- Uses context cancellation for coordination between streaming and health checking goroutines

---

## Configuration

Example `producer_config.json`:

```json
{
  "id": "producer-1",
  "source_file": "cisco-telemetry.csv",
  "mq_endpoint": "http://localhost:8080 or http://mq-service:8080",
  "topic": "telemetry",
  "interval": "2s"
}
```

| Field         | Description                                                           |
| ------------- | --------------------------------------------------------------------- |
| `id`          | Unique producer identifier                                            |
| `source_file` | Path to the CSV file containing telemetry data                        |
| `mq_endpoint` | MQ service endpoint (e.g., `http://localhost:8080`)                   |
| `topic`       | Topic to which the messages will be published                         |
| `interval`    | Streaming interval per message (`time.Duration` string, e.g., `"2s"`) |

---

## Folder Structure

```
producer/
 ├── cmd/producer/       # main entrypoint
 │    └── main.go
 ├── pkg/producer/       # streamer, publisher, health checker
 ├── configs/
 │    └── producer_config.json
 ├── data/
 │    └── sample.csv     # CSV file to stream
 └── go.mod
```

---

## Running the Producer

From the project root:

```bash
# Run with default config
go run ./cmd/producer --config ./configs/producer_config.json

# Or build and run binary
go build -o producer ./cmd/producer
./producer --config ./configs/producer_config.json

# The k8s deployemnt manifests are in separate folder and associated readme shall direct for producer installation.
```

* **Graceful shutdown:** Press `Ctrl+C` to stop the producer.
* **Health check:** Producer runs a separate goroutine for health monitoring that only operates during active data streaming. The health checker monitors MQ every 5 seconds and automatically stops streaming if the MQ becomes unreachable for 3 consecutive checks.

---

## Notes

* The CSV file should include a header row; each row after that represents a telemetry message.
* The producer publishes to a **single topic** as specified in the config.
* `interval` defines the sleep duration between sending each message.

