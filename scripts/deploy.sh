#!/bin/bash

set -e

NAMESPACE="keda-learning"

echo "🚀 Deploying KEDA Learning"
echo "=========================="

# Build Docker images
echo "📦 Building consumer image..."
docker build -t consumer:latest consumer/

echo "📦 Building publisher image..."
docker build -t publisher:latest publisher/

# Load into K8s (for kind/minikube - Docker Desktop shares images automatically)
echo "📥 Loading into Kubernetes..."
K8S_CONTEXT=$(kubectl config current-context)
if [[ "$K8S_CONTEXT" == *"kind"* ]]; then
  kind load docker-image consumer:latest publisher:latest
elif [[ "$K8S_CONTEXT" == *"minikube"* ]]; then
  minikube image load consumer:latest
  minikube image load publisher:latest
else
  echo "Using Docker Desktop - images shared automatically"
fi

# Install KEDA if needed
if ! kubectl get namespace keda >/dev/null 2>&1; then
  echo "📦 Installing KEDA..."
  helm repo add kedacore https://kedacore.github.io/charts
  helm repo update
  helm install keda kedacore/keda --namespace keda --create-namespace
fi

# Deploy
echo "📤 Deploying manifests..."
kubectl apply -f k8s/

echo ""
echo "✅ Deployed!"
echo ""
echo "Next:"
echo "  ./scripts/watch.sh                                    # Monitor pods"
echo "  kubectl scale deployment publisher -n keda-learning --replicas=1  # Start publishing"
echo "  kubectl scale deployment publisher -n keda-learning --replicas=0  # Stop publishing"
echo "  ./scripts/cleanup.sh                                  # Remove all"
