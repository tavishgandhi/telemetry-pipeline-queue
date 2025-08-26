# Telemetry Message Queue (MQ) System

A high-performance, concurrent message queue system built in Go for handling telemetry data with batch processing and reliable delivery.

## **1. Key Responsibilities of MQ**

1. Accept **messages from producers** (POST `/publish/{topic_name}`).
2. Allow **consumer registration** to topics (POST `/register`) with a callback/webhook URL.
3. **Store messages per topic** in memory using buffered channels (for this exercise, no durable storage).
4. Send **messages in batches** to consumers in **round-robin** fashion.
5. Track **batch IDs** for acknowledgements (ACKs).
6. Track **consumer liveness** and only send to active consumers.
7. Provide **health endpoint** (`/health`) for producers to check MQ status.
8. **Worker pool architecture** for concurrent batch delivery.
9. **Batch reservation system** to prevent duplicate delivery.

---

## **2. Architecture Overview**

The system is organized into the following main packages:

```
pkg/mq/
├── broker/          # Main broker orchestrating all services
├── services/        # Core business logic services
│   ├── topic_manager.go
│   ├── consumer_manager.go  
│   ├── batch_creator.go
│   ├── batch_delivery.go
│   ├── message.go
│   └── batch.go
└── handlers/        # HTTP API handlers
    ├── producer_handlers.go
    ├── consumer_handlers.go
    └── utils.go
```

---

## **3. Major Components / Services**

### **3.1 Broker** (`broker/broker.go`)

Central orchestrator that:
- Initializes and coordinates all services
- Provides high-level API methods (`Produce`, `RegisterConsumer`, `Ack`)
- Manages service lifecycle (Start/Stop)
- Handles graceful shutdown

### **3.2 TopicManager** (`services/topic_manager.go`)

Manages all topics in the MQ system:
- **Buffered channels** for better concurrency `chan *Message`
- **Thread-safe operations** with `sync.RWMutex`
- **Overflow handling** with message dropping strategy
- **Consumer management** per topic

**Key Features:**
- Channel buffer of 5000 messages per topic
- Automatic topic creation on first message
- Round-robin consumer selection

### **3.3 ConsumerManager** (`services/consumer_manager.go`)

Tracks consumer lifecycle and health:
- **Optimized registration** with read-then-write locking pattern
- **Consumer health tracking** with failure counting
- **Thread-safe consumer state management**
- **Heartbeat functionality** for consumer liveness

**Key Features:**
- Concurrent consumer updates without blocking
- Automatic consumer deactivation on repeated failures
- Proper mutex hierarchy to prevent deadlocks

### **3.4 BatchCreator** (`services/batch_creator.go`)

Creates batches from topic message queues:
- **Non-blocking message draining** from channels
- **Configurable batch sizes**
- **Periodic batch creation** with ticker
- **Thread-safe batch storage**

### **3.5 BatchDeliveryService** (`services/batch_delivery.go`)

Delivers batches to consumers using worker pool pattern:
- **Worker pool architecture** for concurrent delivery
- **Batch reservation system** to prevent duplicate delivery
- **HTTP client pooling** for efficient connections
- **Retry mechanism** with configurable timeouts
- **Consumer failure tracking** and automatic deactivation

**Key Features:**
- Configurable number of workers
- Task queue for batch delivery coordination
- Proper error handling and resource cleanup

---

## **4. HTTP API Endpoints**

| Method | Path                    | Description                               |
|--------|-------------------------|-------------------------------------------|
| POST   | `/publish/{topic_name}` | Producer posts messages                   |
| GET    | `/health`               | MQ health check                          |
| POST   | `/register`             | Consumer registration with callback & topics |
| POST   | `/ack`                  | Consumer acknowledges a batch            |

### **API Request/Response Examples**

#### Publish Message
```bash
POST /publish/telemetry
{
  "payload": {"sensor": "temp", "value": 23.5},
  "timestamp": "2025-08-25T10:00:00Z"
}
```

#### Register Consumer
```bash
POST /register
{
  "id": "consumer-1",
  "callback": "http://consumer1:8081/webhook",
  "topics": ["telemetry", "alerts"]
}
```

#### Acknowledge Batch
```bash
POST /ack
{
  "topic": "telemetry",
  "batch_id": "batch-uuid-123"
}
```

---

## **5. System Architecture Diagrams**

### **5.1 Message Flow Sequence Diagram**
Make sure you have preview mermaid in your IDE to view the following diagrams.

```mermaid
sequenceDiagram
    participant P as Producer
    participant PH as Producer Handler
    participant B as Broker
    participant TM as Topic Manager
    participant Q as Topic Queue
    participant BC as Batch Creator
    participant BD as Batch Delivery
    participant W as Worker Pool
    participant C as Consumer
    participant CH as Consumer Handler
    
    Note over P,C: 1. Consumer Registration Phase
    C->>CH: POST /register {id, callback, topics}
    CH->>B: RegisterConsumer()
    B->>TM: AddConsumerToTopics()
    B->>CM: AddConsumer()
    CH-->>C: 200 OK
    
    Note over P,C: 2. Message Publishing Phase
    P->>PH: POST /publish/telemetry {payload, timestamp}
    PH->>B: Produce(topic, message)
    B->>TM: EnqueueMessage()
    TM->>Q: msg <- channel (non-blocking)
    PH-->>P: 200 OK
    
    Note over P,C: 3. Batch Creation Phase (Background)
    loop Every batch_interval
        BC->>TM: GetAllTopics()
        BC->>Q: Drain messages (non-blocking)
        BC->>BC: Create Batch{ID, Messages, Topic}
        BC->>TM: StoreBatch(batch)
    end
    
    Note over P,C: 4. Batch Delivery Phase (Background Workers)
    loop Continuous
        BD->>TM: GetPendingBatches()
        BD->>BD: Reserve Batch (prevent duplicate)
        BD->>BD: Create DeliveryTask
        BD->>W: task <- taskQueue
        
        W->>W: HTTP POST to Consumer Callback
        W->>C: POST {batch_id, messages}
        C-->>W: 200 OK (or error)
        
        alt Success
            W->>BD: Mark delivery success
        else Failure
            W->>BD: Mark failure, retry later
            W->>CM: Increment consumer failure count
        end
    end
    
    Note over P,C: 5. Acknowledgment Phase
    C->>CH: POST /ack {topic, batch_id}
    CH->>B: Ack(topic, batch_id)
    B->>TM: RemoveBatch(batch_id)
    CH-->>C: 200 OK
```

### **5.2 Batch Processing Flow**

```mermaid
flowchart TD
    subgraph Ingestion["Message Ingestion"]
        A[Messages arrive via /publish] --> B[Add to Topic Queue]
        B --> C{Queue Full?}
        C -->|No| D[Message Queued]
        C -->|Yes| E[Drop Message - Overflow]
    end
    
    subgraph Creation["Batch Creation Background Service"]
        F[Batch Creator Ticker] --> G[For each Topic]
        G --> H[Drain Messages Non-blocking]
        H --> I{Messages Available?}
        I -->|Yes| J[Create Batch Size 1-BatchSize]
        I -->|No| K[Skip Topic]
        J --> L[Store in Topic Batches Map]
    end
    
    subgraph Delivery["Batch Delivery Worker Pool"]
        M[Delivery Service Ticker] --> N[Scan All Topics]
        N --> O[Find Undelivered Batches]
        O --> P{Batch Available?}
        P -->|Yes| Q[Reserve Batch Set Timeout]
        P -->|No| R[Wait for next cycle]
        Q --> S[Create DeliveryTask]
        S --> T[Add to Task Queue]
        
        T --> U[Worker Pool]
        U --> V[Worker picks up task]
        V --> W[HTTP POST to Consumer]
        W --> X{Delivery Success?}
        X -->|Yes| Y[Mark as delivered]
        X -->|No| Z[Retry after timeout]
        Z --> AA{Max Retries?}
        AA -->|Yes| BB[Deactivate Consumer]
        AA -->|No| CC[Schedule Retry]
    end
    
    subgraph Acknowledgment
        DD[Consumer sends ACK] --> EE[Remove Batch from Memory]
        EE --> FF[Free Resources]
    end
    
    D --> F
    L --> M
    Y --> DD
    
    style J fill:#e8f5e8
    style Q fill:#fff3e0
    style W fill:#e1f5fe
    style BB fill:#ffebee
```

---

## **6. MQ Workflow**

1. **Producer publishes** message → `/publish/{topic_name}`
   - Message added to topic's buffered channel
   - Non-blocking with overflow handling

2. **Consumers register** → `/register` with callback URL & topic(s)
   - Consumer added to global registry and topic consumer lists
   - Optimized locking for concurrent registrations

3. **BatchCreator** (background service)
   - Periodically drains messages from topic channels
   - Forms batches of configurable size
   - Stores batches in topic's batch map

4. **BatchDeliveryService** (background service with worker pool)
   - Scans topics for undelivered batches
   - Reserves batches to prevent duplicate delivery
   - Dispatches delivery tasks to worker pool
   - Sends HTTP POST to consumer callbacks
   - Handles failures and retries

5. **Consumer ACKs** → `/ack`
   - Marks batch as acknowledged and removes from memory

---

## **7. Concurrency & Performance Features**

### **Thread Safety**
- **RWMutex usage** for read-heavy operations (topic access, consumer lookups)
- **Hierarchical locking** to prevent deadlocks
- **Channel-based messaging** for lock-free message passing

### **Performance Optimizations**
- **Buffered channels** instead of slices for message queues
- **Worker pool pattern** for concurrent batch delivery
- **HTTP client pooling** for efficient connections
- **Read-then-write locking** pattern for consumer registration
- **Pre-allocated maps** for better memory usage

### **Scalability Features**
- **Configurable batch sizes** and intervals
- **Adjustable worker pool size**
- **Overflow handling** with message dropping
- **Consumer failure detection** and automatic deactivation

---

## **8. Configuration**

The system uses JSON configuration (`configs/mq_config.json`):

```json
{
  "addr": ":8080",
  "batch_size": 50,
  "batch_interval": "2s",
  "delivery_interval": "2s", 
  "retry_timeout": "5s",
  "workers": 5
}
```

---

## **9. Running the System**

```bash
# Build and run
go mod tidy
go run cmd/mq/main.go

# The server starts on :8080 (or configured port)
# Logs show service startup and batch processing activity
```

### **Sample MQ Runtime Logs**

```log
2025/08/26 19:19:52 Configuration loaded: {Addr::8080 BatchSize:10 BatchInterval:2s DeliveryInterval:2s RetryTimeout:5s Workers:5}
2025/08/26 19:19:52 Starting broker services...
2025/08/26 19:19:52 Batch creator started...
2025/08/26 19:19:52 Batch delivery service started...
2025/08/26 19:19:52 MQ server starting on :8080

2025/08/26 19:20:05 Registering new consumer: 0c3a62e2-e29f-4d5a-ab25-740de245e762 for topics: [telemetry]
2025/08/26 19:20:05 Consumer registered with callback: http://10.244.0.69:8080/callback
2025/08/26 19:20:05 Adding consumer 0c3a62e2-e29f-4d5a-ab25-740de245e762 to topic telemetry

2025/08/26 19:20:05 Registering new consumer: 4d11dc26-953c-4c1b-9fac-c5f4f92fce1c for topics: [telemetry]
2025/08/26 19:20:05 Consumer registered with callback: http://10.244.0.68:8080/callback
2025/08/26 19:20:05 Adding consumer 4d11dc26-953c-4c1b-9fac-c5f4f92fce1c to topic telemetry

2025/08/26 19:20:05 Registering new consumer: 09264ccf-f8ee-4aeb-89f1-ce46e11dee4f for topics: [telemetry]
2025/08/26 19:20:05 Consumer registered with callback: http://10.244.0.67:8080/callback
2025/08/26 19:20:05 Adding consumer 09264ccf-f8ee-4aeb-89f1-ce46e11dee4f to topic telemetry

2025/08/26 19:20:20 Telemetry message received for topic telemetry: metric=DCGM_FI_DEV_GPU_UTIL, device=nvidia0, value=0.000000
2025/08/26 19:20:20 Message enqueued to topic: telemetry
2025/08/26 19:20:20 Formed batch of size 1 for topic telemetry

2025/08/26 19:20:21 Telemetry message received for topic telemetry: metric=DCGM_FI_DEV_GPU_UTIL, device=nvidia1, value=100.000000
2025/08/26 19:20:21 Message enqueued to topic: telemetry

2025/08/26 19:20:22 Telemetry message received for topic telemetry: metric=DCGM_FI_DEV_GPU_UTIL, device=nvidia2, value=0.000000
2025/08/26 19:20:22 Message enqueued to topic: telemetry
```

### **Log Breakdown**

**🚀 System Startup Phase (19:19:52)**
- Configuration loading with all parameters
- Service initialization sequence
- Server binding to port :8080

**👥 Consumer Registration Phase (19:20:05)**
- Multiple consumers registering simultaneously
- Each gets unique UUID and callback endpoint
- All subscribing to `telemetry` topic

**📊 Message Processing Phase (19:20:20+)**
- Real telemetry data (GPU utilization metrics)
- Messages queued immediately upon receipt
- Batch formation triggered based on configuration
```

The system is designed for high-throughput telemetry processing with robust error handling, concurrent processing, and reliable message delivery guarantees.


