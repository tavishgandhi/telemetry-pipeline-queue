# Telemetry Message Queue System

## Overview

This is a comprehensive **Message Queue System** built for processing telemetry data in a distributed microservices architecture. The system is designed to handle high-throughput data ingestion, processing, and storage using a producer-consumer pattern with message queuing capabilities.

## System Architecture

The system consists of the following key components:

- **Producer**: Generates and publishes telemetry data messages
- **Message Queue (MQ)**: Acts as an intermediary broker for message routing and delivery
- **Consumer**: Processes messages from the queue and stores data
- **API Server**: Provides RESTful endpoints for data access and system management
- **MySQL Database**: Persistent storage for processed telemetry data

## Design Documentation

For detailed design choices, architectural decisions, and system justifications:

- **Design Document**: [Design.md](./Design.md) - Contains architectural decisions, technology choices, and design rationale
- **AI Assistance**: [AI_Assistance.md](./AI_Assistance.md) - Development workflow detailing AI-assisted vs manual implementation approaches

## Component Documentation

For detailed information about each component, please refer to the individual README files:

### Core Components

- **API Server**: [telemetry_assignment/api_server/README.md](./telemetry_assignment/api_server/README.md)
- **Consumer**: [telemetry_assignment/consumer/README.md](./telemetry_assignment/consumer/README.md)
- **Message Queue (MQ)**: [telemetry_assignment/mq/README.md](./telemetry_assignment/mq/README.md)
- **Producer**: [telemetry_assignment/producer/README.md](./telemetry_assignment/producer/README.md)
- **MySQL Database**: [telemetry_assignment/mysql/README.md](./telemetry_assignment/mysql/README.md)

## Deployment

### Kubernetes Deployment

The system is containerized and can be deployed on Kubernetes using the provided manifests:

- **Deployment Guide**: [k8s-manifests/README.md](./k8s-manifests/README.md)
- **Build Images Script**: [k8s-manifests/build-images.sh](./k8s-manifests/build-images.sh)
- **Deploy Script**: [k8s-manifests/deploy.sh](./k8s-manifests/deploy.sh)

### Kubernetes Manifests

The deployment includes the following Kubernetes resources:

**Note:** K8s manifests were used instead of Helm charts as there is no multi-environment deployment requirement. This approach keeps the deployment simple and straightforward for single-environment use cases.

- **API Server**: [k8s-manifests/api-server/](./k8s-manifests/api-server/)
- **Consumer**: [k8s-manifests/consumer/](./k8s-manifests/consumer/)
- **Message Queue**: [k8s-manifests/mq/](./k8s-manifests/mq/)
- **MySQL Database**: [k8s-manifests/mysql/](./k8s-manifests/mysql/)
- **Producer**: [k8s-manifests/producer/](./k8s-manifests/producer/)

## Getting Started

1. **Local Development**: Refer to individual component README files for local setup instructions
2. **Kubernetes Deployment**: Follow the deployment guide in [k8s-manifests/README.md](./k8s-manifests/README.md)
3. **Building Images**: Use the provided script [k8s-manifests/build-images.sh](./k8s-manifests/build-images.sh)
4. **Deploying**: Execute the deployment script [k8s-manifests/deploy.sh](./k8s-manifests/deploy.sh)

## Data Flow

1. **Producer** reads telemetry data and publishes messages to the Message Queue
2. **Message Queue** routes and buffers messages for reliable delivery
3. **Consumer** subscribes to the queue, processes messages, and stores data in MySQL
4. **API Server** provides endpoints to query and retrieve processed telemetry data

For more detailed information about each component's functionality, configuration, and usage, please refer to the respective README files linked above.