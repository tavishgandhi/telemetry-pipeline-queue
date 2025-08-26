# GPU Telemetry Pipeline - Kubernetes Deployment

A distributed telemetry processing system built with Go, designed to collect, queue, and store GPU telemetry data using Kubernetes.

## 🏗️ Architecture Overview

```mermaid
graph TB
    subgraph "Kubernetes Cluster"
        subgraph "Producer Layer"
            P1[Producer Pod-1<br/>Generates telemetry data]
            P2[Producer Pod-2<br/>Generates telemetry data]
        end
        
        subgraph "Message Queue Layer"
            MQS[mq-service<br/>ClusterIP:8080]
            MQH[mq-headless<br/>Headless:8080]
            MQ[MQ StatefulSet<br/>mq-0 Pod<br/>• Receives data<br/>• Queues messages<br/>• Distributes to consumers]
        end
        
        subgraph "Consumer Layer"
            CS[consumer-service<br/>ClusterIP:8080]
            C1[Consumer Pod-1<br/>• Registers with MQ using POD-IP<br/>• Provides unique callback endpoint<br/>• Processes messages]
            C2[Consumer Pod-2<br/>• Registers with MQ using POD-IP<br/>• Provides unique callback endpoint<br/>• Processes messages]
            C3[Consumer Pod-3<br/>• Registers with MQ using POD-IP<br/>• Provides unique callback endpoint<br/>• Processes messages]
        end
        
        subgraph "Database Layer"
            MS[mysql-service<br/>ClusterIP:3306]
            MYSQL[MySQL Pod<br/>Database: gpu<br/>Table: telemetry<br/>• id, timestamp, metric_name<br/>• gpu_id, device, uuid<br/>• hostname, value, labels]
        end
        
        subgraph "Storage & Config"
            PVC[mysql-pvc<br/>Persistent Volume]
            SECRET[mysql-secret<br/>Database credentials]
            CM[mysql-configmap<br/>Init scripts]
        end
    end
    
    %% Data Flow
    P1 -->|HTTP POST| MQS
    P2 -->|HTTP POST| MQS
    MQS --> MQ
    MQH --> MQ
    
    MQ -->|HTTP Callback| CS
    CS --> C1
    CS --> C2
    CS --> C3
    
    C1 -->|SQL INSERT| MS
    C2 -->|SQL INSERT| MS
    C3 -->|SQL INSERT| MS
    MS --> MYSQL
    
    %% Storage connections
    MYSQL -.->|uses| PVC
    MYSQL -.->|uses| SECRET
    MYSQL -.->|uses| CM
    
    %% Styling
    classDef producer fill:#e1f5fe
    classDef mq fill:#f3e5f5
    classDef consumer fill:#e8f5e8
    classDef database fill:#fff3e0
    classDef storage fill:#fafafa
    
    class P1,P2 producer
    class MQS,MQH,MQ mq
    class CS,C1,C2,C3 consumer
    class MS,MYSQL database
    class PVC,SECRET,CM storage
```

## 📦 Components

| Component | Type | Replicas | Purpose |
|-----------|------|----------|---------|
| **Producer** | Deployment | 1 | Generates and sends telemetry data to MQ |
| **MQ (Message Queue)** | StatefulSet | 1 | Receives, queues, and distributes telemetry messages |
| **Consumer** | Deployment | 3 | Each pod registers with MQ using its POD-IP/callback, processes messages and stores data in MySQL |
| **MySQL** | Deployment | 1 | Persistent storage for telemetry data |
| **API Server** | - | - | (Optional) External interface for data access |

## 🌐 Network Services

| Service Name | Type | Port | Purpose |
|-------------|------|------|---------|
| `mq-service` | ClusterIP | 8080 | Load balancer for MQ access |
| `mq-headless` | Headless | 8080 | StatefulSet stable network identity |
| `consumer-service` | ClusterIP | 8080 | Load balancer for consumer callbacks |
| `mysql-service` | ClusterIP | 3306 | Database access |

## 🚀 Quick Start

### Prerequisites

- Kubernetes cluster (minikube, kind, or cloud provider)
- Docker
- kubectl configured
- Go 1.24+ (for building applications)

### 1. Clone and Setup

```bash
# Navigate to the k8s-manifests directory
cd k8s-manifests

# Make scripts executable
chmod +x build-images.sh deploy.sh
```

### 2. Build Application Images

```bash
# Configure Docker for Minikube (if using minikube)
eval $(minikube docker-env)

# Build all application images
./build-images.sh
```

This script will build:
- `mq-app:latest` - Message Queue application
- `producer-app:latest` - Producer application  
- `consumer-app:latest` - Consumer application

### 3. Deploy the System

```bash
# Deploy all components
./deploy.sh
```

The deployment script will:
1. 🧹 Clean up any existing deployments
2. 🗄️ Deploy MySQL with secrets, config, and storage
3. 📮 Deploy MQ (Message Queue) with services
4. 📥 Deploy Consumer applications with service
5. 📤 Deploy Producer applications

### 4. Verify Deployment

```bash
# Check all pods are running
kubectl get pods

# Check services
kubectl get svc

# Check persistent volumes
kubectl get pvc
```

Expected output:
```
NAME                        READY   STATUS    RESTARTS   AGE
consumer-xxxxxxxxx-xxxxx    1/1     Running   0          2m
consumer-xxxxxxxxx-xxxxx    1/1     Running   0          2m
consumer-xxxxxxxxx-xxxxx    1/1     Running   0          2m
mq-0                        1/1     Running   0          3m
mysql-xxxxxxxxx-xxxxx       1/1     Running   0          4m
producer-xxxxxxxxx-xxxxx    1/1     Running   0          1m
```

## 📊 Database Access

### Direct Database Access

```bash
# Port forward to MySQL
kubectl port-forward svc/mysql-service 3306:3306 &

# Connect with mysql client
mysql -h localhost -u mquser -pmqpassword gpu

# Query data
SELECT * FROM telemetry ORDER BY timestamp DESC LIMIT 10;
```

## 🔧 Configuration

### Environment Variables

#### Producer
- `MQ_ENDPOINT`: MQ service URL (default: `http://mq-service:8080`)

#### Consumer  
- `MQ_URL`: MQ service URL (default: `http://mq-service:8080`)
- `MYSQL_HOST`: MySQL service name (default: `mysql-service`)
- `MYSQL_PORT`: MySQL port (default: `3306`)
- `MYSQL_DATABASE`: Database name (from secret)
- `MYSQL_USER`: Database user (from secret) 
- `MYSQL_PASSWORD`: Database password (from secret)
- `CALLBACK_ADDR`: Consumer callback URL for MQ (each pod uses its own POD-IP:8080)

> **Note**: Each consumer pod registers with the MQ using its unique POD-IP address as the callback endpoint. This ensures that the MQ can directly route messages to specific consumer instances, enabling proper load distribution and failover handling.

#### MQ
- `PORT`: Service port (default: `8080`)

### Database Schema

The `telemetry` table in the `gpu` database:

```sql
CREATE TABLE telemetry (
    id INT AUTO_INCREMENT PRIMARY KEY,
    timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
    metric_name VARCHAR(255) NOT NULL,
    gpu_id VARCHAR(128),
    device VARCHAR(255),
    uuid VARCHAR(255),
    model_name VARCHAR(255),
    hostname VARCHAR(255),
    container VARCHAR(255),
    pod VARCHAR(255),
    namespace VARCHAR(255),
    value DOUBLE NOT NULL,
    labels_raw TEXT,
    processed_timestamp DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_timestamp (timestamp),
    INDEX idx_gpu_id (gpu_id),
    INDEX idx_hostname (hostname),
    INDEX idx_uuid (uuid),
    INDEX idx_metric_name (metric_name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

## 🔍 Troubleshooting

### Check Pod Status
```bash
kubectl get pods -o wide
kubectl describe pod <pod-name>
kubectl logs <pod-name>
```

### Check Services
```bash
kubectl get svc
kubectl describe svc <service-name>
```

### Test Connectivity
```bash
# Test MQ from producer pod
kubectl exec <producer-pod> -- wget -qO- http://mq-service:8080/health

# Test MySQL from consumer pod  
kubectl exec <consumer-pod> -- wget -qO- http://mysql-service:3306 || echo "Expected: connection refused (correct)"

# Test consumer from MQ pod
kubectl exec mq-0 -- wget -qO- http://consumer-service:8080/health
```

### Common Issues

1. **ImagePullBackOff**: Run `./build-images.sh` to build images locally
2. **CrashLoopBackOff**: Check logs with `kubectl logs <pod-name>`
3. **No data in database**: Verify all components are running and connected
4. **Port conflicts**: Ensure ports 3306, 8080 are available

## 🧹 Cleanup

```bash
# Delete all deployments
kubectl delete -f .

# Or run the deploy script which includes cleanup
./deploy.sh
```

## 📁 File Structure

```
k8s-manifests/
├── README.md                 # This file
├── build-images.sh           # Build Docker images
├── deploy.sh                 # Deploy all components
├── mysql/
│   ├── mysql-configmap.yaml  # Database initialization
│   ├── mysql-deployment.yaml # MySQL deployment
│   ├── mysql-pvc.yaml        # Persistent storage
│   ├── mysql-secret.yaml     # Database credentials
│   └── mysql-service.yaml    # MySQL service
├── mq/
│   ├── mq-service.yml        # MQ load balancer service
│   └── mq-statefulset.yaml   # MQ deployment + headless service
├── consumer/
│   ├── consumer-deployment.yaml # Consumer deployment
│   └── consumer-service.yaml    # Consumer service
└── producer/
    └── producer-deployment.yml  # Producer deployment
```

## 🤝 Contributing

1. Make changes to application code in `../telemetry_assignment/`
2. Rebuild images with `./build-images.sh`
3. Redeploy with `./deploy.sh`
4. Test with direct database queries or accessing the API server proxy forward at 8081. Access at http://127.0.0.1:8081/swagger/index.html.

## 📄 License

This project is part of the Cisco GPU Telemetry Pipeline assignment.
