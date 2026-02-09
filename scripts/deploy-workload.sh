#!/bin/bash
# Deploy workload to edge nodes - common workflow
set -e

echo "=== Deploying nginx to edge nodes ==="
edgectl workload deploy --image nginx:latest --nodes edge-node-1,edge-node-2,edge-node-3

echo ""
echo "=== Listing workloads ==="
edgectl workload list
