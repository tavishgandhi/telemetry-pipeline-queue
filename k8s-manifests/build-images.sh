#!/bin/bash

# Build script for all application images
set -e

echo "Configuring Docker to use Minikube's environment..."
eval $(minikube docker-env)

echo "Building MQ application..."
cd ../telemetry_assignment/mq
docker build -t mq-app:latest .

echo "Building Producer application..."
cd ../producer
docker build -t producer-app:latest .

echo "Building Consumer application..."
cd ../consumer
docker build -t consumer-app:latest .

echo "Building API Server application..."
cd ../api_server
docker build -t api-server:latest .

echo "Listing built images..."
docker images | grep -E "(mq-app|producer-app|consumer-app|api-server)"

echo "All images built successfully!"
echo "Now you can deploy using: ./deploy.sh"
