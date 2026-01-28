#!/bin/bash

# Clean up everything
read -p "Delete namespace keda-learning? (yes/no) " -n 3
echo

if [[ $REPLY =~ ^[Yy][Ee][Ss]$ ]]; then
  kubectl delete namespace keda-learning --ignore-not-found=true
  echo "✅ Cleaned up"
else
  echo "Aborted"
fi
