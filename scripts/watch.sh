#!/bin/bash

# Real-time monitoring of pods and queue
echo "🔍 KEDA Auto-Scaling Monitor"
echo "============================"
echo ""

while true; do
  clear
  echo "🔍 KEDA Auto-Scaling Monitor"
  echo "============================"
  echo "Time: $(date '+%H:%M:%S')"
  echo ""
  
  # Queue depth
  echo "📊 Queue:"
  kubectl exec -n keda-learning -it $(kubectl get pod -n keda-learning -l app=rabbitmq -o jsonpath='{.items[0].metadata.name}' 2>/dev/null) -- \
    rabbitmq-admin list queues name messages 2>/dev/null | tail -2 || echo "  Waiting for RabbitMQ..."
  
  echo ""
  echo "🐳 Pods (desired/current):"
  kubectl get deployment -n keda-learning consumer -o custom-columns=DESIRED:.spec.replicas,CURRENT:.status.replicas 2>/dev/null || echo "  Waiting..."
  
  echo ""
  echo "📝 Pod List:"
  kubectl get pods -n keda-learning -l app=consumer -o wide 2>/dev/null || echo "  No pods yet"
  
  echo ""
  echo "⏱️  Refresh in 5s... (Ctrl+C to stop)"
  sleep 5
done
