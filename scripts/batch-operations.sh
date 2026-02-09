#!/bin/bash
# Batch operations workflow
set -e

echo "=== Batch enable nodes with concurrency 2 ==="
edgectl batch enable --nodes edge-node-1,edge-node-2,edge-node-3 --concurrency 2

echo ""
echo "=== Batch disable by selector ==="
edgectl batch disable --selector region=factory-west --timeout 30s

echo ""
echo "=== Check batch status ==="
edgectl batch status --nodes edge-node-1,edge-node-2 --output json
