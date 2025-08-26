#!/bin/bash

# Enable error checking
set -e

echo "Cleaning up existing deployments..."
echo "Removing existing MySQL deployment..."
kubectl delete deployment mysql --ignore-not-found=true
kubectl delete service mysql-service --ignore-not-found=true
kubectl delete pvc mysql-pvc --ignore-not-found=true
kubectl delete secret mysql-secret --ignore-not-found=true
kubectl delete configmap mysql-init-script --ignore-not-found=true

echo "Removing existing MQ deployment..."
kubectl delete statefulset mq --ignore-not-found=true
kubectl delete service mq-service --ignore-not-found=true
kubectl delete service mq-headless --ignore-not-found=true

echo "Removing existing Consumer deployment..."
kubectl delete deployment consumer --ignore-not-found=true
kubectl delete service consumer-service --ignore-not-found=true

echo "Removing existing Producer deployment..."
kubectl delete deployment producer --ignore-not-found=true

echo "Waiting for cleanup to complete..."
sleep 10

echo "✅ Cleanup completed. Starting fresh deployment..."
echo ""

echo "Creating MySQL secrets..."
kubectl apply -f mysql/mysql-secret.yaml

echo "Creating MySQL ConfigMap..."
kubectl apply -f mysql/mysql-configmap.yaml

echo "Creating MySQL PVC..."
kubectl apply -f mysql/mysql-pvc.yaml

echo "Deploying MySQL..."
kubectl apply -f mysql/mysql-service.yaml
kubectl apply -f mysql/mysql-deployment.yaml

echo "Waiting for MySQL to be ready..."
kubectl wait --for=condition=ready pod -l app=mysql --timeout=180s

echo "Deploying MQ..."
kubectl apply -f mq/mq-service.yml
kubectl apply -f mq/mq-statefulset.yaml

echo "Waiting for MQ to be ready..."
kubectl wait --for=condition=ready pod -l app=mq --timeout=120s

echo "Deploying Consumers..."
kubectl apply -f consumer/consumer-service.yaml
kubectl apply -f consumer/consumer-deployment.yaml

echo "Waiting for Consumers to be ready..."
sleep 15  # Give consumers time to register with MQ and connect to MySQL

echo "Deploying Producers..."
kubectl apply -f producer/producer-deployment.yml

echo "Deploying API Server..."
kubectl apply -f api-server/api-deployment.yml
sleep 15  # Give servers time to get ready
kubectl port-forward service/api-service 8081:8081
echo "Deployment completed!"